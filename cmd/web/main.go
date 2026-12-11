package main

import (
	"context"
	"log"
	"net/http"

	"github.com/Struck713/sinker/internal/db"
	"github.com/Struck713/sinker/internal/notification"
	"github.com/Struck713/sinker/internal/notifier"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {

	ctx := context.Background()

	database := db.New()
	if err := database.Connect(ctx); err != nil {
		log.Fatalf("failed to connect to db")
	}

	if err := database.Migrate(ctx); err != nil {
		log.Fatalf("failed to migrate: %s", err)
	}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// health check
	e.GET("/", func(e *echo.Context) error { return e.NoContent(http.StatusOK) })

	// notifier controller
	notifierStore := notifier.NewStore(database)
	notifierController := notifier.NewController(notifierStore)
	notifier := e.Group("/notifier")
	{
		notifier.POST("", notifierController.Create)
		notifier.DELETE("/:id", notifierController.Delete)
		notifier.PATCH("/:id", notifierController.Update)
	}

	// notification controller
	notificationStore := notification.NewStore(database)
	notificationController := notification.NewController(notificationStore, notifierStore)
	e.POST("/:slug", notificationController.Notify)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
