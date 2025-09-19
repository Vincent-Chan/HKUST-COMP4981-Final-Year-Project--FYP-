package student

import (
	"net/http"
	"strconv"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

// TASK-114
func (sc *StudentController) HandleGetStudentRecommendedTopicListRequest(c echo.Context) error {
	// validation //
	semesterStr := c.QueryParam("semester")
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	weekNoCookie, err := c.Cookie("week_no")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	semester, err := strconv.Atoi(semesterStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	weekNo, err := strconv.Atoi(weekNoCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "week id", err)
		return err
	}

	// verify student identity
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// handle request //
	recommendedTopicList, err := sc.processGetStudentRecommendedTopicListRequest(userId, semester, weekNo)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, recommendedTopicList)
	return nil

}

// TASK-107
func (sc *StudentController) HandleGetStudentBasicInfoRequest(c echo.Context) error {
	// validation //
	semesterStr := c.QueryParam("semester")
	userIdCookie, err := c.Cookie("user_id")

	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	semester, err := strconv.Atoi(semesterStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// verify student identity
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// handle request //
	basicInfo, err := sc.processGetStudentBasicInfoRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, basicInfo)
	return nil
}

func (sc *StudentController) HandleGetStudentStatisticsRequest(c echo.Context) error {
	semesterStr := c.QueryParam("semester")
	userIdCookie, err := c.Cookie("user_id")
	// validate cookie
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	userId, err := strconv.Atoi(userIdCookie.Value)
	// cookie input conversion error handling
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	semester, err := strconv.Atoi(semesterStr)
	// semester input conversion error handling
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// user verification
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// process request
	statistics, err := sc.processGetStudentStatisticsRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, statistics)
	return nil

}

// TASK-123
func (sc *StudentController) HandleGetStudentRecommendedExerciseListRequest(c echo.Context) error {
	// validation //
	semesterStr := c.QueryParam("semester")
	userIdCookie, err := c.Cookie("user_id")
	// validate cookie
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	userId, err := strconv.Atoi(userIdCookie.Value)
	// cookie input conversion error handling
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	semester, err := strconv.Atoi(semesterStr)
	// semester input conversion error handling
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// user verification
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// process request
	recommendExerciseList, err := sc.processGetStudentRecommendedExerciseListRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	data := util.Payload{
		Data: recommendExerciseList,
	}

	c.JSON(http.StatusOK, data)
	return nil
}
