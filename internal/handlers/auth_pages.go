package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/dao"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
	"github.com/pocketbase/pocketbase/tools/hash"
	"github.com/pocketbase/pocketbase/tools/passwordhash"
)

// UserView is what we pass to templates
type UserView struct {
	ID        string
	Email     string
	Name      string
	AvatarURL string
}

// RegisterHandler shows the registration form
func HandleRegisterPage(e *core.RequestEvent) error {
	return renderAuthTemplate(e, "register", nil, nil)
}

// HandleRegister processes registration
func HandleRegister(e *core.RequestEvent) error {
	e.Request.ParseForm()

	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")
	confirm := e.Request.FormValue("confirm_password")
	name := strings.TrimSpace(e.Request.FormValue("name"))

	// Validation
	var errors map[string]string = make(map[string]string)

	if email == "" {
		errors["email"] = "Email is required"
	} else if !strings.Contains(email, "@") {
		errors["email"] = "Please enter a valid email"
	}

	if password == "" {
		errors["password"] = "Password is required"
	} else if len(password) < 8 {
		errors["password"] = "Password must be at least 8 characters"
	}

	if password != confirm {
		errors["confirm_password"] = "Passwords do not match"
	}

	if len(errors) > 0 {
		return renderAuthTemplate(e, "register", map[string]any{
			"Email": email,
			"Name":  name,
		}, errors)
	}

	// Check if user already exists
	existingUser, err := e.App.Dao().FindUserByEmail(email)
	if err == nil && existingUser != nil {
		errors["email"] = "An account with this email already exists"
		return renderAuthTemplate(e, "register", map[string]any{
			"Email": email,
			"Name":  name,
		}, errors)
	}

	// Create a new user record
	usersCol, _ := e.App.Dao().FindCollectionByNameOrId("users")
	if usersCol == nil {
		return e.InternalServerError("Users collection not found", nil)
	}

	record := core.NewRecord(usersCol)
	record.Set("email", email)

	// Set optional name/avatar
	if name != "" {
		// We can also set a name on the users record if we added it as a field
		// For now we'll store avatar_url if available
	}

	// Set the password (this uses PocketBase's hashing)
	record.SetPassword(password)

	// Generate and set the token for auto-login after registration
	if err := e.App.Dao().SaveRecord(record); err != nil {
		errors["_general"] = fmt.Sprintf("Failed to create user: %v", err)
		return renderAuthTemplate(e, "register", map[string]any{
			"Email": email,
			"Name":  name,
		}, errors)
	}

	// Auto-login after registration
	token, err := record.NewAuthToken()
	if err != nil {
		return e.InternalServerError("Failed to create auth token", err)
	}

	http.SetCookie(e.Response, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   604800,
	})

	// Set the authenticated user ID in session
	setAuthCookie(e, record.Id)

	// Redirect to home or the page they were trying to reach
	redirect := e.Request.FormValue("redirect")
	if redirect == "" {
		redirect = "/"
	}

	// Clean redirect path to prevent XSS
	if !strings.HasPrefix(redirect, "/") {
		redirect = "/"
	}

	return e.Redirect(http.StatusFound, redirect)
}

// LoginPage shows the login form
func HandleLoginPage(e *core.RequestEvent) error {
	return renderAuthTemplate(e, "login", nil, nil)
}

// HandleLogin processes login
func HandleLogin(e *core.RequestEvent) error {
	e.Request.ParseForm()

	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")
	redirect := e.Request.FormValue("redirect")

	var errors map[string]string = make(map[string]string)

	user, err := e.App.Dao().FindUserByEmail(email)
	if err != nil || user == nil {
		errors["email"] = "No account found with this email"
		return renderAuthTemplate(e, "login", map[string]any{
			"Email": email,
		}, errors)
	}

	if !user.ValidatePassword(password) {
		errors["password"] = "Incorrect password"
		return renderAuthTemplate(e, "login", map[string]any{
			"Email": email,
		}, errors)
	}

	// Create auth token (24h)
	token, err := user.NewAuthToken()
	if err != nil {
		return e.InternalServerError("Failed to create auth token", err)
	}

	http.SetCookie(e.Response, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   604800,
	})

	setAuthCookie(e, user.Id)

	if redirect == "" || !strings.HasPrefix(redirect, "/") {
		redirect = "/"
	}

	return e.Redirect(http.StatusFound, redirect)
}

