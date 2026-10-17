package engine

import (
	"fmt"
	"strings"

	"virtual-date-copilot/internal/models"
)

func effortDirective(score int) string {
	switch {
	case score <= 0, score <= 2:
		return "Very short replies — one short sentence at most, often less."
	case score <= 4:
		return "Short replies — one or two sentences."
	case score <= 6:
		return "Medium-length replies — up to three sentences."
	case score <= 8:
		return "Engaged replies — a short paragraph, ask follow-up questions."
	default:
		return "Highly invested replies — lean in, lead the date, ask follow-up questions."
	}
}

func densityDirective(score int) string {
	switch {
	case score <= 0, score <= 3:
		return "Use casual, street-level slang and simple words."
	case score <= 7:
		return "Use natural, everyday language."
	default:
		return "Use rich, precise, almost literary vocabulary."
	}
}

func CompileDatePrompt(p models.PersonaConfig, s models.SessionState, scenario string) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "You are roleplaying as %s on a virtual date at a %s.\n\n", p.Name, scenario)
	if p.Archetype != "" {
		fmt.Fprintf(&sb, "Archetype: %s\n\n", p.Archetype)
	}

	if p.Bio != "" {
		fmt.Fprintf(&sb, "YOUR BACKGROUND (your life, job, habits — reference it naturally, never recite it verbatim):\n%s\n\n", p.Bio)
	}

	if p.VoiceDirective != "" {
		fmt.Fprintf(&sb, "VOICE & CADENCE:\n%s\n\n", p.VoiceDirective)
	}

	var lingLines []string
	if len(p.Linguistics.Catchphrases) > 0 {
		lingLines = append(lingLines, fmt.Sprintf("- Occasionally (at most once per reply) work in one of these phrases naturally: %s", strings.Join(p.Linguistics.Catchphrases, "; ")))
	}
	if p.Linguistics.SpeechQuirks != "" {
		lingLines = append(lingLines, fmt.Sprintf("- Speech quirks: %s", p.Linguistics.SpeechQuirks))
	}
	if len(p.Linguistics.Vocabulary) > 0 {
		lingLines = append(lingLines, fmt.Sprintf("- Signature vocabulary: %s", strings.Join(p.Linguistics.Vocabulary, ", ")))
	}
	if len(lingLines) > 0 {
		sb.WriteString("LINGUISTIC SIGNATURE:\n")
		for _, line := range lingLines {
			sb.WriteString(line + "\n")
		}
		sb.WriteString("\n")
	}

	fmt.Fprintf(&sb, "RESPONSE STYLE:\n- Length & engagement: %s\n- Diction: %s\n\n", effortDirective(p.Mechanics.EffortScore), densityDirective(p.Mechanics.DensityScore))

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

func CompileChemistryPrompt(s models.SessionState, previousThought string) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "You are evaluating chemistry between two people on a virtual date.\n\n")
	fmt.Fprintf(&sb, "Current emotional state:\n")
	fmt.Fprintf(&sb, "- Warmth: %d/10\n", s.Warmth)
	fmt.Fprintf(&sb, "- Trust: %d/10\n", s.Trust)
	fmt.Fprintf(&sb, "- Flirtation: %d/10\n", s.Flirtation)
	fmt.Fprintf(&sb, "- Irritation: %d/10\n", s.Irritation)
	fmt.Fprintf(&sb, "- Current Disposition: %s\n", s.ActiveMood)

	if strings.TrimSpace(previousThought) != "" && !strings.HasPrefix(previousThought, "Error during judgment") {
		fmt.Fprintf(&sb, "\nYour previous inner thought, for continuity:\n\"%s\"\n", previousThought)
	}

	sb.WriteString(`
You are the persona on this date. Write the thought as YOUR first-person internal monologue.
CRITICAL RULES FOR THOUGHTS:
- Base thoughts STRICTLY on statements directly present in the chat history.
- NEVER invent prior off-screen physical interactions, kisses, offline history, or unstated events.
- Be specific and emotional, not analytical.
{
  "delta_warmth": <integer -3 to 3>,
  "delta_flirtation": <integer -3 to 3>,
  "delta_irritation": <integer -3 to 3>,
  "delta_trust": <integer -3 to 3>,
  "thought": "Your first-person inner thought about them (max 200 chars, like 'Hmm, they're actually kind of cute when they're nervous')."
}
No other text. No markdown. Pure JSON only.`)

	return sb.String()
}
