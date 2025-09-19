package exercise

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

func (sc *StudentExerciseController) RegisterRoutes(group util.Group) {
	groupWithoutId := group.Group("/exercises")
	sc.Group = groupWithoutId.Group("/:exercise_id")

	groupWithoutId.GET("", sc.HandleGetStudentExerciseListRequest)             // TASK-109
	sc.Group.GET("", sc.HandleGetStudentExerciseDetailRequest)                 // TASK-125
	sc.Group.POST("/issue", sc.HandlePostStudentReportExerciseIssueRequest)    // TASK-120
	sc.Group.POST("/test", sc.HandlePostStudentExerciseTestRequest)            // TASK-117
	sc.Group.POST("/submit", sc.HandlePostStudentExerciseSubmitRequest)        // TASK-118
	sc.Group.GET("/grade_result", sc.HandleGetStudentGradingResultRequest)     // TASK-117+118
	sc.Group.GET("/last_submission", sc.HandleGetStudentLastSubmissionRequest) // TASK-173
}

func (ic *InstructorExerciseController) RegisterRoutes(group util.Group) {
	groupWithoutId := group.Group("/exercises")
	ic.Group = groupWithoutId.Group("/:exercise_id")

	groupWithoutId.GET("", ic.HandleGetInstructorExerciseListRequest) // TASK-127

	ic.Group.GET("", ic.HandleGetInstructorExerciseDetailRequest)   // TASK-126
	ic.Group.DELETE("", ic.HandleDeleteInstructorExerciseRequest)   // TASK-130
	ic.Group.POST("", ic.HandlePostInstructorUpdateExerciseRequest) // TASK-131

	ic.Group.GET("/issues", ic.HandleGetInstructorIssueListRequest)             // TASK-129
	ic.Group.DELETE("/issues/:issue_id", ic.HandleDeleteInstructorIssueRequest) // TASK-171
}
