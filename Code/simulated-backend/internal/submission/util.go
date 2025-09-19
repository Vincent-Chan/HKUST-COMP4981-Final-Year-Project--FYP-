package submission

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go"
)

type StudentSubmissionController struct {
	Group  *echo.Group
	hasura graphql.Client
	minio  *minio.Client
}

func NewStudentSubmissionController(base util.Group, hasura graphql.Client, minio *minio.Client) *StudentSubmissionController {
	sc := &StudentSubmissionController{hasura: hasura, minio: minio}
	sc.RegisterRoutes(base)
	return sc
}

type InstructorSubmissionController struct {
	Group  *echo.Group
	hasura graphql.Client
}

func NewInstructorSubmissionController(base util.Group, hasura graphql.Client) *InstructorSubmissionController {
	ic := &InstructorSubmissionController{hasura: hasura}
	ic.RegisterRoutes(base)
	return ic
}
