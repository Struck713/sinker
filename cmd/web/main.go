package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"

	queries "github.com/Struck713/sinker/internal/db"
	"github.com/Struck713/sinker/internal/notification"
	"github.com/Struck713/sinker/internal/web"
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

	webController := web.NewController(store)
	notificationController := notification.NewController(store)
	e.GET("/", webController.Get)
	e.POST("/", webController.Create)
	e.GET("/:slug", webController.Get)
	e.POST("/:slug", notificationController.Notify)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
