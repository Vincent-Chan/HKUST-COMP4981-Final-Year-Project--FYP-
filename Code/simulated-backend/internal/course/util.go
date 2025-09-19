package course

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go"
)

type StudentCourseController struct {
	Group  *echo.Group
	hasura graphql.Client
}

func NewStudentCourseController(base util.Group, hasura graphql.Client) *StudentCourseController {
	sc := &StudentCourseController{hasura: hasura}
	sc.RegisterRoutes(base)
	return sc
}

type InstructorCourseController struct {
	Group  *echo.Group
	hasura graphql.Client
	minio  *minio.Client
	ai     *client.AiClient
}

func NewInstructorCourseController(base util.Group, hasura graphql.Client, minio *minio.Client, ai *client.AiClient) *InstructorCourseController {
	ic := &InstructorCourseController{hasura: hasura, minio: minio, ai: ai}
	ic.RegisterRoutes(base)
	return ic
}
