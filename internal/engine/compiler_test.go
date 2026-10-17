package engine

import (
	"strings"
	"testing"

	"virtual-date-copilot/internal/models"
)

func TestEffortDirectiveBoundaries(t *testing.T) {
	cases := map[int]string{
		0: "Very short",
		1: "Very short",
		2: "Very short",
		3: "Short replies",
		5: "Medium-length",
		7: "Engaged",
		8: "Engaged",
		9: "Highly invested",
	}
	for score, want := range cases {
		got := effortDirective(score)
		if !strings.Contains(got, want) {
			t.Errorf("effortDirective(%d) = %q, want substring %q", score, got, want)
		}
	}
}

func TestDensityDirectiveBoundaries(t *testing.T) {
	cases := map[int]string{
		0:  "casual, street-level slang",
		3:  "casual, street-level slang",
		5:  "everyday language",
		8:  "literary vocabulary",
		10: "literary vocabulary",
	}
	for score, want := range cases {
		got := densityDirective(score)
		if !strings.Contains(got, want) {
			t.Errorf("densityDirective(%d) = %q, want substring %q", score, got, want)
		}
	}
}

func persona() models.PersonaConfig {
	var p models.PersonaConfig
	p.Name = "Damian"
	p.Archetype = "Smooth Player"
	p.Bio = "Crypto day-trader and gym enthusiast."
	p.VoiceDirective = "Cocky, smooth, flirty."
	p.StyleRules = []string{"Never commit to emotional depth", "Max 2 sentences"}
	p.Linguistics.Catchphrases = []string{"prove it", "bold move"}
	p.Linguistics.SpeechQuirks = "drops smooth pet names"
	p.Linguistics.Vocabulary = []string{"literally"}
	p.Mechanics.EffortScore = 6
	p.Mechanics.DensityScore = 9
	return p
}

func TestCompileDatePromptFullProfile(t *testing.T) {
	state := models.SessionState{Warmth: 4, Trust: 3, Flirtation: 5, Irritation: 1, ActiveMood: "Casually Curious"}
	prompt := CompileDatePrompt(persona(), state, "Coffee Shop")

	for _, want := range []string{
		"Damian",
		"Coffee Shop",
		"Smooth Player",
		"Crypto day-trader and gym enthusiast.",
		"Cocky, smooth, flirty.",
		"Never commit to emotional depth",
		"prove it; bold move",
		"drops smooth pet names",
		"literally",
		"Warmth: 4/10",
		"Casually Curious",
		"literary vocabulary", // density 9 → literary diction
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q\n---\n%s", want, prompt)
		}
	}
	if !strings.Contains(prompt, "literary vocabulary") {
		t.Errorf("density 9 should map to literary directive:\n%s", prompt)
	}
	if strings.Contains(prompt, "everyday language") {
		t.Errorf("density 9 should not map to everyday directive:\n%s", prompt)
	}
	if strings.Contains(prompt, "ALERT:") {
		t.Errorf("low-irritation/flirtation state should have no ALERT:\n%s", prompt)
	}
}

func TestCompileDatePromptAlerts(t *testing.T) {
	annoyed := models.SessionState{Warmth: 5, Trust: 5, Flirtation: 5, Irritation: 8, ActiveMood: "Annoyed"}
	if got := CompileDatePrompt(persona(), annoyed, "Bar"); !strings.Contains(got, "ALERT: You are annoyed") {
		t.Errorf("irritation 8 should emit annoyed ALERT:\n%s", got)
	}
	if got := CompileDatePrompt(persona(), annoyed, "Bar"); strings.Contains(got, "High chemistry") {
		t.Errorf("annoyed should take priority over flirtation alert:\n%s", got)
	}

	flirty := models.SessionState{Warmth: 5, Trust: 5, Flirtation: 8, Irritation: 2, ActiveMood: "Playfully Flirty"}
	if got := CompileDatePrompt(persona(), flirty, "Bar"); !strings.Contains(got, "ALERT: High chemistry") {
		t.Errorf("flirtation 8 should emit chemistry ALERT:\n%s", got)
	}
}

func TestCompileChemistryPromptContract(t *testing.T) {
	state := models.SessionState{Warmth: 4, Trust: 3, Flirtation: 5, Irritation: 2, ActiveMood: "Casually Curious"}
	prompt := CompileChemistryPrompt(state, "")

	for _, want := range []string{
		"delta_warmth",
		"delta_flirtation",
		"delta_irritation",
		"delta_trust",
		"thought",
		"Warmth: 4/10",
		"Pure JSON only",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("judge prompt missing %q", want)
		}
	}
	if strings.Contains(prompt, "previous inner thought") {
		t.Errorf("no previous thought supplied, prompt should not mention one")
	}
}

func TestCompileChemistryPromptPreviousThought(t *testing.T) {
	state := models.SessionState{}
	prompt := CompileChemistryPrompt(state, "Hmm, they're actually kind of cute when nervous")
	if !strings.Contains(prompt, "they're actually kind of cute when nervous") {
		t.Errorf("previous thought should be embedded for continuity:\n%s", prompt)
	}

	prompt = CompileChemistryPrompt(state, "Error during judgment: timeout")
	if strings.Contains(prompt, "previous inner thought") {
		t.Errorf("error thoughts must not be fed back:\n%s", prompt)
	}
}
