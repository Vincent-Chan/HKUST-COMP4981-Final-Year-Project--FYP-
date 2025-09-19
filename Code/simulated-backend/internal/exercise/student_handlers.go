package exercise

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (sc *StudentExerciseController) HandleGetStudentExerciseDetailRequest(c echo.Context) error {
	// TODO: TASK-125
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

	// published exercise verification
	if errType, err := util.PublishedExerciseVerification(sc.hasura, exerciseId); err != nil {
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

	studentExerciseDetail, err := sc.processGetStudentExerciseDetailRequest(userId, courseId, exerciseId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, studentExerciseDetail)
	return nil
}

func (sc *StudentExerciseController) HandlePostStudentReportExerciseIssueRequest(c echo.Context) error {
	// TASK-120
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

	// published exercise verification
	if errType, err := util.PublishedExerciseVerification(sc.hasura, exerciseId); err != nil {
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

	// handle post request
	if c.Request().Method != http.MethodPost {
		err := fmt.Errorf("incorrect request type")
		util.BadRequestErrorHandling(c, err)
		return err
	}

	// get post data body
	var issue struct {
		Issue IssueEntry `json:"issue"`
	}
	if err := c.Bind(&issue); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	// store into db
	if err := sc.processPostStudentExerciseIssueRequest(userId, courseId, exerciseId, semester, issue.Issue); err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.NoContent(http.StatusOK)
	return nil
}

// TASK-109
func (sc *StudentExerciseController) HandleGetStudentExerciseListRequest(c echo.Context) error {
	// validation //
	courseIdStr := c.Param("course_id")
	pageStr := c.QueryParam("page")
	topicsStr := c.QueryParam("topics")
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

	topicsStrArr := strings.Split(topicsStr, ",")
	var topicsIdxArr []int
	for _, topicStr := range topicsStrArr {
		// empty topic id => invalid
		if topicStr == "-1" {
			continue
		}

		if topicStr == "" {
			util.InputConversionErrorHandling(c, "topic id", fmt.Errorf("empty topic id"))
			return err
		}

		topicId, err := strconv.Atoi(topicStr)
		if err != nil {
			util.InputConversionErrorHandling(c, "topic id", err)
			return err
		}

		topicsIdxArr = append(topicsIdxArr, topicId)
	}

	// verify student verification
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// verify course identity
	if errType, err := util.CourseVerification(sc.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// verify user-course relation
	if errType, err := util.UserAuthentication(sc.hasura, userId, courseId, "student"); err != nil {
		errType(c, err)
		return err
	}

	// verify topic identities
	if errType, err := util.TopicAuthentication(sc.hasura, courseId, topicsIdxArr); err != nil {
		errType(c, err)
		return err
	}

	// verify page number
	if page < 1 {
		util.BadRequestErrorHandling(c, fmt.Errorf("invalid page number: %d", page))
		return err
	}

	// handle request //
	exerciseList, err := sc.processGetStudentExerciseListRequest(userId, topicsIdxArr, page)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	data := util.Payload{
		Data: exerciseList,
	}

	c.JSON(http.StatusOK, data)
	return nil
}

func (sc *StudentExerciseController) HandleGetStudentGradingResultRequest(c echo.Context) error {
	// TASK-117
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	// get task_id
	taskId := c.QueryParam("task_id")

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
	taskIdUUID, err := uuid.Parse(taskId)
	if err != nil {
		util.InputConversionErrorHandling(c, "task_id", err)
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

	// published exercise verification
	if errType, err := util.PublishedExerciseVerification(sc.hasura, exerciseId); err != nil {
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

	// check if sc.grader.ResultChanList[taskIdUUID] exists
	sc.grader.ResultChanMutex.RLock()
	taskChan, ok := sc.grader.ResultChanList[taskIdUUID]
	sc.grader.ResultChanMutex.RUnlock()
	if !ok {
		err := fmt.Errorf("Cannot find task. The grading task is either failed or expired.")
		util.InternalServerErrorHandling(c, err)
		return err
	}
	// check and retrieve the result from the channel
	var result util.Payload
	select {
	case result, ok = <-taskChan:
		if !ok {
			// channel already closed, not expected
			sc.grader.ResultChanMutex.Lock()
			delete(sc.grader.ResultChanList, taskIdUUID)
			sc.grader.ResultChanMutex.Unlock()
			err := fmt.Errorf("Channel closed unexpectedly")
			util.InternalServerErrorHandling(c, err)
			return err
		}
	default:
		// channel is empty, result is not ready
		c.NoContent(http.StatusNoContent)
		return nil
	}

	// close channel
	sc.grader.ResultChanMutex.Lock()
	close(taskChan)
	delete(sc.grader.ResultChanList, taskIdUUID)
	sc.grader.ResultChanMutex.Unlock()

	// // return as json type
	// var jsonResult interface{}
	// if err := json.Unmarshal([]byte(result), &jsonResult); err != nil {
	// 	util.InternalServerErrorHandling(c, err)
	// 	return err
	// }
	c.JSON(http.StatusOK, result)
	return nil
}

func (sc *StudentExerciseController) HandlePostStudentExerciseTestRequest(c echo.Context) error {
	// TASK-117
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	semesterQuery := c.QueryParam("semester")

	var requestBody struct {
		Code string `json:"code"`
	}
	// retrieve POST request body
	if err := c.Bind(&requestBody); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	// // url decode + base64 decode
	// urlDecodedCode, err := url.QueryUnescape(requestBody.Code)
	// if err != nil {
	// 	util.InternalServerErrorHandling(c, err)
	// 	return err
	// }
	// base64DecodedBytes, err := base64.StdEncoding.DecodeString(urlDecodedCode)
	// if err != nil {
	// 	util.InternalServerErrorHandling(c, err)
	// 	return err
	// }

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

	// published exercise verification
	if errType, err := util.PublishedExerciseVerification(sc.hasura, exerciseId); err != nil {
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

	taskId, err := sc.processPostStudentExerciseTestRequest(UserExerciseInfo{
		UserId:     userId,
		CourseId:   courseId,
		ExerciseId: exerciseId,
		Semester:   semester,
	}, requestBody.Code, false)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	// return taskId
	response := struct {
		TaskId uuid.UUID `json:"task_id"`
	}{
		TaskId: taskId,
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func (sc *StudentExerciseController) HandlePostStudentExerciseSubmitRequest(c echo.Context) error {
	// TASK-117
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	exerciseIdParam := c.Param("exercise_id")
	semesterQuery := c.QueryParam("semester")

	var requestBody struct {
		Code string `json:"code"`
	}
	// retrieve POST request body
	if err := c.Bind(&requestBody); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	// // url decode + base64 decode
	// urlDecodedCode, err := url.QueryUnescape(requestBody.Code)
	// if err != nil {
	// 	util.InternalServerErrorHandling(c, err)
	// 	return err
	// }
	// base64DecodedBytes, err := base64.StdEncoding.DecodeString(urlDecodedCode)
	// if err != nil {
	// 	util.InternalServerErrorHandling(c, err)
	// 	return err
	// }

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

	// published exercise verification
	if errType, err := util.PublishedExerciseVerification(sc.hasura, exerciseId); err != nil {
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

	taskId, err := sc.processPostStudentExerciseTestRequest(UserExerciseInfo{
		UserId:     userId,
		CourseId:   courseId,
		ExerciseId: exerciseId,
		Semester:   semester,
	}, requestBody.Code, true)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	// return taskId
	response := struct {
		TaskId uuid.UUID `json:"task_id"`
	}{
		TaskId: taskId,
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func (sc *StudentExerciseController) HandleGetStudentLastSubmissionRequest(c echo.Context) error {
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

	// published exercise verification
	if errType, err := util.PublishedExerciseVerification(sc.hasura, exerciseId); err != nil {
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

	// get last submission
	lastSubmission, err := sc.processGetStudentLastSubmissionRequest(userId, courseId, exerciseId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusOK, lastSubmission)
	return nil
}
