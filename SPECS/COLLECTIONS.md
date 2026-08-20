collections.go should handle app-specific collections from scratch and custom field modifications to default collections (like users). It must never attempt to recreate built-in PocketBase system collections from scratch.  App-Specific Collections (personas, sessions, messages)
Check if the collection exists using app.FindCollectionByNameOrId("personas"). If it returns missing/nil, create it with core.NewBaseCollection("personas"), attach fields, and call app.Save().  Default PocketBase Collections (users)
Fetch the existing users collection using app.FindCollectionByNameOrId("users"). Check whether your required custom fields (e.g., avatar_url, role) already exist in users.Fields before adding missing ones and saving.  Implementation Pattern for internal/collections/collections.goGopackage collections

import "github.com/pocketbase/pocketbase/core"

func Setup(app core.App) error {
	if err := ensureUsersCollection(app); err != nil { return err }     // Modify default
	if err := ensurePersonasCollection(app); err != nil { return err }  // Create custom
	if err := ensureSessionsCollection(app); err != nil { return err }  // Create custom
	if err := ensureMessagesCollection(app); err != nil { return err }  // Create custom
	return nil
}

// Modify the default built-in users collection
func ensureUsersCollection(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil { return err }

	hasAvatar := false
	for _, f := range users.Fields {
		if f.GetName() == "avatar_url" { hasAvatar = true }
	}

	if !hasAvatar {
		users.Fields.Add(&core.TextField{Name: "avatar_url", Required: false})
		return app.Save(users)
	}
	return nil
}

// Create an app-specific custom collection
func ensurePersonasCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("personas")
	if existing != nil { return nil }

	col := core.NewBaseCollection("personas")
	col.Fields.Add(&core.TextField{Name: "name", Required: true, Max: 100})
	col.Fields.Add(&core.JSONField{Name: "config_json", Required: true})
	col.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	return app.Save(col)
}