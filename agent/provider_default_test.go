package agent

import (
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// TestOpenAIChatCompletionsDefaultModel: with no model set, the plain openai
// (Chat Completions) format defaults to OpenAI's listed replacement for the
// gpt-4o alias, which OpenAI dates for shutdown on 2027-01-14. Explicitly
// chosen models are kept as is.
func TestOpenAIChatCompletionsDefaultModel(t *testing.T) {
	const want = "gpt-6-luna"
	if c := ConfigFrom("openai", "", "", "sk-x", ""); c.Model != want {
		t.Fatalf("ConfigFrom default model=%q, want %q", c.Model, want)
	} else if c.Format != llm.FormatOpenAI || c.Provider() != "openai" {
		t.Fatalf("ConfigFrom format/provider=%v/%q, want openai", c.Format, c.Provider())
	}
	if c := ConfigFrom("openai", " gpt-4.1 ", "", "sk-x", ""); c.Model != "gpt-4.1" {
		t.Fatalf("ConfigFrom explicit model=%q, want gpt-4.1 kept", c.Model)
	}

	t.Setenv("ARTEX_LLM_PROVIDER", "openai")
	t.Setenv("OPENAI_API_KEY", "sk-oai")
	t.Setenv("ARTEX_LLM_BASE_URL", "")
	t.Setenv("ARTEX_LLM_MODEL", "")
	c, ok := FromEnv()
	if !ok || c.Model != want {
		t.Fatalf("FromEnv default model=%q ok=%v, want %q", c.Model, ok, want)
	}
	if c.Format != llm.FormatOpenAI || c.Provider() != "openai" {
		t.Fatalf("FromEnv format/provider=%v/%q, want openai", c.Format, c.Provider())
	}
	t.Setenv("ARTEX_LLM_MODEL", "gpt-4.1")
	if c, ok := FromEnv(); !ok || c.Model != "gpt-4.1" {
		t.Fatalf("FromEnv explicit model=%q ok=%v, want gpt-4.1 kept", c.Model, ok)
	}

	// Inferred provider from OPENAI_API_KEY alone uses the same default.
	t.Setenv("ARTEX_LLM_PROVIDER", "")
	t.Setenv("ARTEX_LLM_MODEL", "")
	if c, ok := FromEnv(); !ok || c.Model != want {
		t.Fatalf("FromEnv inferred provider model=%q ok=%v, want %q", c.Model, ok, want)
	}
	if c := ConfigFrom("openai-responses", "", "", "sk-x", ""); c.Model != defaultOpenAIResponsesModel {
		t.Fatalf("openai-responses default model=%q, want %q", c.Model, defaultOpenAIResponsesModel)
	}
}
