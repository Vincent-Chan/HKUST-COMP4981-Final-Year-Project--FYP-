package course

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

func (sc *StudentCourseController) RegisterRoutes(group util.Group) {
	groupWithoutId := group.Group("/courses")
	sc.Group = groupWithoutId.Group("/:course_id")

	groupWithoutId.GET("", sc.HandleGetStudentCourseListRequest)     // TASK-104
	sc.Group.GET("", sc.HandleGetStudentCourseWeeklyScheduleRequest) // TASK-106
}

func (ic *InstructorCourseController) RegisterRoutes(group util.Group) {
	groupWithoutId := group.Group("/courses")
	ic.Group = groupWithoutId.Group("/:course_id")

	groupWithoutId.GET("", ic.HandleGetInstructorCourseListRequest) // TASK-105

	ic.Group.GET("", ic.HandleGetInstructorCourseInformationRequest)      // TASK-135
	ic.Group.POST("", ic.HandlePostInstructorModifyWeeklyScheduleRequest) // TASK-115

	ic.Group.GET("/student", ic.HandleGetInstructorCourseStudentListRequest) // TASK-156

	ic.Group.POST("/generate/round1", ic.HandleExerciseGenerateRound1Request) // TASK-133
	ic.Group.POST("/generate/round2", ic.HandleExerciseGenerateRound2Request) // TASK-134
}
