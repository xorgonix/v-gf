# SPEC_02_ENGINE_AND_POCKETFLOW.md
## Go Backend Engine & PocketFlow Pipeline Specification

### 1. Dynamic Prompt Compiler (`internal/engine/compiler.go`)

Converts persona configuration and real-time state scores into an active system prompt.

```go
package engine

import (
	"fmt"
	"strings"
	"your-app/internal/models"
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

	sb.WriteString("OUTPUT FORMAT: Return raw text response only. Do not break character.")
	return sb.String()
}


### 2. PocketFlow Execution Graph (`internal/engine/graph.go`)

Each message turn triggers a 4-node execution graph in Go:

  


[ User Text ] ──► [ Node 1: Chemistry Judge ] ──► [ Node 2: State Mutator ]
                                                         │
                                                         ▼
[ Output Stream ] ◄── [ Node 4: Persist & Partial ] ◄── [ Node 3: LLM Generator ]


#### Node Definitions

1. **`ChemistryJudgeNode`**: Sends user input + current state to a fast evaluation model (e.g., Claude Haiku / GPT-4o-mini). Evaluates message tone and outputs delta JSON:
    
      
    
    JSON
    
    ```
    { "delta_warmth": 1, "delta_flirtation": 2, "delta_irritation": 0, "thought": "He made a witty joke about my drink choice." }
    ```
    
2. **`StateMutatorNode`**: Applies deltas to `current_state_json`, ensuring values remain bounded ($0 \le v \le 10$), increments `turn_count`, and saves updated state to PocketBase.
    
      
    
3. **`LLMGeneratorNode`**: Compiles the prompt via `CompileDatePrompt()` and streams the persona's text response.
    
      
    
4. **`PersistNode`**: Writes user and persona records to the `messages` collection along with the internal monologue thought.
    
      
    

### 3. Message HTTP Handler (`internal/handlers/chat.go`)

Go


package handlers

import (
	"net/http"
	"your-app/internal/engine"
	"your-app/internal/models"
	"[github.com/pocketbase/pocketbase/core](https://github.com/pocketbase/pocketbase/core)"
)

func HandleSendMessage(e *core.RequestEvent) error {
	sessionID := e.Request.PathValue("id")
	userContent := e.Request.FormValue("content")

	// 1. Fetch Session & Persona from PocketBase
	sessionRec, err := e.App.FindRecordById("sessions", sessionID)
	if err != nil { return e.NotFoundError("Session not found", err) }

	personaRec, err := e.App.FindRecordById("personas", sessionRec.GetString("persona"))
	if err != nil { return e.NotFoundError("Persona not found", err) }

	// 2. Run PocketFlow Graph
	flowResult, err := engine.RunDateTurn(e.App, sessionRec, personaRec, userContent)
	if err != nil { return e.InternalServerError("Pipeline error", err) }

	data := map[string]any{
		"UserContent":     userContent,
		"PersonaName":    personaRec.GetString("name"),
		"PersonaContent": flowResult.ResponseText,
		"Thought":        flowResult.ThoughtMonologue,
		"State":          flowResult.NewState,
		"SessionID":      sessionID,
	}

	// 3. Return Partial for HTMX Swaps
	if e.Request.Header.Get("HX-Request") == "true" {
		return e.HTML(http.StatusOK, renderPartial("message_pair.tmpl", data))
	}

	return e.Redirect(http.StatusFound, "/session/"+sessionID)
}
```

````
````