package student

type (
	StudentStatisticsResponse struct { //TASK-122
		TotalSolveCount int `json:"total_solve_count"`
		TodaySolveCount int `json:"today_solve_count"`
	}

	// TASK-114
	StudentRecommendedTopicListResponse struct {
		Topics []StudentRecommendedTopic `json:"topics"`
	}

	// TASK-114
	StudentRecommendedTopic struct {
		Id         int    `json:"id"`
		Name       string `json:"name"`
		CourseCode string `json:"course_code"`
	}

	StudentRecommendExerciseSummary struct {
		ExerciseId        int    `json:"exercise_id"`
		CourseId          int    `json:"course_id"`
		Difficulty        string `json:"difficulty"`
		Title             string `json:"title"`
		Topic             string `json:"topic"`
		CourseCode        string `json:"course_code"`
		LastAttemptedTime string `json:"last_attempted_time"`
	}

	StudentRecommendExerciseList struct {
		Exercises []StudentRecommendExerciseSummary `json:"exercises"`
	}
)
