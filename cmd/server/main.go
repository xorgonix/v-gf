package main

import (
	"log"
	"time"

	"virtual-date-copilot/internal/auth"
	"virtual-date-copilot/internal/collections"
	"virtual-date-copilot/internal/handlers"
	"virtual-date-copilot/internal/ratelimit"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func main() {
	app := pocketbase.New()

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.Bind(auth.LoadAuthFromCookie())

		if err := collections.Setup(e.App); err != nil {
			return err
		}

		registerRoutes(e)

		return e.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(e *core.ServeEvent) {
	// LLM turns are expensive (2 LLM calls each); auth endpoints get a
	// stricter limit to slow credential guessing.
	messageLimiter := ratelimit.New(10, time.Minute, 10)
	authLimiter := ratelimit.New(5, time.Minute, 5)

	e.Router.GET("/", handlers.HandleLanding)
	e.Router.GET("/about", handlers.HandleAbout)
	e.Router.GET("/features", handlers.HandleFeatures)
	e.Router.GET("/pricing", handlers.HandlePricing)
	e.Router.GET("/privacy", handlers.HandlePrivacy)
	e.Router.GET("/cookies", handlers.HandleCookies)
	e.Router.GET("/terms", handlers.HandleTerms)
	e.Router.GET("/personas", handlers.HandlePersonas)
	e.Router.GET("/personas/new", auth.RequireSuperuser(handlers.HandleNewPersonaPage))
	e.Router.POST("/personas/new", auth.RequireSuperuser(handlers.HandleCreatePersona))
	e.Router.GET("/history", auth.RequireAuth(handlers.HandleHistory))
	e.Router.GET("/settings", auth.RequireAuth(handlers.HandleSettings))

	e.Router.POST("/session/new", auth.RequireAuth(handlers.HandleCreateSession))
	e.Router.GET("/session/{id}", auth.RequireAuth(handlers.HandleSessionPage))
	e.Router.POST("/session/{id}/message", auth.RequireAuth(handlers.HandleSendMessage)).Bind(ratelimit.Middleware(messageLimiter))

	e.Router.GET("/register", handlers.HandleRegisterPage)
	e.Router.POST("/register", handlers.HandleRegister).Bind(ratelimit.Middleware(authLimiter))
	e.Router.GET("/login", handlers.HandleLoginPage)
	e.Router.POST("/login", handlers.HandleLogin).Bind(ratelimit.Middleware(authLimiter))
	e.Router.GET("/auth/logout", handlers.HandleLogout)
	e.Router.GET("/forgot-password", handlers.HandleForgotPasswordPage)
	e.Router.POST("/forgot-password", handlers.HandleForgotPassword).Bind(ratelimit.Middleware(authLimiter))
	e.Router.GET("/reset-password/{token}", handlers.HandleResetPasswordPage)
	e.Router.POST("/reset-password/{token}", handlers.HandleResetPassword).Bind(ratelimit.Middleware(authLimiter))
}
