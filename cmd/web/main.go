package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	queries "github.com/Struck713/sinker/internal/db"
	"github.com/Struck713/sinker/internal/notification"
	"github.com/Struck713/sinker/internal/notifier"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// go:embed ./sql/schema.sql
var ddl string

func main() {

	ctx := context.Background()

	db, err := sql.Open("sqlite", "./app.db")
	if err != nil {
		fmt.Errorf("failed to open db: %s", err.Error())
	}

	// create tables
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		fmt.Errorf("failed to write schema: %s", err.Error())
	}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// health check
	e.GET("/", func(e *echo.Context) error { return e.NoContent(http.StatusOK) })

	store := queries.New(db)

	// notifier controller
	notifierController := notifier.NewController(store)
	notifier := e.Group("/notifier")
	{
		notifier.POST("", notifierController.Create)
		notifier.DELETE("/:id", notifierController.Delete)
		notifier.PATCH("/:id", notifierController.Update)
	}

	// notification controller
	notificationController := notification.NewController(store)
	e.POST("/:slug", notificationController.Notify)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
