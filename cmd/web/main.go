package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"

	"github.com/Struck713/sinker/internal/dashboard"
	queries "github.com/Struck713/sinker/internal/db"
	"github.com/Struck713/sinker/internal/notification"
	schema "github.com/Struck713/sinker/sql"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	_ "modernc.org/sqlite"
)

func Render(ctx *echo.Context, statusCode int, t templ.Component) error {
	ctx.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTML)
	ctx.Response().WriteHeader(statusCode)
	return t.Render(ctx.Request().Context(), ctx.Response())
}

func main() {

	ctx := context.Background()

	db, err := sql.Open("sqlite", "./app.db")
	if err != nil {
		log.Fatalf("failed to open db: %s\n", err.Error())
	}

	// create tables
	if _, err := db.ExecContext(ctx, schema.Schema); err != nil {
		log.Fatalf("failed to write schema: %s", err.Error())
	}

	store := queries.New(db)

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	dsahboardController := dashboard.NewController(store)
	notificationController := notification.NewController(store)
	e.GET("/", dsahboardController.Get)
	e.POST("/", dsahboardController.Create)
	e.GET("/:slug", dsahboardController.Get)
	e.POST("/:slug", notificationController.Notify)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
