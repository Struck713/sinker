package components

import (
	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
)

func Render(ctx *echo.Context, statusCode int, t templ.Component) error {
	ctx.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTML)
	ctx.Response().WriteHeader(statusCode)
	return t.Render(ctx.Request().Context(), ctx.Response())
}
