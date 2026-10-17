package engine

import (
	"encoding/json"
	"testing"

	"virtual-date-copilot/internal/models"
)

func TestClampInt(t *testing.T) {
	cases := map[int]int{
		-5: 0,
		0:  0,
		3:  3,
		10: 10,
		99: 10,
	}
	for in, want := range cases {
		if got := clampInt(in); got != want {
			t.Errorf("clampInt(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestComputeMoodPriority(t *testing.T) {
	cases := []struct {
		state models.SessionState
		want  string
	}{
		{models.SessionState{Irritation: 7, Flirtation: 9}, "Annoyed"}, // irritation wins
		{models.SessionState{Flirtation: 8, Warmth: 9}, "Playfully Flirty"},
		{models.SessionState{Warmth: 8, Trust: 9}, "Warm and Invested"},
		{models.SessionState{Trust: 8}, "Genuinely Open"},
		{models.SessionState{}, "Casually Curious"},
	}
	for _, c := range cases {
		if got := computeMood(c.state); got != c.want {
			t.Errorf("computeMood(%+v) = %q, want %q", c.state, got, c.want)
		}
	}
}

func TestExtractJSONObject(t *testing.T) {
	cases := []struct {
		name  string
		in    string
		want  string
		valid bool
	}{
		{"plain", `{"delta_warmth": 1}`, `{"delta_warmth": 1}`, true},
		{"prose prefix", "Sure! Here is my evaluation:\n{\"delta_warmth\": 2, \"thought\": \"ok\"}", `{"delta_warmth": 2, "thought": "ok"}`, true},
		{"prose suffix", `{"delta_warmth": 0} hope that helps!`, `{"delta_warmth": 0}`, true},
		{"markdown fences", "```json\n{\"delta_warmth\": -1}\n```", `{"delta_warmth": -1}`, true},
		{"no braces", "I decline to answer", "I decline to answer", false},
	}
	for _, c := range cases {
		got := extractJSONObject(c.in)
		if c.valid && got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestExtractJSONObjectParsesAsDelta(t *testing.T) {
	resp := "My verdict:\n{\"delta_warmth\": 2, \"delta_flirtation\": 1, \"delta_irritation\": 0, \"delta_trust\": 1, \"thought\": \"bold\"}"
	var delta models.ChemistryDelta
	if err := json.Unmarshal([]byte(extractJSONObject(resp)), &delta); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if delta.DeltaWarmth != 2 || delta.DeltaFlirtation != 1 || delta.DeltaTrust != 1 || delta.Thought != "bold" {
		t.Errorf("unexpected delta: %+v", delta)
	}
}
