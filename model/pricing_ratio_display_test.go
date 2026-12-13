package model

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPricingOmitsFallbackRatioForExpressionBilledModels(t *testing.T) {
	resetPricingEndpointTestTables(t)
	insertPricingEndpointChannel(t, 931, constant.ChannelTypeOpenAI, dto.ChannelOtherSettings{})
	insertPricingEndpointAbility(t, 931, "expr-billed-model")
	insertPricingEndpointAbility(t, 931, "expr-billed-configured-ratio")
	insertPricingEndpointAbility(t, 931, "expr-billed-empty-expr")
	insertPricingEndpointAbility(t, 931, "ratio-billed-model")

	previousSelfUse := operation_setting.SelfUseModeEnabled
	operation_setting.SelfUseModeEnabled = true
	t.Cleanup(func() { operation_setting.SelfUseModeEnabled = previousSelfUse })

	savedRatios := ratio_setting.ModelRatio2JSONString()
	t.Cleanup(func() {
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
	})
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(
		`{"expr-billed-configured-ratio":1.5,"ratio-billed-model":2.5}`,
	))

	saved := map[string]string{}
	require.NoError(t, config.GlobalConfig.SaveToDB(func(key, value string) error {
		saved[key] = value
		return nil
	}))
	t.Cleanup(func() { require.NoError(t, config.GlobalConfig.LoadFromDB(saved)) })
	require.NoError(t, config.GlobalConfig.LoadFromDB(map[string]string{
		"billing_setting.billing_mode": `{"expr-billed-model":"tiered_expr","expr-billed-configured-ratio":"tiered_expr","expr-billed-empty-expr":"tiered_expr"}`,
		"billing_setting.billing_expr": `{"expr-billed-model":"u(\"seconds\") * 0.3","expr-billed-configured-ratio":"u(\"seconds\") * 0.3"}`,
	}))
	InvalidatePricingCache()

	pricing := pricingByModel(GetPricing())

	expressionBilled, ok := pricing["expr-billed-model"]
	require.True(t, ok)
	assert.Nil(t, expressionBilled.ModelRatio, "an unset ratio must not surface the 37.5 self-use fallback")
	assert.Equal(t, "tiered_expr", expressionBilled.BillingMode)
	assert.NotEmpty(t, expressionBilled.BillingExpr)

	explicitRatio, ok := pricing["expr-billed-configured-ratio"]
	require.True(t, ok)
	require.NotNil(t, explicitRatio.ModelRatio)
	assert.Equal(t, 1.5, *explicitRatio.ModelRatio, "a stored ratio stays visible next to its expression")
	assert.Equal(t, "tiered_expr", explicitRatio.BillingMode)

	emptyExpr, ok := pricing["expr-billed-empty-expr"]
	require.True(t, ok)
	assert.Nil(t, emptyExpr.ModelRatio, "a mode-only expression entry must not surface the fallback ratio")
	assert.Empty(t, emptyExpr.BillingMode, "an unusable expression is not advertised as dynamic pricing")

	ratioBilled, ok := pricing["ratio-billed-model"]
	require.True(t, ok)
	require.NotNil(t, ratioBilled.ModelRatio)
	assert.Equal(t, 2.5, *ratioBilled.ModelRatio)
	assert.Empty(t, ratioBilled.BillingMode)
}

func TestEffectivePricingOmitsRatioForExpressionBilling(t *testing.T) {
	values := defaultPricingMaps()
	values["billing_setting.billing_mode"]["expr-model"] = "tiered_expr"
	values["billing_setting.billing_expr"]["expr-model"] = `tier("base", u("seconds") * 0.3)`

	previousSelfUse := operation_setting.SelfUseModeEnabled
	operation_setting.SelfUseModeEnabled = true
	t.Cleanup(func() { operation_setting.SelfUseModeEnabled = previousSelfUse })

	effective := effectiveModelPricing(values, "expr-model")
	_, hasRatio := effective["ModelRatio"]
	assert.False(t, hasRatio, "expression billing must not expose the self-use fallback ratio")
	assert.Equal(t, "tiered_expr", effective["billing_setting.billing_mode"])

	plain := effectiveModelPricing(values, "plain-model")
	assert.Equal(t, float64(37.5), plain["ModelRatio"], "ratio-billed unset models keep the existing fallback display")

	values["ModelRatio"]["configured-model"] = 2.5
	configured := effectiveModelPricing(values, "configured-model")
	assert.Equal(t, 2.5, configured["ModelRatio"], "a configured ratio is unchanged")
}
