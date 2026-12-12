package dashboard

import (
	"net/http"

	"github.com/Struck713/sinker/internal/dashboard/components"
	"github.com/Struck713/sinker/internal/db"
	"github.com/labstack/echo/v5"
)

type Controller struct {
	store Store
}

func NewController(store Store) *Controller {
	return &Controller{store: store}
}

func (c *Controller) Get(e *echo.Context) error {

	ctx := e.Request().Context()
	slug := e.Param("slug")

	notifiers, err := c.store.GetNotifiers(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get notifiers")
	}

	if slug != "" {
		notifier, err := c.store.GetNotifierIdBySlug(ctx, slug)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "could not find notifier by slug")
		}

		notifications, err := c.store.GetNotifications(ctx, notifier.ID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to get notifications")
		}

		return components.Render(e, http.StatusOK, components.Page(notifiers, slug, notifications))
	}

	return components.Render(e, http.StatusOK, components.Page(notifiers, "", []db.Notification{}))
}

func (c *Controller) Create(e *echo.Context) error {
	ctx := e.Request().Context()

	var req CreateRequest
	if err := e.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	params := db.CreateNotifierParams{Slug: req.Slug, Type: req.Type, Name: req.Name, Color: int64(req.Color), Url: req.Url}
	_, err := c.store.CreateNotifier(ctx, params)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "failed to create notifier")
	}

	return c.Get(e)
}
