package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setRelayRateLimitForTest(t *testing.T, enable bool, limit int, duration int64) {
	t.Helper()
	previousEnable, previousLimit, previousDuration := common.RelayRateLimitEnable, common.RelayRateLimitNum, common.RelayRateLimitDuration
	common.RelayRateLimitEnable, common.RelayRateLimitNum, common.RelayRateLimitDuration = enable, limit, duration
	t.Cleanup(func() {
		common.RelayRateLimitEnable, common.RelayRateLimitNum, common.RelayRateLimitDuration = previousEnable, previousLimit, previousDuration
	})
}

func setAuthFailureRateLimitForTest(t *testing.T, limit int, duration int64) {
	t.Helper()
	previousLimit, previousDuration := common.AuthFailureRateLimitNum, common.AuthFailureRateLimitDuration
	common.AuthFailureRateLimitNum, common.AuthFailureRateLimitDuration = limit, duration
	t.Cleanup(func() {
		common.AuthFailureRateLimitNum, common.AuthFailureRateLimitDuration = previousLimit, previousDuration
	})
}

func relayLimitedRequest(router http.Handler, remoteAddr string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/v1/limited", nil)
	request.RemoteAddr = remoteAddr
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestRelayRateLimitMemoryThresholdAndWindow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	require.NoError(t, i18n.Init())
	previousRedis := common.RedisEnabled
	common.RedisEnabled = false
	t.Cleanup(func() { common.RedisEnabled = previousRedis })
	setRelayRateLimitForTest(t, true, 2, 1)

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.GET("/v1/limited", RelayRateLimit(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	remoteAddr := "192.0.2.70:12345"
	assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, remoteAddr).Code)
	assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, remoteAddr).Code)

	limited := relayLimitedRequest(router, remoteAddr)
	assert.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.Equal(t, "1", limited.Header().Get("Retry-After"))
	assert.Contains(t, limited.Body.String(), `"rate_limit_exceeded"`)
	assert.Contains(t, limited.Body.String(), `"error"`)

	// Another client IP keeps its own bucket.
	assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, "192.0.2.71:12345").Code)

	// After the window expires the same IP recovers.
	time.Sleep(1200 * time.Millisecond)
	assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, remoteAddr).Code)
}

func TestRelayRateLimitRedisThresholdAndBucket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	require.NoError(t, i18n.Init())
	redisServer, _ := useRateLimitMiniRedis(t)
	setRelayRateLimitForTest(t, true, 2, 37)

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.GET("/v1/limited", RelayRateLimit(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	remoteAddr := "192.0.2.72:12345"
	assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, remoteAddr).Code)
	assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, remoteAddr).Code)

	limited := relayLimitedRequest(router, remoteAddr)
	assert.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.Equal(t, "37", limited.Header().Get("Retry-After"))
	assert.Contains(t, limited.Body.String(), `"rate_limit_exceeded"`)

	key := redisIPRateLimitKey(relayRateLimitMark, "192.0.2.72")
	count, err := redisServer.Get(key)
	require.NoError(t, err)
	assert.Equal(t, "3", count)
	assert.Equal(t, 37*time.Second, redisServer.TTL(key))
}

func TestRelayRateLimitDisabledPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setRelayRateLimitForTest(t, false, 1, 1)

	router := gin.New()
	router.GET("/v1/limited", RelayRateLimit(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	for range 3 {
		assert.Equal(t, http.StatusNoContent, relayLimitedRequest(router, "192.0.2.73:12345").Code)
	}
}

func invalidTokenRequest(router http.Handler, remoteAddr, authorization string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	request.RemoteAddr = remoteAddr
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestTokenAuthInvalidTokensSwitchFrom401To429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupDashboardAuthMiddlewareTest(t)
	require.NoError(t, i18n.Init())
	common.RedisEnabled = false
	setAuthFailureRateLimitForTest(t, 2, 60)

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.GET("/v1/models", TokenAuth(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	remoteAddr := "198.51.100.77:12345"
	assert.Equal(t, http.StatusUnauthorized, invalidTokenRequest(router, remoteAddr, "Bearer sk-invalid-one").Code)
	assert.Equal(t, http.StatusUnauthorized, invalidTokenRequest(router, remoteAddr, "Bearer sk-invalid-two").Code)

	limited := invalidTokenRequest(router, remoteAddr, "Bearer sk-invalid-three")
	assert.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.Equal(t, "60", limited.Header().Get("Retry-After"))
	assert.Contains(t, limited.Body.String(), `"rate_limit_exceeded"`)

	// A request without any credential keeps the plain 401 and never counts.
	assert.Equal(t, http.StatusUnauthorized, invalidTokenRequest(router, remoteAddr, "").Code)

	// A different IP is unaffected by this IP's invalid-token window.
	assert.Equal(t, http.StatusUnauthorized, invalidTokenRequest(router, "198.51.100.78:12345", "Bearer sk-invalid-four").Code)
}

func TestAuthFailureRateLimitRedisCountsPerIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	require.NoError(t, i18n.Init())
	redisServer, _ := useRateLimitMiniRedis(t)
	setAuthFailureRateLimitForTest(t, 1, 23)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	c.Request.RemoteAddr = "198.51.100.79:12345"

	assert.False(t, authFailureRateLimitExceeded(c))
	assert.True(t, authFailureRateLimitExceeded(c))
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	assert.Equal(t, "23", recorder.Header().Get("Retry-After"))
	assert.Contains(t, recorder.Body.String(), `"rate_limit_exceeded"`)

	key := redisIPRateLimitKey(authFailureRateLimitMark, "198.51.100.79")
	assert.True(t, redisServer.Exists(key))
	assert.Equal(t, 23*time.Second, redisServer.TTL(key))
}
