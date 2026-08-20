package main

import (
	"log"

	"virtual-date-copilot/internal/auth"
	"virtual-date-copilot/internal/collections"
	"virtual-date-copilot/internal/handlers"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func main() {
	app := pocketbase.New()

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.Bind(auth.EnsureGuestAuth())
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
	e.Router.GET("/", handlers.HandleLanding)
	e.Router.GET("/about", handlers.HandleAbout)
	e.Router.GET("/features", handlers.HandleFeatures)
	e.Router.GET("/pricing", handlers.HandlePricing)
	e.Router.GET("/privacy", handlers.HandlePrivacy)
	e.Router.GET("/cookies", handlers.HandleCookies)
	e.Router.GET("/terms", handlers.HandleTerms)
	e.Router.GET("/personas", handlers.HandlePersonas)
	e.Router.GET("/personas/new", handlers.HandleNewPersonaPage)
	e.Router.POST("/personas/new", handlers.HandleCreatePersona)
	e.Router.GET("/history", handlers.HandleHistory)
	e.Router.GET("/settings", handlers.HandleSettings)

	e.Router.POST("/session/new", handlers.HandleCreateSession)
	e.Router.GET("/session/{id}", handlers.HandleSessionPage)
	e.Router.POST("/session/{id}/message", handlers.HandleSendMessage)
}
