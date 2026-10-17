package handlers

import (
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/mailer"
)

// isSecureRequest reports whether the request arrived over TLS (directly or
// via a reverse proxy), so cookies can be marked Secure only when it matters.
func isSecureRequest(e *core.RequestEvent) bool {
	if e.Request.TLS != nil {
		return true
	}
	return strings.EqualFold(e.Request.Header.Get("X-Forwarded-Proto"), "https")
}

func HandleLoginPage(e *core.RequestEvent) error {
	if e.Auth != nil {
		return e.Redirect(http.StatusFound, "/")
	}
	return renderPage(e, "templates/pages/login.tmpl", map[string]interface{}{
		"Title":   "Login",
		"Error":   e.Request.URL.Query().Get("error"),
		"Success": e.Request.URL.Query().Get("success"),
	})
}

func HandleLogin(e *core.RequestEvent) error {
	e.Request.ParseForm()
	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")

	if email == "" || password == "" {
		return e.Redirect(http.StatusFound, "/login?error=Email+and+password+are+required")
	}

	suRecord, suErr := e.App.FindAuthRecordByEmail(core.CollectionNameSuperusers, email)

	if suErr == nil && suRecord != nil {
		if !suRecord.ValidatePassword(password) {
			return e.Redirect(http.StatusFound, "/login?error=Invalid+email+or+password")
		}
		usersCol, _ := e.App.FindCollectionByNameOrId("users")
		existing, _ := e.App.FindAuthRecordByEmail("users", email)
		if existing == nil {
			newUser := core.NewRecord(usersCol)
			newUser.Set("name", suRecord.GetString("name"))
			newUser.SetEmail(email)
			newUser.SetPassword(password)
			if err := e.App.Save(newUser); err != nil {
				return e.Redirect(http.StatusFound, "/login?error=Failed+to+create+user+record")
			}
			existing, _ = e.App.FindAuthRecordByEmail("users", email)
		}
		token, err := existing.NewAuthToken()
		if err != nil {
			return e.Redirect(http.StatusFound, "/login?error=Failed+to+authenticate")
		}
		setAuthCookie(e, token)
		return e.Redirect(http.StatusFound, "/?success=Welcome+back!")
	}

	user, err := e.App.FindAuthRecordByEmail("users", email)
	if err != nil {
		return e.Redirect(http.StatusFound, "/login?error=Invalid+email+or+password")
	}

	if !user.ValidatePassword(password) {
		return e.Redirect(http.StatusFound, "/login?error=Invalid+email+or+password")
	}

	token, err := user.NewAuthToken()
	if err != nil {
		return e.Redirect(http.StatusFound, "/login?error=Failed+to+authenticate")
	}

	setAuthCookie(e, token)
	return e.Redirect(http.StatusFound, "/?success=Welcome+back!")
}

func HandleRegisterPage(e *core.RequestEvent) error {
	if e.Auth != nil {
		return e.Redirect(http.StatusFound, "/")
	}
	return renderPage(e, "templates/pages/register.tmpl", map[string]interface{}{"Title": "Register", "Error": e.Request.URL.Query().Get("error")})
}

func HandleRegister(e *core.RequestEvent) error {
	e.Request.ParseForm()
	name := strings.TrimSpace(e.Request.FormValue("name"))
	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")
	confirmPassword := e.Request.FormValue("confirm_password")

	if name == "" || email == "" || password == "" {
		return e.Redirect(http.StatusFound, "/register?error=All+fields+are+required")
	}
	if password != confirmPassword {
		return e.Redirect(http.StatusFound, "/register?error=Passwords+do+not+match")
	}
	if len(password) < 8 {
		return e.Redirect(http.StatusFound, "/register?error=Password+must+be+at+least+8+characters")
	}

	collection, err := e.App.FindCollectionByNameOrId("users")
	if err != nil {
		return e.Redirect(http.StatusFound, "/register?error=System+error")
	}

	existing, _ := e.App.FindAuthRecordByEmail("users", email)
	if existing != nil {
		return e.Redirect(http.StatusFound, "/register?error=An+account+with+this+email+already+exists")
	}

	record := core.NewRecord(collection)
	record.Set("name", name)
	record.SetEmail(email)
	record.SetPassword(password)
	record.Set("emailVisibility", false)
	record.Set("verified", false)

	if err := e.App.Save(record); err != nil {
		return e.Redirect(http.StatusFound, "/register?error=Could+not+create+account")
	}

	authRecord, err := e.App.FindAuthRecordByEmail("users", email)
	if err != nil {
		return e.Redirect(http.StatusFound, "/register?error=Account+created+but+could+not+login")
	}

	token, err := authRecord.NewAuthToken()
	if err != nil {
		return e.Redirect(http.StatusFound, "/register?error=Account+created+but+could+not+login")
	}

	setAuthCookie(e, token)
	return e.Redirect(http.StatusFound, "/?success=Account+created+successfully")
}

