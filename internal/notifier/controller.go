package notifier

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type Controller struct {
	store *Store
}

func NewController(store *Store) *Controller {
	return &Controller{store: store}
}

func (c *Controller) Create(e *echo.Context) error {
	ctx := e.Request().Context()

	var req CreateRequest
	if err := e.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	err := c.store.CreateNotifier(ctx, req.Slug, req.Name, req.Color, req.Url)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return e.JSON(http.StatusCreated, req)
}

func (c *Controller) Delete(e *echo.Context) error {
	ctx := e.Request().Context()

	idParam := e.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := c.store.DeleteNotifier(ctx, id); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return e.JSON(http.StatusOK, DeleteResponse{Id: id})
}

func (c *Controller) Update(e *echo.Context) error {

	ctx := e.Request().Context()

	idParam := e.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	var req CreateRequest
	if err := e.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := c.store.UpdateNotifier(ctx, id, req.Name, req.Color, req.Url); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return e.JSON(http.StatusOK, UpdateResponse{Id: id, Name: req.Name, Color: req.Color})
}
