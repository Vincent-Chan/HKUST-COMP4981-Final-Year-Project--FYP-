package healthz

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (hc *HealthzController) HandleHealthCheck(c echo.Context) error {
	c.JSON(http.StatusOK, healthzResponse{
		Status: "ok",
	})
	return nil
}
