package models

type Linguistics struct {
	Vocabulary   []string `json:"vocabulary"`
	Catchphrases []string `json:"catchphrases"`
	SpeechQuirks string   `json:"speech_quirks"`
}

type PersonaConfig struct {
	Name           string   `json:"name"`
	Archetype      string   `json:"archetype"`
	Bio            string   `json:"bio"`
	VoiceDirective string   `json:"voice_directive"`
	StyleRules     []string `json:"style_rules"`
	Mechanics      struct {
		DensityScore        int `json:"density_score"`
		ExpressivenessScore int `json:"expressiveness_score"`
		EffortScore         int `json:"effort_score"`
	} `json:"mechanics"`
	Psychology struct {
		DepthScore         int `json:"depth_score"`
		DefensivenessScore int `json:"defensiveness_score"`
	} `json:"psychology"`
	Linguistics Linguistics `json:"linguistics"`
}

type SessionState struct {
	Warmth     int    `json:"warmth"`
	Trust      int    `json:"trust"`
	Flirtation int    `json:"flirtation"`
	Irritation int    `json:"irritation"`
	TurnCount  int    `json:"turn_count"`
	ActiveMood string `json:"active_mood"`
}

type ChemistryDelta struct {
	DeltaWarmth     int    `json:"delta_warmth"`
	DeltaFlirtation int    `json:"delta_flirtation"`
	DeltaIrritation int    `json:"delta_irritation"`
	DeltaTrust      int    `json:"delta_trust"`
	Thought         string `json:"thought"`
}

type FlowResult struct {
	ResponseText     string       `json:"response_text"`
	ThoughtMonologue string       `json:"thought_monologue"`
	NewState         SessionState `json:"new_state"`
}
