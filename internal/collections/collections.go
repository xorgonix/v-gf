package collections

import (
	"encoding/json"

	"github.com/pocketbase/pocketbase/core"
)

func Setup(app core.App) error {
	if err := ensureUsersCollection(app); err != nil {
		return err
	}
	if err := ensurePersonasCollection(app); err != nil {
		return err
	}
	if err := ensureSessionsCollection(app); err != nil {
		return err
	}
	if err := ensureMessagesCollection(app); err != nil {
		return err
	}
	if err := seedDefaultPersonas(app); err != nil {
		return err
	}
	return nil
}

func ensureUsersCollection(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}

	hasAvatar := false
	for _, f := range users.Fields {
		if f.GetName() == "avatar_url" {
			hasAvatar = true
		}
	}

	if !hasAvatar {
		users.Fields.Add(&core.TextField{Name: "avatar_url", Required: false})
	}

	users.ListRule = ptr("id = @request.auth.id")
	users.ViewRule = ptr("id = @request.auth.id")
	// nil rule = deny for regular users; superusers bypass rules entirely.
	// Registration/password-reset happen server-side in the Go handlers.
	users.CreateRule = nil
	users.UpdateRule = ptr("id = @request.auth.id")
	users.DeleteRule = nil

	return app.Save(users)
}

func ensurePersonasCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("personas")
	if existing != nil {
		existing.ListRule = ptr("")
		existing.ViewRule = ptr("")
		// Persona content is admin-managed: only superusers may create,
		// update or delete (nil rule denies regular users; superusers bypass).
		existing.CreateRule = nil
		existing.UpdateRule = nil
		existing.DeleteRule = nil
		return app.Save(existing)
	}

	col := core.NewBaseCollection("personas")
	col.Fields.Add(&core.TextField{Name: "name", Required: true, Max: 100})
	col.Fields.Add(&core.TextField{Name: "archetype", Required: true, Max: 100})
	col.Fields.Add(&core.TextField{Name: "avatar_url", Required: false})
	col.Fields.Add(&core.TextField{Name: "bio", Required: true, Max: 1000})
	col.Fields.Add(&core.JSONField{Name: "config_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})

	col.ListRule = ptr("")
	col.ViewRule = ptr("")
	col.CreateRule = nil
	col.UpdateRule = nil
	col.DeleteRule = nil

	return app.Save(col)
}

func ensureSessionsCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("sessions")
	if existing != nil {
		existing.ListRule = ptr("user = @request.auth.id")
		existing.ViewRule = ptr("user = @request.auth.id")
		existing.CreateRule = nil
		existing.UpdateRule = ptr("user = @request.auth.id")
		existing.DeleteRule = ptr("user = @request.auth.id")
		return app.Save(existing)
	}

	personasCol, err := app.FindCollectionByNameOrId("personas")
	if err != nil {
		return err
	}
	usersCol, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}

	col := core.NewBaseCollection("sessions")
	col.Fields.Add(&core.RelationField{
		Name:          "persona",
		Required:      true,
		CollectionId:  personasCol.Id,
		CascadeDelete: false,
	})
	col.Fields.Add(&core.RelationField{
		Name:          "user",
		Required:      true,
		CollectionId:  usersCol.Id,
		CascadeDelete: true,
	})
	col.Fields.Add(&core.TextField{Name: "scenario", Required: true, Max: 100})
	col.Fields.Add(&core.JSONField{Name: "current_state_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	col.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})

	col.ListRule = ptr("user = @request.auth.id")
	col.ViewRule = ptr("user = @request.auth.id")
	col.CreateRule = nil
	col.UpdateRule = ptr("user = @request.auth.id")
	col.DeleteRule = ptr("user = @request.auth.id")

	return app.Save(col)
}

func ensureMessagesCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("messages")
	if existing != nil {
		existing.ListRule = ptr("session.user = @request.auth.id")
		existing.ViewRule = ptr("session.user = @request.auth.id")
		// Messages are written exclusively by the Go handlers.
		existing.CreateRule = nil
		existing.UpdateRule = nil
		existing.DeleteRule = nil
		return app.Save(existing)
	}

	sessionsCol, err := app.FindCollectionByNameOrId("sessions")
	if err != nil {
		return err
	}
	personasCol, err := app.FindCollectionByNameOrId("personas")
	if err != nil {
		return err
	}

	col := core.NewBaseCollection("messages")
	col.Fields.Add(&core.RelationField{
		Name:          "session",
		Required:      true,
		CollectionId:  sessionsCol.Id,
		CascadeDelete: true,
	})
	col.Fields.Add(&core.SelectField{
		Name:     "sender",
		Required: true,
		Values:   []string{"user", "persona"},
	})
	col.Fields.Add(&core.RelationField{
		Name:          "persona",
		Required:      false,
		CollectionId:  personasCol.Id,
		CascadeDelete: false,
	})
	col.Fields.Add(&core.TextField{Name: "content", Required: true, Max: 10000})
	col.Fields.Add(&core.TextField{Name: "thought_monologue", Required: false, Max: 2000})
	col.Fields.Add(&core.JSONField{Name: "state_after_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})

	col.ListRule = ptr("session.user = @request.auth.id")
	col.ViewRule = ptr("session.user = @request.auth.id")
	col.CreateRule = nil
	col.UpdateRule = nil
	col.DeleteRule = nil

	return app.Save(col)
}

func ptr(s string) *string {
	return &s
}

func seedDefaultPersonas(app core.App) error {
	personasCol, err := app.FindCollectionByNameOrId("personas")
	if err != nil {
		return err
	}

	existing, _ := app.FindRecordsByFilter("personas", "name='Luna'", "-created", 1, 0)
	if len(existing) > 0 {
		return nil
	}

	config := map[string]any{
		"voice_directive": "Talks like: Fast, playful, light teasing, lowercase default.",
		"style_rules": []string{
			"Use banter",
			"Never offer easy validation",
			"Max 2 sentences",
		},
		"mechanics": map[string]int{
			"density_score":        3,
			"expressiveness_score": 9,
			"effort_score":         8,
		},
		"psychology": map[string]int{
			"depth_score":         4,
			"defensiveness_score": 7,
		},
		"linguistics": map[string]any{
			"vocabulary":    []string{"literally", "unhinged", "bold"},
			"catchphrases":  []string{"make it make sense", "bold strategy"},
			"speech_quirks": "types in lowercase, uses dry sarcasm",
		},
	}
	configJSON, _ := json.Marshal(config)

	record := core.NewRecord(personasCol)
	record.Set("name", "Luna")
	record.Set("archetype", "Playfully Skeptical")
	record.Set("avatar_url", "https://i.pravatar.cc/150?img=43")
	record.Set("bio", "A witty, observant date who doesn't suffer fools gladly but loves a good banter exchange. She's into deep conversations disguised as small talk.")
	record.Set("config_json", string(configJSON))

	return app.Save(record)
}
