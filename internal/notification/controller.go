package notification

import (
	"net/http"

	"github.com/Struck713/sinker/internal/db"
	"github.com/labstack/echo/v5"
)

type Controller struct {
	store Store
}

func NewController(store Store) *Controller {
	return &Controller{store: store}
}

func (c *Controller) Notify(e *echo.Context) error {
	ctx := e.Request().Context()

	slug := e.Param("slug")
	notifier, err := c.store.GetNotifierIdBySlug(ctx, slug)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	var req NotifyRequest
	if err := e.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	params := db.CreateNotificationParams{NotifierID: notifier.ID, Message: req.Message}
	if _, err := c.store.CreateNotification(ctx, params); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// notifiers.Handlers[notifier.Type].Send(ctx, notifier, req.Message)

	return e.JSON(http.StatusCreated, req)
}
