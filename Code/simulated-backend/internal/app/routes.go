package app

import (
	"net/http"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/authn"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/course"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/exercise"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/healthz"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/instructor"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/misc"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/student"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/submission"
	"github.com/labstack/echo/v4"
)

func (a *App) RegisterRoutes() {
	a.logger.Info("Setting up routes...")
	a.server.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/v1")
	})

	healthz.NewHealthzController(a.server)
	miscController := misc.NewMiscController(a.server, a.manifest)

	studentController := student.NewStudentController(miscController.Group, a.client.GraphqlClient)
	instructorContoller := instructor.NewInstructorController(miscController.Group, a.client.GraphqlClient)

	studentCourseController := course.NewStudentCourseController(studentController.Group, a.client.GraphqlClient)
	instructorCourseController := course.NewInstructorCourseController(instructorContoller.Group, a.client.GraphqlClient, a.client.MinioClient, a.client.AiClient)

	studentExerciseController := exercise.NewStudentExerciseController(studentCourseController.Group, a.client.GraphqlClient, a.client.MinioClient, a.client.GraderClient)
	instructorExerciseController := exercise.NewInstructorExerciseController(instructorCourseController.Group, a.client.GraphqlClient, a.client.MinioClient, a.client.AiClient)

	submission.NewStudentSubmissionController(studentExerciseController.Group, a.client.GraphqlClient, a.client.MinioClient)
	submission.NewInstructorSubmissionController(instructorExerciseController.Group, a.client.GraphqlClient)

	authn.NewAuthnController(miscController.Group, &a.config.OAuth)

}
