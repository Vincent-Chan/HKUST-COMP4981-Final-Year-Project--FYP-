package course

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

func (ic *InstructorCourseController) HandleGetInstructorCourseInformationRequest(c echo.Context) error {
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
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

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//validation
	//user
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}
	//course
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}
	//user-course
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// handle request
	instructorCourseInformation, err := ic.processGetInstructorCourseInformationRequest(userId, courseId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusOK, instructorCourseInformation)
	return nil
}

func (ic *InstructorCourseController) HandleGetInstructorCourseListRequest(c echo.Context) error {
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

	// verify instructor identity
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// handle request //
	// get course list
	courseList, err := ic.processGetInstructorCourseListRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	// get review exercise count
	coursesReviewExerciseCount, err := ic.processGetCoursesReviewExerciseCountRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	// get unpublished exercise count
	coursesUnpublishedExerciseCount, err := ic.processGetCoursesUnpublishedExerciseCountRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	// get issue count
	coursesIssueCount, err := ic.processGetCourseIssueCount(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	// pack the values into the required format
	var instructorCourseListResponse = make([]InstructorCourseSummary, 0)

	for i := range courseList.Course {
		instructorCourseListResponse = append(instructorCourseListResponse, InstructorCourseSummary{
			CourseCode: courseList.Course[i].Course_code,
			Id:         courseList.Course[i].Id,
			Name:       courseList.Course[i].Name,
			Statistics: CourseStatistics{
				IssueCount:               coursesIssueCount[i],
				ReviewExerciseCount:      coursesReviewExerciseCount[i],
				UnpublishedExerciseCount: coursesUnpublishedExerciseCount[i],
			},
		})
	}

	data := util.Payload{
		Data: InstructorCourseList{
			Courses: instructorCourseListResponse,
		},
	}
	c.JSON(http.StatusOK, data)
	return nil
}

func (ic *InstructorCourseController) HandleExerciseGenerateRound1Request(c echo.Context) error {
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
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

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//validation
	//user
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}
	//course
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}
	//user-course
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// get request body
	var generateRound1RequestData ExerciseGenerationRound1RequestData
	if err := c.Bind(&generateRound1RequestData); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	// generate round 1 exercise content
	if err := ic.processExerciseGenerateRound1Request(generateRound1RequestData.Requests, courseId, semester); err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	// provide immediate response to the POST request
	c.JSON(http.StatusNoContent, nil)
	return nil
}

func (ic *InstructorCourseController) HandleExerciseGenerateRound2Request(c echo.Context) error {
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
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

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	//validation
	//user
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}
	//course
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}
	//user-course
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// get request body
	var generateRound2RequestData ExerciseGenerationRound2RequestData
	if err := c.Bind(&generateRound2RequestData); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	// generate round 2 exercise content
	if err := ic.processExerciseGenerateRound2Request(generateRound2RequestData, courseId, semester, userId); err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

func (ic *InstructorCourseController) HandleGetInstructorCourseStudentListRequest(c echo.Context) error {
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
	pageStr := c.QueryParam("page")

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

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "page", err)
		return err
	}

	//validation
	//user
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}
	//course
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}
	//user-course
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// verify page number
	if page < 1 {
		util.BadRequestErrorHandling(c, fmt.Errorf("invalid page number: %d", page))
		return err
	}

	// handle request
	instructorCourseStudentList, err := ic.processGetInstructorCourseStudentListRequest(courseId, page)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	data := util.Payload{
		Data: instructorCourseStudentList,
	}

	c.JSON(http.StatusOK, data)
	return nil
}

func (ic *InstructorCourseController) HandlePostInstructorModifyWeeklyScheduleRequest(c echo.Context) error {
	// get params
	userIdCookie, err := c.Cookie("user_id")
	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}
	courseIdParam := c.Param("course_id")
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

	semester, err := strconv.Atoi(semesterQuery)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// validation
	// user
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// course
	if errType, err := util.CourseVerification(ic.hasura, courseId); err != nil {
		errType(c, err)
		return err
	}

	// user-course
	if errType, err := util.UserAuthentication(ic.hasura, userId, courseId, "instructor"); err != nil {
		errType(c, err)
		return err
	}

	// get request body
	var ModifyWeeklySchedule ModifyWeeklyScheduleData
	if err := c.Bind(&ModifyWeeklySchedule); err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	// handle request
	err = ic.processPostInstructorModifyWeeklyScheduleRequest(courseId, semester, ModifyWeeklySchedule)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}
