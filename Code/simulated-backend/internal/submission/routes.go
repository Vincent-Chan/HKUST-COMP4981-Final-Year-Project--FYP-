package submission

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

func (sc *StudentSubmissionController) RegisterRoutes(group util.Group) {
	sc.Group = group.Group("/submissions/:submission_id")

	sc.Group.GET("", sc.HandleGetStudentSubmissionDetailRequest)         // TASK-116
	sc.Group.GET("/download", sc.HandleDownloadStudentSubmissionRequest) // TASK-119
	sc.Group.GET("/style", sc.HandleGetStudentStyleSuggestionRequest)    // TASK-172
}

func (ic *InstructorSubmissionController) RegisterRoutes(group util.Group) {
	ic.Group = group.Group("/submissions/:submission_id")
}
