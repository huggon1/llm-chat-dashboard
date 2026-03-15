package service

import "testing"

func TestTokenizeMixedLanguageContent(t *testing.T) {
	tokens := tokenize("Please help me improve 报告功能 and generate 报告 output")

	expected := map[string]bool{
		"improve":  false,
		"报告":       false,
		"功能":       false,
		"generate": false,
	}

	for _, token := range tokens {
		if _, ok := expected[token]; ok {
			expected[token] = true
		}
	}

	for token, found := range expected {
		if !found {
			t.Fatalf("expected token %q in %#v", token, tokens)
		}
	}
}