func setAuthCookie(e *core.RequestEvent, token string) {
	cookie := &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecureRequest(e),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 7,
	}
	e.Response.Header().Add("Set-Cookie", cookie.String())
}

func HandleLogout(e *core.RequestEvent) error {
	cookie := &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	}
	e.Response.Header().Add("Set-Cookie", cookie.String())
	return e.Redirect(http.StatusFound, "/")
}

func HandleForgotPasswordPage(e *core.RequestEvent) error {
	if e.Auth != nil {
		return e.Redirect(http.StatusFound, "/")
	}
	return renderPage(e, "templates/pages/forgot_password.tmpl", map[string]interface{}{
		"Title":   "Forgot Password",
		"Error":   e.Request.URL.Query().Get("error"),
		"Success": e.Request.URL.Query().Get("success"),
	})
}

func HandleForgotPassword(e *core.RequestEvent) error {
	e.Request.ParseForm()
	email := strings.TrimSpace(e.Request.FormValue("email"))
	if email == "" {
		return e.Redirect(http.StatusFound, "/forgot-password?error=Please+enter+your+email+address")
	}

	var fallbackLink string
	authRecord, err := e.App.FindAuthRecordByEmail("users", email)
	if err == nil && authRecord != nil {
		if resetToken, tokenErr := authRecord.NewPasswordResetToken(); tokenErr == nil {
			link := resetURL(e, resetToken)
			if mailErr := sendResetEmail(e, email, link); mailErr != nil {
				// No SMTP configured (typical for local dev) — surface the
				// link directly instead of pretending an email was sent.
				log.Printf("[auth] reset email send failed for %s: %v", email, mailErr)
				fallbackLink = link
			}
		} else {
			log.Printf("[auth] failed to create reset token for %s: %v", email, tokenErr)
		}
	}

	if fallbackLink != "" {
		return renderPage(e, "templates/pages/forgot_password.tmpl", map[string]interface{}{
			"Title":     "Forgot Password",
			"Success":   "Email delivery is not configured, so here is your reset link directly:",
			"ResetLink": fallbackLink,
		})
	}

	return e.Redirect(http.StatusFound, "/forgot-password?success=If+an+account+with+that+email+exists,+a+reset+link+has+been+sent")
}

func resetURL(e *core.RequestEvent, token string) string {
	scheme := "http"
	if e.Request.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/reset-password/%s", scheme, e.Request.Host, token)
}

func sendResetEmail(e *core.RequestEvent, to, link string) error {
	settings := e.App.Settings()
	msg := &mailer.Message{
		From: mail.Address{
			Name:    settings.Meta.SenderName,
			Address: settings.Meta.SenderAddress,
		},
		To: []mail.Address{
			{Address: to},
		},
		Subject: "Reset your Virtual Date Copilot password",
		HTML: fmt.Sprintf(`<p>We received a request to reset your password.</p>
<p><a href="%s">Click here to choose a new password</a></p>
<p>If you didn't request this, you can safely ignore this email. The link expires shortly.</p>
<p style="color:#888">Link: %s</p>`, link, link),
	}
	return e.App.NewMailClient().Send(msg)
}

func HandleResetPasswordPage(e *core.RequestEvent) error {
	if e.Auth != nil {
		return e.Redirect(http.StatusFound, "/")
	}
	token := e.Request.PathValue("token")
	if token == "" {
		return e.Redirect(http.StatusFound, "/forgot-password?error=Missing+reset+token")
	}
	return renderPage(e, "templates/pages/reset_password.tmpl", map[string]interface{}{
		"Title": "Reset Password",
		"Token": token,
		"Error": e.Request.URL.Query().Get("error"),
	})
}

func HandleResetPassword(e *core.RequestEvent) error {
	e.Request.ParseForm()
	token := e.Request.FormValue("token")
	password := e.Request.FormValue("password")
	confirmPassword := e.Request.FormValue("confirm_password")

	if token == "" {
		return e.Redirect(http.StatusFound, "/forgot-password?error=Missing+reset+token")
	}
	if password == "" || len(password) < 8 {
		return e.Redirect(http.StatusFound, "/reset-password/"+token+"?error=Password+must+be+at+least+8+characters")
	}
	if password != confirmPassword {
		return e.Redirect(http.StatusFound, "/reset-password/"+token+"?error=Passwords+do+not+match")
	}

	authRecord, err := e.App.FindAuthRecordByToken(token, core.TokenTypePasswordReset)
	if err != nil || authRecord == nil {
		return e.Redirect(http.StatusFound, "/forgot-password?error=Invalid+or+expired+reset+token")
	}

	authRecord.SetPassword(password)
	if err := e.App.Save(authRecord); err != nil {
		return e.Redirect(http.StatusFound, "/forgot-password?error=Failed+to+reset+password")
	}

	return e.Redirect(http.StatusFound, "/login?success=Password+reset+successfully")
}
