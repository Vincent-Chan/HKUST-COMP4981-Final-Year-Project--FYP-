package exercise

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

func (ic *InstructorExerciseController) HandleGetInstructorIssueListRequest(c echo.Context) error {
	// TASK-129
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	semesterQuery := c.QueryParam("semester")
	pageStr := c.QueryParam("page")

	// input conversion
	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user_id", err)
		return err
	}

	courseId, err := strconv.Atoi(courseIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "course_id", err)
		return err
	}

	exerciseId, err := strconv.Atoi(exerciseIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "exercise_id", err)
		return err
	}

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "page", err)
		return err
	}

	// user verification
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// course verification
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// exercise verification
	if errType, err := util.ExerciseVerification(ic.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// user-course verification
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// course-exercise verification
	if errType, err := util.CourseExerciseVerification(ic.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// verify page number
	if page < 1 {
		util.BadRequestErrorHandling(c, fmt.Errorf("invalid page number: %d", page))
		return err
	}

	instructorIssueListResponse, err := ic.processGetInstructorIssueListRequest(userId, courseId, exerciseId, semester, page)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, instructorIssueListResponse)
	return nil

}

func (ic *InstructorExerciseController) HandleGetInstructorExerciseDetailRequest(c echo.Context) error {
	//get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	semesterQuery := c.QueryParam("semester")

	//input conversion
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
	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//user verification
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	//course verification
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	//exercise verification
	if errType, err := util.ExerciseVerification(ic.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	//user-course verification
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	//course-exercise verification
	if errType, err := util.CourseExerciseVerification(ic.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	//get exercise detail
	instructorExerciseDetail, err := ic.ProcessGetInstructorExerciseDetailRequest(userId, courseId, exerciseId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, instructorExerciseDetail)
	return nil
}

// TASK-127
func (ic *InstructorExerciseController) HandleGetInstructorExerciseListRequest(c echo.Context) error {
	// validation //
	courseIdStr := c.Param("course_id")
	pageStr := c.QueryParam("page")
	stage := c.QueryParam("stage")
	userIDCookie, err := c.Cookie("user_id")

	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	userId, err := strconv.Atoi(userIDCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	courseId, err := strconv.Atoi(courseIdStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "course id", err)
		return err
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "page", err)
		return err
	}

	// verify instructor verification
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// verify course identity
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// verify user-course relation
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// verify page number
	if page < 1 {
		util.BadRequestErrorHandling(c, fmt.Errorf("invalid page number: %d", page))
		return err
	}

	// verify stage
	validStage := false
	for _, i := range []string{"all", "draft_round1", "draft_round2", "unpublished", "published"} {
		if stage == i {
			validStage = true
			break
		}
	}

	if !validStage {
		util.BadRequestErrorHandling(c, fmt.Errorf("invalid stage: %s", stage))
		return err
	}

	// handle request //
	// use SSE
	c.Response().Header().Set(echo.HeaderContentType, "text/event-stream")
	c.Response().Header().Set(echo.HeaderCacheControl, "no-cache")
	c.Response().Header().Set(echo.HeaderConnection, "keep-alive")

	// provide initial response
	exerciseList, err := ic.processGetInstructorExerciseListRequest(courseId, page, stage)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	if err := ic.sendInstructorExerciseList(c, exerciseList); err != nil {
		return err
	}

	// listen for message signal
	for {
		select {
		case <-ic.ai.ExerciseListUpdateChan: // send message
			exerciseList, err := ic.processGetInstructorExerciseListRequest(courseId, page, stage)
			if err != nil {
				util.InternalServerErrorHandling(c, err)
				return err
			}

			if err := ic.sendInstructorExerciseList(c, exerciseList); err != nil {
				return err
			}

		case <-c.Request().Context().Done(): // client disconnect
			return nil
		}
	}
}

func (ic *InstructorExerciseController) HandlePostInstructorUpdateExerciseRequest(c echo.Context) error {
	// can update name, difficulty, status, description, test case, solution
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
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
	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//user verification
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	//course verification
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	//exercise verification
	if errType, err := util.ExerciseVerification(ic.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	//user-course verification
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	//course-exercise verification
	if errType, err := util.CourseExerciseVerification(ic.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// get request body
	var updateExerciseData InstructorExerciseUpdateFormat
	if err := c.Bind(&updateExerciseData); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	// handle request
	err = ic.processPostInstructorUpdateExerciseRequest(courseId, semester, exerciseId, updateExerciseData.Exercise)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

func (ic *InstructorExerciseController) HandleDeleteInstructorExerciseRequest(c echo.Context) error {
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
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
	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//user verification
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	//course verification
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	//exercise verification
	if errType, err := util.ExerciseVerification(ic.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	//user-course verification
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	//course-exercise verification
	if errType, err := util.CourseExerciseVerification(ic.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	// handle request
	err = ic.processDeleteInstructorExerciseRequest(courseId, semester, exerciseId)
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

func (ic *InstructorExerciseController) HandleDeleteInstructorIssueRequest(c echo.Context) error {
	//get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	issueIdParam := c.Param("issue_id")
	semesterQuery := c.QueryParam("semester")

	//input conversion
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
	issueId, err := strconv.Atoi(issueIdParam)
	if err != nil {
		util.InputConversionErrorHandling(c, "issue id", err)
		return err
	}
	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//user verification
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	//course verification
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	//exercise verification
	if errType, err := util.ExerciseVerification(ic.hasura, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	//issue verification
	if errType, err := util.IssueVerification(ic.hasura, issueId); err != nil {
		errType(c, err)
		return err
	}

	//user-course verification
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	//course-exercise verification
	if errType, err := util.CourseExerciseVerification(ic.hasura, courseId, exerciseId); err != nil {
		errType(c, err)
		return err
	}

	//exercise-issue verification
	if errType, err := util.ExerciseIssueVerification(ic.hasura, exerciseId, issueId); err != nil {
		errType(c, err)
		return err
	}

	//delete issue
	if err := ic.processDeleteInstructorIssueRequest(userId, courseId, exerciseId, issueId, semester); err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.NoContent(http.StatusNoContent)
	return nil
}
