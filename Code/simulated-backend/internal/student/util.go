package student

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/labstack/echo/v4"
)

type StudentController struct {
	Group  *echo.Group
	hasura graphql.Client
}

func NewStudentController(base util.Group, hasura graphql.Client) *StudentController {
	sc := &StudentController{hasura: hasura}
	sc.RegisterRoutes(base)
	return sc
}
