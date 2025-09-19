package course

type StudentInfo struct {
	Id    int      `json:"id"`
	Email string   `json:"email"`
	Name  string   `json:"name"`
	Major []string `json:"major"`
}

type Topic struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type WeeklySchedule struct {
	Weekno int     `json:"week_no"`
	Topics []Topic `json:"topics"`
}

type WeekTopicSummaryInstructor struct {
	Id                     int      `json:"id"`
	Name                   string   `json:"name"`
	PassRate               *float64 `json:"pass_rate"`
	DraftExerciseCount     int      `json:"draft_exercise_count"`
	PublishedExerciseCount int      `json:"published_exercise_count"`
}

type WeekScheduleSummaryInstructor struct {
	Weekno int                          `json:"week_no"`
	Topics []WeekTopicSummaryInstructor `json:"topics"`
}

type CourseStatistics struct {
	IssueCount               int `json:"issue_count"`
	ReviewExerciseCount      int `json:"review_exercise_count"`
	UnpublishedExerciseCount int `json:"unpublished_exercise_count"`
}

type InstructorCourseInformation struct {
	Schedules []WeekScheduleSummaryInstructor `json:"schedules"`
	Summary   CourseSummary                   `json:"summary"`
}

type InstructorCourseSummary struct {
	CourseCode string           `json:"course_code"`
	Id         int              `json:"id"`
	Name       string           `json:"name"`
	Statistics CourseStatistics `json:"statistics"`
}

type CourseSummary struct {
	CourseCode string `json:"course_code"`
	Id         int    `json:"id"`
	Name       string `json:"name"`
}

type StudentInfoSummary struct {
	Id    int      `json:"id"`
	Email string   `json:"email"`
	Major []string `json:"major"`
	Name  string   `json:"name"`
}

type StudentList struct {
	Students []StudentInfoSummary `json:"students"`
	NumPages int                  `json:"num_pages"`
}

type InstructorCourseList struct {
	Courses []InstructorCourseSummary `json:"courses"`
}

type ModifyWeeklyScheduleData struct {
	NewWeeklySchedule []WeeklySchedule `json:"new"`
	DeleteTopics      []Topic          `json:"delete"`
}

type ExerciseGenerationRound1RequestTask struct {
	Amount     int    `json:"amount"`
	Difficulty string `json:"difficulty"`
	TopicId    int    `json:"topic_id"`
}

type ExerciseGenerationRound2RequestData struct {
	ExerciseId int `json:"id"`
}

type ExerciseGenerationRound1RequestData struct {
	Requests []ExerciseGenerationRound1RequestTask `json:"requests"`
}
