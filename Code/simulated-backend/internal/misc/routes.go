package misc

import (
	"net/http"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

func (mc *MiscController) RegisterRoutes(base util.Group) {
	mc.Group = base.Group("/v1")
	mc.Group.GET("", mc.HandleIntrospection)
	mc.Group.GET("/healthz", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/healthz")
	})
}
