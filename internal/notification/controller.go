package notification

import (
	"net/http"

	"github.com/Struck713/webhook-relay/internal/notifier"
	"github.com/Struck713/webhook-relay/internal/webhook"
	"github.com/labstack/echo/v5"
)

type Controller struct {
	notificationStore *Store
	notifierStore     *notifier.Store
}

func NewController(notificationStore *Store, notifierStore *notifier.Store) *Controller {
	return &Controller{notificationStore: notificationStore, notifierStore: notifierStore}
}

type NotifyRequest struct {
	Message string `json:"message"`
}

func (c *Controller) Notify(e *echo.Context) error {
	ctx := e.Request().Context()

	slug := e.Param("slug")
	notifier, err := c.notifierStore.GetNotifierIdBySlug(ctx, slug)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	var req NotifyRequest
	if err := e.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := c.notificationStore.CreateNotification(ctx, notifier.Id, req.Message); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	webhook := webhook.Webhook{
		Username: notifier.Name,
		Embeds: []webhook.Embed{
			webhook.Embed{
				Author: webhook.Author{
					Url:     "https://cdn.britannica.com/70/234870-050-D4D024BB/Orange-colored-cat-yawns-displaying-teeth.jpg",
					Name:    "name",
					IconUrl: "https://cdn.britannica.com/70/234870-050-D4D024BB/Orange-colored-cat-yawns-displaying-teeth.jpg",
				},
				Thumbnail: webhook.Url{
					Url: "https://cdn.britannica.com/70/234870-050-D4D024BB/Orange-colored-cat-yawns-displaying-teeth.jpg",
				},
				Image: webhook.Url{
					Url: "https://cdn.britannica.com/70/234870-050-D4D024BB/Orange-colored-cat-yawns-displaying-teeth.jpg",
				},
				Title:       "title",
				Url:         "https://cdn.britannica.com/70/234870-050-D4D024BB/Orange-colored-cat-yawns-displaying-teeth.jpg",
				Description: "description",
				Color:       144231,
				Fields:      []webhook.Field{},
				Footer: webhook.Footer{
					Text: "footer",
				},
			},
		},
	}
	if err := webhook.Send(ctx, notifier.Url); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return e.JSON(http.StatusCreated, req)
}
