package misc

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/manifest"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

type MiscController struct {
	Group     *echo.Group
	buildInfo *manifest.BuildInfo
}

func NewMiscController(base util.Group, buildInfo *manifest.BuildInfo) *MiscController {
	mc := &MiscController{buildInfo: buildInfo}
	mc.RegisterRoutes(base)
	return mc
}
