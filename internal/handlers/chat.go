package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"

	"virtual-date-copilot/internal/engine"
	"virtual-date-copilot/internal/models"

	"github.com/pocketbase/pocketbase/core"
)

func renderPage(e *core.RequestEvent, pageName string, data any) error {
	files := []string{"templates/layouts/base.tmpl", pageName}
	tmpl, parseErr := template.New("").Funcs(template.FuncMap{
		"default": func(def interface{}, given ...interface{}) interface{} {
			if len(given) == 0 || (len(given) == 1 && given[0] == nil) {
				return def
			}
			if s, ok := given[0].(string); ok && s == "" {
				return def
			}
			return given[0]
		},
	}).ParseFiles(files...)

	if parseErr != nil {
		return e.InternalServerError("Template parse error", parseErr)
	}

	var sb strings.Builder
	if execErr := tmpl.ExecuteTemplate(&sb, "base.tmpl", data); execErr != nil {
		return e.InternalServerError("Template execute error", execErr)
	}

	return e.HTML(http.StatusOK, sb.String())
}

func renderPartial(e *core.RequestEvent, partialName string, data any) error {
	tmpl, parseErr := template.New("").Funcs(template.FuncMap{
		"default": func(def interface{}, given ...interface{}) interface{} {
			if len(given) == 0 || (len(given) == 1 && given[0] == nil) {
				return def
			}
			if s, ok := given[0].(string); ok && s == "" {
				return def
			}
			return given[0]
		},
	}).ParseFiles(partialName)

	if parseErr != nil {
		return e.InternalServerError("Template parse error", parseErr)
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

	var personaConfig models.PersonaConfig
	if cfgRaw := personaRec.GetString("config_json"); cfgRaw != "" {
		if err := json.Unmarshal([]byte(cfgRaw), &personaConfig); err != nil {
			return e.InternalServerError("Invalid persona config", err)
		}
	}
	personaConfig.Name = personaRec.GetString("name")
	personaConfig.VoiceDirective = personaConfig.VoiceDirective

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

	personaRec, err := e.App.FindRecordById("personas", sessionRec.GetString("persona"))
	if err != nil {
		return e.NotFoundError("Persona not found", err)
	}

	personaName := personaRec.GetString("name")

	messages, err := e.App.FindRecordsByFilter("messages", fmt.Sprintf("session='%s'", sessionID), "-created", 100, 0)
	if err != nil {
		messages = nil
	}

	var state models.SessionState
	if raw := sessionRec.GetString("current_state_json"); raw != "" {
		json.Unmarshal([]byte(raw), &state)
	}

	type messageView struct {
		Sender  string
		Content string
	}
	var msgList []messageView
	for _, m := range messages {
		msgList = append(msgList, messageView{
			Sender:  m.GetString("sender"),
			Content: m.GetString("content"),
		})
	}

	return renderPage(e, "templates/pages/session.tmpl", map[string]any{
		"SessionID":  sessionID,
		"PersonaName": personaName,
		"Scenario":   sessionRec.GetString("scenario"),
		"State":      state,
		"Messages":   msgList,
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

	personaRec, err := e.App.FindRecordById("personas", sessionRec.GetString("persona"))
	if err != nil {
		return e.NotFoundError("Persona not found", err)
	}

	var personaConfig models.PersonaConfig
	if raw := personaRec.GetString("config_json"); raw != "" {
		json.Unmarshal([]byte(raw), &personaConfig)
	}
	personaConfig.Name = personaRec.GetString("name")
	personaConfig.VoiceDirective = personaConfig.VoiceDirective

	var state models.SessionState
	if raw := sessionRec.GetString("current_state_json"); raw != "" {
		json.Unmarshal([]byte(raw), &state)
	}

	result, err := engine.RunDateTurn(e.App, sessionID, personaConfig, state, sessionRec.GetString("scenario"), userContent)
	if err != nil {
		return e.InternalServerError("Pipeline error", err)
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
		})
	}

	return e.Redirect(http.StatusFound, "/session/"+sessionID)
}
