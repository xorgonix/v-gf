package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"virtual-date-copilot/internal/engine"
	"virtual-date-copilot/internal/models"

	"github.com/pocketbase/pocketbase/core"
)

func renderPage(e *core.RequestEvent, pageName string, data any) error {
	m, ok := data.(map[string]interface{})
	if !ok {
		m = make(map[string]interface{})
	}

	if e.Auth != nil {
		m["IsLoggedIn"] = true
		m["AuthName"] = e.Auth.GetString("name")
		m["Auth"] = e.Auth
		_, isSU := e.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, e.Auth.GetString("email"))
		m["IsSuperuser"] = isSU
	} else {
		m["IsLoggedIn"] = false
		m["AuthName"] = ""
		m["Auth"] = nil
		m["IsSuperuser"] = false
	}

	tmpl := getTemplate("templates/layouts/base.tmpl", pageName)
	if tmpl == nil {
		return e.InternalServerError("Template not found: "+pageName, nil)
	}

	var sb strings.Builder
	if execErr := tmpl.ExecuteTemplate(&sb, "base.tmpl", data); execErr != nil {
		return e.InternalServerError("Template execute error", execErr)
	}

	return e.HTML(http.StatusOK, sb.String())
}

func renderPartial(e *core.RequestEvent, partialName string, data any) error {
	tmpl := getTemplate(partialName)
	if tmpl == nil {
		return e.InternalServerError("Template not found: "+partialName, nil)
	}

	base := filepath.Base(partialName)
	var sb strings.Builder
	if execErr := tmpl.ExecuteTemplate(&sb, base, data); execErr != nil {
		return e.InternalServerError("Template execute error", execErr)
	}

	return e.HTML(http.StatusOK, sb.String())
}

func HandleCreateSession(e *core.RequestEvent) error {
	e.Request.ParseForm()
	personaID := e.Request.FormValue("persona")
	scenario := e.Request.FormValue("scenario")

	if personaID == "" {
		return e.BadRequestError("Persona is required", nil)
	}
	if scenario == "" {
		scenario = "Coffee Shop"
	}

	personaRec, err := e.App.FindRecordById("personas", personaID)
	if err != nil {
		return e.NotFoundError("Persona not found", err)
	}

	initialState := models.SessionState{
		Warmth:     4,
		Trust:      3,
		Flirtation: 5,
		Irritation: 1,
		TurnCount:  0,
		ActiveMood: "Casually Curious",
	}

	stateJSON, _ := json.Marshal(initialState)

	sessionsCol, err := e.App.FindCollectionByNameOrId("sessions")
	if err != nil {
		return e.InternalServerError("Sessions collection not found", err)
	}
	sessionRecord := core.NewRecord(sessionsCol)
	sessionRecord.Set("persona", personaRec.Id)
	sessionRecord.Set("user", e.Auth.Id)
	sessionRecord.Set("scenario", scenario)
	sessionRecord.Set("current_state_json", string(stateJSON))

	if err := e.App.Save(sessionRecord); err != nil {
		return e.InternalServerError("Failed to create session", err)
	}

	http.SetCookie(e.Response, &http.Cookie{
		Name:     "session_id",
		Value:    sessionRecord.Id,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(e),
		SameSite: http.SameSiteLaxMode,
	})

	return e.Redirect(http.StatusFound, "/session/"+sessionRecord.Id)
}

func HandleSessionPage(e *core.RequestEvent) error {
	sessionID := e.Request.PathValue("id")

	sessionRec, err := e.App.FindRecordById("sessions", sessionID)
	if err != nil {
		return e.NotFoundError("Session not found", err)
	}
	if sessionRec.GetString("user") != e.Auth.Id {
		return e.NotFoundError("Session not found", nil)
	}

	personaRec, err := e.App.FindRecordById("personas", sessionRec.GetString("persona"))
	if err != nil {
		return e.NotFoundError("Persona not found", err)
	}

	personaName := personaRec.GetString("name")

	// Newest-first from the DB so the most recent 100 messages are captured,
	// then reversed to chronological order for the transcript.
	messages, err := e.App.FindRecordsByFilter("messages", fmt.Sprintf("session='%s'", sessionID), "-created", 100, 0)
	if err != nil {
		messages = nil
	}

	var state models.SessionState
	if raw := sessionRec.GetString("current_state_json"); raw != "" {
		json.Unmarshal([]byte(raw), &state)
	}

	type messageView struct {
		Sender    string
		Content   string
		CreatedAt string
	}
	var msgList []messageView
	for i := len(messages) - 1; i >= 0; i-- {
		m := messages[i]
		created := m.GetDateTime("created")
		msgList = append(msgList, messageView{
			Sender:    m.GetString("sender"),
			Content:   m.GetString("content"),
			CreatedAt: created.Time().Format("3:04 PM"),
		})
	}

	return renderPage(e, "templates/pages/session.tmpl", map[string]any{
		"SessionID":   sessionID,
		"PersonaName": personaName,
		"Scenario":    sessionRec.GetString("scenario"),
		"State":       state,
		"Messages":    msgList,
	})
}

