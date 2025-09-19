package instructor

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/labstack/echo/v4"
)

type InstructorController struct {
	Group  *echo.Group
	hasura graphql.Client
}

func NewInstructorController(base util.Group, hasura graphql.Client) *InstructorController {
	ic := &InstructorController{hasura: hasura}
	ic.RegisterRoutes(base)
	return ic
}
