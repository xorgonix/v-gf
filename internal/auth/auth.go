package auth

import (
	"net/http"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/hook"
)

func LoadAuthFromCookie() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       "loadAuthFromCookie",
		Priority: -5,
		Func: func(e *core.RequestEvent) error {
			if e.Auth != nil {
				return e.Next()
			}

			cookie, err := e.Request.Cookie("auth_token")
			if err != nil || cookie.Value == "" {
				return e.Next()
			}

			record, tokenErr := e.App.FindAuthRecordByToken(cookie.Value, core.TokenTypeAuth)
			if tokenErr != nil {
				return e.Next()
			}

			e.Auth = record
			return e.Next()
		},
	}
}

func EnsureGuestAuth() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       "ensureGuestAuth",
		Priority: -6,
		Func: func(e *core.RequestEvent) error {
			if e.Auth != nil {
				return e.Next()
			}

			guestRecord, err := e.App.FindAuthRecordByEmail("users", "guest@local.test")
			if err != nil {
				usersCol, colErr := e.App.FindCollectionByNameOrId("users")
				if colErr != nil {
					return e.Next()
				}
				record := core.NewRecord(usersCol)
				record.SetEmail("guest@local.test")
				record.SetPassword("guest_local_test_v1")
				if saveErr := e.App.Save(record); saveErr != nil {
					return e.Next()
				}
				guestRecord = record
			}

			token, err := guestRecord.NewAuthToken()
			if err != nil {
				return e.Next()
			}

			cookie := &http.Cookie{
				Name:     "auth_token",
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   int(7 * 24 * time.Hour / time.Second),
			}
			e.Response.Header().Add("Set-Cookie", cookie.String())
			e.Auth = guestRecord

			return e.Next()
		},
	}
}
