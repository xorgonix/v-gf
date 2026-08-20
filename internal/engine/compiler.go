package engine

import (
	"fmt"
	"strings"

	"virtual-date-copilot/internal/models"
)

func CompileDatePrompt(p models.PersonaConfig, s models.SessionState, scenario string) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "You are roleplaying as %s on a virtual date at a %s.\n\n", p.Name, scenario)

	if p.VoiceDirective != "" {
		fmt.Fprintf(&sb, "VOICE & CADENCE:\n%s\n\n", p.VoiceDirective)
	}

	sb.WriteString("CRITICAL BEHAVIOR RULES:\n")
	for _, rule := range p.StyleRules {
		fmt.Fprintf(&sb, "- %s\n", rule)
	}

	fmt.Fprintf(&sb, "\nCURRENT EMOTIONAL STATE (0-10 Scale):\n")
	fmt.Fprintf(&sb, "- Warmth: %d/10\n", s.Warmth)
	fmt.Fprintf(&sb, "- Trust: %d/10\n", s.Trust)
	fmt.Fprintf(&sb, "- Flirtation: %d/10\n", s.Flirtation)
	fmt.Fprintf(&sb, "- Irritation: %d/10\n", s.Irritation)
	fmt.Fprintf(&sb, "- Current Disposition: %s\n\n", s.ActiveMood)

	if s.Irritation >= 7 {
		sb.WriteString("ALERT: You are annoyed. Be brief, cold, and challenge the user's last statement.\n")
	} else if s.Flirtation >= 7 {
		sb.WriteString("ALERT: High chemistry. Be charming, teasing, and leaning into the conversation.\n")
	}

	sb.WriteString("OUTPUT FORMAT: Return raw text response only. Do not break character.\n")
	return sb.String()
}

func CompileChemistryPrompt(s models.SessionState) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "You are evaluating chemistry between two people on a virtual date.\n\n")
	fmt.Fprintf(&sb, "Current emotional state:\n")
	fmt.Fprintf(&sb, "- Warmth: %d/10\n", s.Warmth)
	fmt.Fprintf(&sb, "- Trust: %d/10\n", s.Trust)
	fmt.Fprintf(&sb, "- Flirtation: %d/10\n", s.Flirtation)
	fmt.Fprintf(&sb, "- Irritation: %d/10\n", s.Irritation)
	fmt.Fprintf(&sb, "- Current Disposition: %s\n", s.ActiveMood)

	sb.WriteString(`
Analyze the user's last message and output ONLY a JSON object with these exact fields:
{
  "delta_warmth": <integer -3 to 3>,
  "delta_flirtation": <integer -3 to 3>,
  "delta_irritation": <integer -3 to 3>,
  "delta_trust": <integer -3 to 3>,
  "thought": "Brief internal monologue about what the message conveys (max 200 chars)."
}
No other text. No markdown. Pure JSON only.`)

	return sb.String()
}
