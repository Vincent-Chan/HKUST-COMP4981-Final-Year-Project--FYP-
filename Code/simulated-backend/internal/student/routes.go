package student

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

func (sc *StudentController) RegisterRoutes(group util.Group) {
	sc.Group = group.Group("/student")

	sc.Group.GET("", sc.HandleGetStudentBasicInfoRequest)                                     // TASK-107
	sc.Group.GET("/stat", sc.HandleGetStudentStatisticsRequest)                               // TASK-122
	sc.Group.GET("/recommended_exercises", sc.HandleGetStudentRecommendedExerciseListRequest) // TASK-123
}
