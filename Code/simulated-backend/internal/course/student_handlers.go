package course

import (
	"net/http"
	"strconv"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

func (sc *StudentCourseController) HandleGetStudentCourseListRequest(c echo.Context) error {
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
	courseList, err := sc.processGetStudentCourseListRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusOK, courseList)
	return nil
}

// TASK-106
func (sc *StudentCourseController) HandleGetStudentCourseWeeklyScheduleRequest(c echo.Context) error {
	// validation //
	courseIdStr := c.Param("course_id")
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		return err
	}

	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	courseId, err := strconv.Atoi(courseIdStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "course id", err)
		return err
	}

	// verify student identity
	if errType, err := util.UserVerification(sc.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// verify course identity
	if errType, err := util.CourseVerification(sc.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// verify student-course relation
	if errType, err := util.UserAuthentication(sc.hasura, userId, courseId, "student"); err != nil {
		errType(c, err)
		return err
	}

	// handle request //
	weeklySchedule, err := sc.processGetStudentCourseWeeklyScheduleRequest(courseId)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusOK, weeklySchedule)
	return nil
}

// func (sc *StudentCourseController) HandleGetStudentExerciseList(c echo.Context) error {
// 	// validation //
// 	courseIdStr := c.Param("courseId")
// 	pageStr := c.QueryParam("page")
// 	topicsStr := c.QueryParam("topics")
// 	userIdCookie, err := c.Cookie("userId")

// 	if err != nil {
// 		return err
// 	}

// 	userId, err := ConvertStr2Int(c, userIdCookie.Value, "userId")
// 	if err != nil {
// 		return err
// 	}

// 	courseId, courseIdErr := ConvertStr2Int(c, courseIdStr, "courseId")
// 	if courseIdErr != nil {
// 		return courseIdErr
// 	}

// 	page, pageErr := ConvertStr2Int(c, pageStr, "page")
// 	if pageErr != nil {
// 		return pageErr
// 	}

// 	topicsStrArr := strings.Split(topicsStr, ",")
// 	var topicsIdxArr []int
// 	for _, topicStr := range topicsStrArr {
// 		// empty topic id => invalid
// 		if topicStr == "" {
// 			c.JSON(http.StatusBadRequest, struct {
// 				Status  string `json:"status"`
// 				Message string `json:"message"`
// 			}{
// 				Status:  "error",
// 				Message: "Invalid topicId: Empty topicId",
// 			})
// 			return err
// 		}

// 		topicId, err := strconv.Atoi(topicStr)
// 		if err != nil {
// 			c.JSON(http.StatusBadRequest, struct {
// 				Status  string `json:"status"`
// 				Message string `json:"message"`
// 			}{
// 				Status:  "error",
// 				Message: "Invalid topicId: " + topicStr,
// 			})
// 			return err
// 		}

// 		topicsIdxArr = append(topicsIdxArr, topicId)
// 	}

// 	// verify student identity
// 	if isValidated, err := sc.processUserVerificationRequest(c, userId); err != nil || !isValidated {
// 		return err
// 	}

// 	// verify course identity
// 	if isValidated, err := sc.processCourseVerificationRequest(c, courseId); err != nil || !isValidated {
// 		return err
// 	}

// 	// verify student-course relation
// 	if isValidated, err := sc.processUserAuthenticationRequest(c, userId, courseId, "student"); err != nil || !isValidated {
// 		return err
// 	}

// 	// verify topic identities
// 	if isValidated, err := sc.processTopicAuthenticationRequest(c, courseId, topicsIdxArr); err != nil || !isValidated {
// 		return err
// 	}

// 	// handle request //
// 	exerciseList, err := sc.processGetStudentExerciseList(courseId, topicsIdxArr, page)
// }
