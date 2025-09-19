package healthz

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
)

func (hc *HealthzController) RegisterRoutes(group util.Group) {
	hc.Group = group.Group("/healthz")
	hc.Group.GET("", hc.HandleHealthCheck)
}
