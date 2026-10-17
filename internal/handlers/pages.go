package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"virtual-date-copilot/internal/models"

	"github.com/pocketbase/pocketbase/core"
)

type personaViewFull struct {
	ID        string
	Name      string
	Archetype string
	AvatarURL string
	Bio       string
	Config    personaConfigView
}

type personaConfigView struct {
	DepthScore         int
	DefensivenessScore int
	DensityScore       int
	EffortScore        int
}

func HandleLanding(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/landing.tmpl", map[string]any{
		"Title":   "Virtual Date Copilot — Practice Dating Conversations",
		"Success": e.Request.URL.Query().Get("success"),
	})
}

func HandleAbout(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/about.tmpl", map[string]any{
		"Title": "About — Virtual Date Copilot",
		"Date":  time.Now().Format("January 2, 2006"),
	})
}

func HandleFeatures(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/features.tmpl", map[string]any{
		"Title": "Features — Virtual Date Copilot",
	})
}

func HandlePrivacy(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/privacy.tmpl", map[string]any{
		"Title": "Privacy Policy",
		"Date":  time.Now().Format("January 2, 2006"),
	})
}

func HandlePricing(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/pricing.tmpl", map[string]any{
		"Title": "Pricing — Virtual Date Copilot",
	})
}

func HandleCookies(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/cookies.tmpl", map[string]any{
		"Title": "Cookie Policy",
		"Date":  time.Now().Format("January 2, 2006"),
	})
}

func HandleTerms(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/terms.tmpl", map[string]any{
		"Title": "Terms of Service",
		"Date":  time.Now().Format("January 2, 2006"),
	})
}

func HandlePersonas(e *core.RequestEvent) error {
	personas, err := e.App.FindRecordsByFilter("personas", "", "-created", 50, 0)
	if err != nil {
		personas = nil
	}

	var personaList []personaViewFull
	for _, p := range personas {
		pc := personaConfigView{}
		if raw := p.GetString("config_json"); raw != "" {
			var cfg struct {
				Mechanics struct {
					DensityScore int `json:"density_score"`
					EffortScore  int `json:"effort_score"`
				} `json:"mechanics"`
				Psychology struct {
					DepthScore         int `json:"depth_score"`
					DefensivenessScore int `json:"defensiveness_score"`
				} `json:"psychology"`
			}
			if err := json.Unmarshal([]byte(raw), &cfg); err == nil {
				pc.DensityScore = cfg.Mechanics.DensityScore
				pc.EffortScore = cfg.Mechanics.EffortScore
				pc.DepthScore = cfg.Psychology.DepthScore
				pc.DefensivenessScore = cfg.Psychology.DefensivenessScore
			}
		}

		personaList = append(personaList, personaViewFull{
			ID:        p.Id,
			Name:      p.GetString("name"),
			Archetype: p.GetString("archetype"),
			AvatarURL: p.GetString("avatar_url"),
			Bio:       p.GetString("bio"),
			Config:    pc,
		})
	}

	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/personas.tmpl", map[string]any{
		"Title":    "Personas — Virtual Date Copilot",
		"Personas": personaList,
	})
}

func HandleNewPersonaPage(e *core.RequestEvent) error {
	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/persona_builder.tmpl", map[string]any{
		"Title": "Custom Persona Builder — Virtual Date Copilot",
	})
}

