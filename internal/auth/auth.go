package auth

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/hook"
)

func LoadAuthFromCookie() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       "pbLoadAuthFromCookie",
		Priority: -5,
		Func: func(e *core.RequestEvent) error {
			if e.Auth != nil {
				return e.Next()
			}

			token := ""
			cookie, err := e.Request.Cookie("auth_token")
			if err == nil && cookie.Value != "" {
				token = cookie.Value
			}
			if token == "" {
				if pb, pbErr := e.Request.Cookie("pb_auth"); pbErr == nil && pb.Value != "" {
					token = pb.Value
				}
			}
			if token == "" {
				return e.Next()
			}

			record, tokenErr := e.App.FindAuthRecordByToken(token, core.TokenTypeAuth)
			if tokenErr != nil {
				return e.Next()
			}

			e.Auth = record
			return e.Next()
		},
	}
}

func RequireAuth(fn func(*core.RequestEvent) error) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if e.Auth == nil {
			e.Response.Header().Set("HX-Redirect", "/login")
			return e.Redirect(http.StatusFound, "/login")
		}
		return fn(e)
	}
}

func RequireSuperuser(fn func(*core.RequestEvent) error) func(*core.RequestEvent) error {
	return RequireAuth(func(e *core.RequestEvent) error {
		if !e.HasSuperuserAuth() {
			return e.Redirect(http.StatusFound, "/")
		}
		return fn(e)
	})
}