// HandleLogout logs out the user
func HandleLogout(e *core.RequestEvent) error {
	http.SetCookie(e.Response, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	http.SetCookie(e.Response, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	e.Auth = nil

	return e.Redirect(http.StatusFound, "/login")
}

// HandleForgotPassword shows the forgot password form
func HandleForgotPasswordPage(e *core.RequestEvent) error {
	return renderAuthTemplate(e, "forgot_password", nil, nil)
}

// HandleForgotPassword processes password reset
func HandleForgotPassword(e *core.RequestEvent) error {
	e.Request.ParseForm()
	email := strings.TrimSpace(e.Request.FormValue("email"))

	var errors map[string]string = make(map[string]string)

	user, err := e.App.Dao().FindUserByEmail(email)
	if err != nil || user == nil {
		errors["email"] = "No account found with this email"
		return renderAuthTemplate(e, "forgot_password", map[string]any{
			"Email": email,
		}, errors)
	}

	// Generate reset token
	resetToken, err := user.NewResetPasswordToken(time.Hour * 24)
	if err != nil {
		return e.InternalServerError("Failed to generate reset token", err)
	}

	// In a real app, send this via email
	// For now, store it temporarily and show link (in dev mode only)
	resetURL := fmt.Sprintf("/reset-password/%s", resetToken)

	return renderAuthTemplate(e, "forgot_password", map[string]any{
		"ResetURL": resetURL,
		"Email":    email,
	}, nil)
}

// HandleResetPasswordPage shows the reset form
func HandleResetPasswordPage(e *core.RequestEvent) error {
	token := e.Request.PathValue("token")

	return renderAuthTemplate(e, "reset_password", map[string]any{
		"Token": token,
	}, nil)
}

// HandleResetPassword processes the password reset
func HandleResetPassword(e *core.RequestEvent) error {
	e.Request.ParseForm()
	token := strings.TrimSpace(e.Request.FormValue("token"))
	password := e.Request.FormValue("password")
	confirm := e.Request.FormValue("confirm_password")

	var errors map[string]string = make(map[string]string)

	if password == "" {
		errors["password"] = "Password is required"
	} else if len(password) < 8 {
		errors["password"] = "Password must be at least 8 characters"
	}

	if password != confirm {
		errors["confirm_password"] = "Passwords do not match"
	}

	if len(errors) > 0 {
		return renderAuthTemplate(e, "reset_password", map[string]any{
			"Token": token,
		}, errors)
	}

	// Verify token and get user
	_, record, err := e.App.Dao().VerifyUserResetPasswordToken(token)
	if err != nil {
		return e.NotFoundError("Invalid or expired reset token", err)
	}

	// Set new password
	record.Set("passwordHash", passwordhash.GenerateSHA256(password))
	record.Set("tokenKey", hash.CryptoRandom(50))

	if err := e.App.Dao().SaveRecord(record); err != nil {
		errors["_general"] = "Failed to update password"
		return renderAuthTemplate(e, "reset_password", map[string]any{
			"Token": token,
		}, errors)
	}

	return e.Redirect(http.StatusFound, "/login")
}

// renderAuthTemplate renders auth pages with error handling
func renderAuthTemplate(e *core.RequestEvent, pageName string, data map[string]any, errors map[string]string) error {
	if data == nil {
		data = make(map[string]any)
	}
	data["Errors"] = errors
	data["Title"] = "Authentication — Virtual Date Copilot"
	data["Authenticated"] = e.Auth != nil

	tmplFiles := []string{
		"templates/layouts/base_auth.tmpl",
		fmt.Sprintf("templates/pages/%s.tmpl", pageName),
	}

	tmpl, err := template.New("").Funcs(template.FuncMap{
		"default": func(def interface{}, given ...interface{}) interface{} {
			if len(given) == 0 || (len(given) == 1 && given[0] == nil) {
				return def
			}
			if s, ok := given[0].(string); ok && s == "" {
				return def
			}
			return given[0]
		},
		"hasError": func(key string, errors map[string]string) bool {
			_, ok := errors[key]
			return ok
		},
		"getError": func(key string, errors map[string]string) string {
			if errors == nil {
				return ""
			}
			return errors[key]
		},
	}).ParseFiles(tmplFiles...)

	if err != nil {
		return e.InternalServerError("Template parse error", err)
	}

	var sb strings.Builder
	if err := tmpl.ExecuteTemplate(&sb, pageName+".tmpl", data); err != nil {
		return e.InternalServerError("Template execute error", err)
	}

	return e.HTML(http.StatusOK, sb.String())
}

// Helper functions
func setAuthCookie(e *core.RequestEvent, userID string) {
	// Already set via token in parent functions
	_ = userID
}

// generateTokenKey creates a random token for password resets
func generateTokenKey() string {
	bytes := make([]byte, 50)
	if _, err := rand.Read(bytes); err != nil {
		return ""
	}
	return base64.URLEncoding.EncodeToString(bytes)
}

// Ensure we use the right types from PocketBase
var _ = dao.Dao{}
var _ = models.BaseModel{}
var _ = schema.FieldType{}
