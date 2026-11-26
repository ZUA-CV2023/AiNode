package service

import "testing"

func TestAcSearchWholeWord(t *testing.T) {
	dict := []string{"hello", "敏感词"}
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"standalone english word", "say hello now", true},
		{"english word at text start", "hello world", true},
		{"english word at text end", "say hello", true},
		{"english word inside another word", "shelloworld", false},
		{"english word before underscore", "hello_world", false},
		{"english word after digit", "1hello", false},
		{"english word after punctuation", "hello, world", true},
		{"chinese word still matches", "这是一个敏感词示例", true},
		{"chinese characters bound english word", "前缀hello后缀", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := AcSearchWholeWord(tc.text, dict)
			if got != tc.want {
				t.Fatalf("AcSearchWholeWord(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}

func TestAcSearchWholeWordReportsMatchedWords(t *testing.T) {
	got, words := AcSearchWholeWord("say hello and 敏感词", []string{"hello", "敏感词"})
	if !got {
		t.Fatal("expected a match")
	}
	if len(words) != 2 || words[0] != "hello" || words[1] != "敏感词" {
		t.Fatalf("unexpected matched words: %v", words)
	}
}
