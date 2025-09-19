package submission

import (
	"net/http"
	"strconv"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

func (sc *StudentSubmissionController) HandleGetStudentSubmissionDetailRequest(c echo.Context) error {
	// TODO: TASK-116
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	submissionIdParam := c.Param("submission_id")
	semesterQuery := c.QueryParam("semester")

	// input conversion
	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	courseId, err := strconv.Atoi(courseIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "course id", err)
		return err
	}

	exerciseId, err := strconv.Atoi(exerciseIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "exercise id", err)
		return err
	}

	submissionId, err := strconv.Atoi(submissionIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "submission id", err)
	}

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// user verification
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// course verification
	if errType, err := util.CourseVerification(sc.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// exercise verification
	if errType, err := util.ExerciseVerification(sc.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// submission verification
	if errType, err := util.SubmissionVerification(sc.hasura, submissionId); err != nil {
		errType(c, err)
		return err
	}

	// user-course verification
	if errType, err := util.UserAuthentication(sc.hasura, userId, courseId, "student"); err != nil {
		errType(c, err)
		return err
	}

	// course-exercise verification
	if errType, err := util.CourseExerciseVerification(sc.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// exercise-submission verification
	if errType, err := util.ExerciseSubmissionVerification(sc.hasura, exerciseId, submissionId); err != nil {
		errType(c, err)
		return err
	}

	// get submission detail
	studentSubmissionDetail, err := sc.processGetStudentSubmissionDetailRequest(userId, courseId, exerciseId, submissionId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, studentSubmissionDetail)

	return nil
}

func (sc *StudentSubmissionController) HandleDownloadStudentSubmissionRequest(c echo.Context) error {
	// TODO: TASK-109
	sc.processDownloadStudentSubmissionReqeust()
	c.String(http.StatusNotImplemented, "")
	return nil
}

func (sc *StudentSubmissionController) HandleGetStudentStyleSuggestionRequest(c echo.Context) error {
	// TODO: TASK-172
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	submissionIdParam := c.Param("submission_id")
	semesterQuery := c.QueryParam("semester")

	// input conversion
	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	courseId, err := strconv.Atoi(courseIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "course id", err)
		return err
	}

	exerciseId, err := strconv.Atoi(exerciseIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "exercise id", err)
		return err
	}

	submissionId, err := strconv.Atoi(submissionIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "submission id", err)
	}

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// user verification
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// course verification
	if errType, err := util.CourseVerification(sc.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// exercise verification
	if errType, err := util.ExerciseVerification(sc.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// submission verification
	if errType, err := util.SubmissionVerification(sc.hasura, submissionId); err != nil {
		errType(c, err)
		return err
	}

	// user-course verification
	if errType, err := util.UserAuthentication(sc.hasura, userId, courseId, "student"); err != nil {
		errType(c, err)
		return err
	}

	// course-exercise verification
	if errType, err := util.CourseExerciseVerification(sc.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// exercise-submission verification
	if errType, err := util.ExerciseSubmissionVerification(sc.hasura, exerciseId, submissionId); err != nil {
		errType(c, err)
		return err
	}

	studentStyleSuggestion, err := sc.processGetStudentStyleSuggestionRequest(userId, courseId, exerciseId, submissionId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	if studentStyleSuggestion == nil {
		c.JSON(http.StatusNoContent, nil)
	} else {
		c.JSON(http.StatusOK, studentStyleSuggestion)
	}

	return nil
}
