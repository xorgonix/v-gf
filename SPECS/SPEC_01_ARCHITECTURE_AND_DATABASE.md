# SPEC_01_ARCHITECTURE_AND_DATABASE.md
````
# SPEC_01_ARCHITECTURE_AND_DATABASE.md
## Architectural Overview & Database Schema (v1.0 Virtual Dates)

### 1. System Architecture

The application runs as a single compiled Go binary embedding PocketBase as a framework. PocketFlow handles asynchronous graph execution for conversation turns, and a Jinja-compatible template engine (Pongo2) manages template inheritance and HTMX partial rendering.


[ Browser / HTMX ]

│

▼ (HTTP / POST / SSE)

┌─────────────────────────────────────────────────────────────┐
│ Go / PocketBase Server │
│ │
│ ┌───────────────────────┐ ┌────────────────────────┐ │
│ │ Router & Handlers │ ───► │ PocketFlow Engine │ │
│ └───────────┬───────────┘ └───────────┬────────────┘ │
│ │ │ │
│ ▼ ▼ │
│ ┌───────────────────────┐ ┌────────────────────────┐ │
│ │ Embedded SQLite DB │ ◄─── │ LLM / Chemistry Nodes │ │
│ └───────────────────────┘ └────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘

  



---

### 2. PocketBase Schema Setup (`internal/collections/collections.go`)

Execute this idempotent bootstrap on application boot via `app.OnServe()`:

```go
package collections

import "[github.com/pocketbase/pocketbase/core](https://github.com/pocketbase/pocketbase/core)"

func Setup(app core.App) error {
	if err := ensurePersonas(app); err != nil { return err }
	if err := ensureSessions(app); err != nil { return err }
	if err := ensureMessages(app); err != nil { return err }
	return nil
}

func ensurePersonas(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("personas")
	if existing != nil { return nil }

	col := core.NewBaseCollection("personas")
	col.Fields.Add(&core.TextField{Name: "name", Required: true, Max: 100})
	col.Fields.Add(&core.TextField{Name: "archetype", Required: true, Max: 100})
	col.Fields.Add(&core.TextField{Name: "avatar_url", Required: false})
	col.Fields.Add(&core.TextField{Name: "bio", Required: true, Max: 1000})
	col.Fields.Add(&core.JSONField{Name: "config_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	return app.Save(col)
}

func ensureSessions(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("sessions")
	if existing != nil { return nil }

	personasCol, err := app.FindCollectionByNameOrId("personas")
	if err != nil { return err }

	col := core.NewBaseCollection("sessions")
	col.Fields.Add(&core.RelationField{
		Name: "persona", Required: true,
		CollectionId: personasCol.Id, CascadeDelete: false,
	})
	col.Fields.Add(&core.TextField{Name: "scenario", Required: true, Max: 100}) // e.g. "Coffee Shop", "Speakeasy"
	col.Fields.Add(&core.JSONField{Name: "current_state_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	col.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})
	return app.Save(col)
}

func ensureMessages(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("messages")
	if existing != nil { return nil }

	sessionsCol, err := app.FindCollectionByNameOrId("sessions")
	if err != nil { return err }
	personasCol, err := app.FindCollectionByNameOrId("personas")
	if err != nil { return err }

	col := core.NewBaseCollection("messages")
	col.Fields.Add(&core.RelationField{
		Name: "session", Required: true,
		CollectionId: sessionsCol.Id, CascadeDelete: true,
	})
	col.Fields.Add(&core.SelectField{
		Name: "sender", Required: true,
		Values: []string{"user", "persona"},
	})
	col.Fields.Add(&core.RelationField{
		Name: "persona", Required: false,
		CollectionId: personasCol.Id, CascadeDelete: false,
	})
	col.Fields.Add(&core.TextField{Name: "content", Required: true, Max: 10000})
	col.Fields.Add(&core.TextField{Name: "thought_monologue", Required: false, Max: 2000})
	col.Fields.Add(&core.JSONField{Name: "state_after_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	return app.Save(col)
}


### 3. State Tracking JSON Schemas

#### Persona Config (`personas.config_json`)

JSON

```
{
  "voice_directive": "Talks like: Fast, playful, light teasing, lowercase default.",
  "style_rules": ["Use banter", "Never offer easy validation", "Max 2 sentences"],
  "mechanics": { "density_score": 3, "expressiveness_score": 9, "effort_score": 8 },
  "psychology": { "depth_score": 4, "defensiveness_score": 7 },
  "linguistics": {
    "vocabulary": ["literally", "unhinged", "bold"],
    "catchphrases": ["make it make sense", "bold strategy"],
    "speech_quirks": "types in lowercase, uses dry sarcasm"
  }
}
```

#### Session State (`sessions.current_state_json`)

JSON

```
{
  "warmth": 4,
  "trust": 3,
  "flirtation": 5,
  "irritation": 1,
  "turn_count": 6,
  "active_mood": "Playfully Skeptical"
}
```

````
