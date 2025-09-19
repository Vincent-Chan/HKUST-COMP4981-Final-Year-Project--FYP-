package healthz

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

type healthzResponse struct {
	Status string `json:"status"`
}

type HealthzController struct {
	Group *echo.Group
}

func NewHealthzController(base util.Group) *HealthzController {
	hc := &HealthzController{}
	hc.RegisterRoutes(base)
	return hc
}