func HandleCreatePersona(e *core.RequestEvent) error {
	e.Request.ParseForm()

	name := strings.TrimSpace(e.Request.FormValue("name"))
	archetype := strings.TrimSpace(e.Request.FormValue("archetype"))
	avatarURL := strings.TrimSpace(e.Request.FormValue("avatar_url"))
	bio := strings.TrimSpace(e.Request.FormValue("bio"))
	voiceDirective := strings.TrimSpace(e.Request.FormValue("voice_directive"))
	styleRulesRaw := e.Request.FormValue("style_rules")
	catchphrasesRaw := e.Request.FormValue("catchphrases")
	speechQuirks := strings.TrimSpace(e.Request.FormValue("speech_quirks"))
	action := e.Request.FormValue("action")

	if name == "" || archetype == "" || bio == "" {
		return e.BadRequestError("Name, Archetype, and Bio are required", nil)
	}

	if avatarURL == "" {
		avatarURL = "https://i.pravatar.cc/150?img=47"
	}

	depthScore, _ := strconv.Atoi(e.Request.FormValue("depth_score"))
	defScore, _ := strconv.Atoi(e.Request.FormValue("defensiveness_score"))
	expScore, _ := strconv.Atoi(e.Request.FormValue("expressiveness_score"))
	effScore, _ := strconv.Atoi(e.Request.FormValue("effort_score"))
	denScore, _ := strconv.Atoi(e.Request.FormValue("density_score"))

	if depthScore <= 0 {
		depthScore = 5
	}
	if defScore <= 0 {
		defScore = 5
	}
	if expScore <= 0 {
		expScore = 5
	}
	if effScore <= 0 {
		effScore = 5
	}
	if denScore <= 0 {
		denScore = 5
	}

	var styleRules []string
	for _, line := range strings.Split(styleRulesRaw, "\n") {
		clean := strings.TrimSpace(line)
		if clean != "" {
			styleRules = append(styleRules, clean)
		}
	}
	if len(styleRules) == 0 {
		styleRules = []string{"Keep responses natural", "Max 2 sentences"}
	}

	var catchphrases []string
	for _, cp := range strings.Split(catchphrasesRaw, ",") {
		clean := strings.TrimSpace(cp)
		if clean != "" {
			catchphrases = append(catchphrases, clean)
		}
	}

	cfg := models.PersonaConfig{
		Name:           name,
		Archetype:      archetype,
		Bio:            bio,
		VoiceDirective: voiceDirective,
		StyleRules:     styleRules,
	}
	cfg.Mechanics.DensityScore = denScore
	cfg.Mechanics.ExpressivenessScore = expScore
	cfg.Mechanics.EffortScore = effScore
	cfg.Psychology.DepthScore = depthScore
	cfg.Psychology.DefensivenessScore = defScore
	cfg.Linguistics.Catchphrases = catchphrases
	cfg.Linguistics.SpeechQuirks = speechQuirks

	configJSON, err := json.Marshal(cfg)
	if err != nil {
		return e.InternalServerError("Failed to encode persona config", err)
	}

	personasCol, err := e.App.FindCollectionByNameOrId("personas")
	if err != nil {
		return e.InternalServerError("Personas collection not found", err)
	}

	rec := core.NewRecord(personasCol)
	rec.Set("name", name)
	rec.Set("archetype", archetype)
	rec.Set("avatar_url", avatarURL)
	rec.Set("bio", bio)
	rec.Set("config_json", string(configJSON))

	if err := e.App.Save(rec); err != nil {
		return e.InternalServerError("Failed to save persona", err)
	}

	if action == "start" {
		sessionsCol, err := e.App.FindCollectionByNameOrId("sessions")
		if err != nil {
			return e.InternalServerError("Sessions collection not found", err)
		}

		initialState := models.SessionState{
			Warmth:     depthScore,
			Trust:      10 - defScore,
			Flirtation: expScore,
			Irritation: 1,
			TurnCount:  0,
			ActiveMood: "Curious & Observant",
		}
		if initialState.Trust < 1 {
			initialState.Trust = 1
		}
		if initialState.Warmth < 1 {
			initialState.Warmth = 1
		}

		stateJSON, _ := json.Marshal(initialState)

		userID := ""
		if e.Auth != nil {
			userID = e.Auth.Id
		}

		sessionRecord := core.NewRecord(sessionsCol)
		sessionRecord.Set("persona", rec.Id)
		sessionRecord.Set("user", userID)
		sessionRecord.Set("scenario", "Coffee Shop")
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

	return e.Redirect(http.StatusFound, "/personas")
}

type sessionView struct {
	ID            string
	PersonaName   string
	Scenario      string
	MessageCount  int
	Created       string
	FormattedTime string
}

func HandleHistory(e *core.RequestEvent) error {
	var userID string
	if e.Auth != nil {
		userID = e.Auth.Id
	}

	sessions, err := e.App.FindRecordsByFilter("sessions", fmt.Sprintf("user='%s'", userID), "-created", 50, 0)
	if err != nil {
		sessions = nil
	}

	var sessionList []sessionView
	for _, s := range sessions {
		personaRec, _ := e.App.FindRecordById("personas", s.GetString("persona"))
		personaName := "Unknown"
		if personaRec != nil {
			personaName = personaRec.GetString("name")
		}

		msgs, _ := e.App.FindRecordsByFilter("messages", fmt.Sprintf("session='%s'", s.Id), "-created", 50, 0)

		created := s.GetDateTime("created")
		sessionList = append(sessionList, sessionView{
			ID:            s.Id,
			PersonaName:   personaName,
			Scenario:      s.GetString("scenario"),
			MessageCount:  len(msgs),
			Created:       created.Time().Format("2006-01-02 15:04"),
			FormattedTime: created.Time().Format("Jan 2, 2006 3:04 PM"),
		})
	}

	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/history.tmpl", map[string]any{
		"Title":    "Session History",
		"Sessions": sessionList,
	})
}

func HandleSettings(e *core.RequestEvent) error {
	cfg, err := loadLLMConfig()
	if err != nil {
		cfg = llmConfigView{}
	}

	personas, _ := e.App.FindRecordsByFilter("personas", "", "-created", 50, 0)
	var personaList []personaViewFull
	for _, p := range personas {
		personaList = append(personaList, personaViewFull{
			ID:        p.Id,
			Name:      p.GetString("name"),
			Archetype: p.GetString("archetype"),
			Bio:       p.GetString("bio"),
		})
	}

	return renderTemplate(e, []string{"templates/layouts/base.tmpl"}, "templates/pages/settings.tmpl", map[string]any{
		"Title":      "Settings",
		"LLMBaseURL": cfg.BaseURL,
		"LLModel":    cfg.Model,
		"Personas":   personaList,
	})
}

type llmConfigView struct {
	BaseURL string
	Model   string
	APIKey  string
}

func loadLLMConfig() (llmConfigView, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		return llmConfigView{}, err
	}

	var cfg llmConfigView
	if err := json.Unmarshal(data, &cfg); err != nil {
		return llmConfigView{}, err
	}
	return cfg, nil
}

func renderTemplate(e *core.RequestEvent, layoutFiles []string, pageFile string, data map[string]any) error {
	if e.Auth != nil {
		data["IsLoggedIn"] = true
		data["AuthName"] = e.Auth.GetString("name")
		_, isSU := e.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, e.Auth.GetString("email"))
		data["IsSuperuser"] = isSU
	} else {
		data["IsLoggedIn"] = false
		data["AuthName"] = ""
		data["IsSuperuser"] = false
	}

	allFiles := append(layoutFiles, pageFile)
	tmpl := getTemplate(allFiles...)
	if tmpl == nil {
		return e.InternalServerError("Template not found: "+pageFile, nil)
	}

	var sb strings.Builder
	if execErr := tmpl.ExecuteTemplate(&sb, "base.tmpl", data); execErr != nil {
		return e.InternalServerError("Template execute error", execErr)
	}

	return e.HTML(http.StatusOK, sb.String())
}
