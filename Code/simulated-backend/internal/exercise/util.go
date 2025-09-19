package exercise

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go"
)

type StudentExerciseController struct {
	Group  *echo.Group
	hasura graphql.Client
	minio  *minio.Client
	grader *client.GraderExecClient
}

func NewStudentExerciseController(base util.Group, hasura graphql.Client, minio *minio.Client, grader *client.GraderExecClient) *StudentExerciseController {
	sc := &StudentExerciseController{hasura: hasura, minio: minio, grader: grader}
	sc.RegisterRoutes(base)
	return sc
}

type InstructorExerciseController struct {
	Group  *echo.Group
	hasura graphql.Client
	minio  *minio.Client
	ai     *client.AiClient
}

func NewInstructorExerciseController(base util.Group, hasura graphql.Client, minio *minio.Client, ai *client.AiClient) *InstructorExerciseController {
	ic := &InstructorExerciseController{hasura: hasura, minio: minio, ai: ai}
	ic.RegisterRoutes(base)
	return ic
}