func HandleSendMessage(e *core.RequestEvent) error {
	sessionID := e.Request.PathValue("id")
	e.Request.ParseForm()
	userContent := e.Request.FormValue("content")

	if userContent == "" {
		return e.BadRequestError("Content is required", nil)
	}

	sessionRec, err := e.App.FindRecordById("sessions", sessionID)
	if err != nil {
		return e.NotFoundError("Session not found", err)
	}
	if sessionRec.GetString("user") != e.Auth.Id {
		return e.NotFoundError("Session not found", nil)
	}

	personaRec, err := e.App.FindRecordById("personas", sessionRec.GetString("persona"))
	if err != nil {
		return e.NotFoundError("Persona not found", err)
	}

	var personaConfig models.PersonaConfig
	if raw := personaRec.GetString("config_json"); raw != "" {
		json.Unmarshal([]byte(raw), &personaConfig)
	}
	personaConfig.Name = personaRec.GetString("name")
	personaConfig.Archetype = personaRec.GetString("archetype")
	personaConfig.Bio = personaRec.GetString("bio")

	var state models.SessionState
	if raw := sessionRec.GetString("current_state_json"); raw != "" {
		json.Unmarshal([]byte(raw), &state)
	}

	// Newest-first so the most recent 10 messages are captured, then walked
	// oldest→newest to build the LLM history in the right order and to pick up
	// the latest persona thought for judge continuity.
	dbMessages, _ := e.App.FindRecordsByFilter("messages", fmt.Sprintf("session='%s'", sessionID), "-created", 10, 0)
	var history []engine.ChatMessage
	var lastThought string
	for i := len(dbMessages) - 1; i >= 0; i-- {
		m := dbMessages[i]
		role := "user"
		if m.GetString("sender") == "persona" {
			role = "assistant"
			if t := m.GetString("thought_monologue"); t != "" && !strings.HasPrefix(t, "Error during judgment") {
				lastThought = t
			}
		}
		history = append(history, engine.ChatMessage{
			Role:    role,
			Content: m.GetString("content"),
		})
	}

	result, err := engine.RunDateTurn(e.Request.Context(), engine.TurnInput{
		PersonaConfig: personaConfig,
		State:         state,
		Scenario:      sessionRec.GetString("scenario"),
		UserContent:   userContent,
		History:       history,
		LastThought:   lastThought,
	})
	if err != nil {
		return e.InternalServerError("The date hit a snag (persona generation failed) — please try again.", err)
	}

	newStateJSON, _ := json.Marshal(result.NewState)
	sessionRec.Set("current_state_json", string(newStateJSON))
	if err := e.App.Save(sessionRec); err != nil {
		return e.InternalServerError("Failed to update session", err)
	}

	messagesCol, err := e.App.FindCollectionByNameOrId("messages")
	if err != nil {
		return e.InternalServerError("Messages collection not found", err)
	}

	userMsg := core.NewRecord(messagesCol)
	userMsg.Set("session", sessionRec.Id)
	userMsg.Set("sender", "user")
	userMsg.Set("content", userContent)
	userMsg.Set("state_after_json", string(newStateJSON))
	e.App.Save(userMsg)

	personaMsg := core.NewRecord(messagesCol)
	personaMsg.Set("session", sessionRec.Id)
	personaMsg.Set("sender", "persona")
	personaMsg.Set("persona", personaRec.Id)
	personaMsg.Set("content", result.ResponseText)
	personaMsg.Set("thought_monologue", result.ThoughtMonologue)
	personaMsg.Set("state_after_json", string(newStateJSON))
	e.App.Save(personaMsg)

	if e.Request.Header.Get("HX-Request") == "true" {
		return renderPartial(e, "templates/partials/message_pair.tmpl", map[string]any{
			"UserContent":    userContent,
			"PersonaName":    personaConfig.Name,
			"PersonaContent": result.ResponseText,
			"Thought":        result.ThoughtMonologue,
			"State":          result.NewState,
			"SessionID":      sessionID,
			"Now":            time.Now().Format("3:04 PM"),
		})
	}

	return e.Redirect(http.StatusFound, "/session/"+sessionID)
}
