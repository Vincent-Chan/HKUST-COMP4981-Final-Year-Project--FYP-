package exercise

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
)

// type StudentExerciseSubmissionResultByTestCase struct {
// 	TestCase     StudentExerciseTestCase `json:"test_case"`
// 	ActualOutput string                  `json:"actual_output"`
// 	ErrorMessage string                  `json:"error_message"`
// 	Correctness  string                  `json:"correctness"`
// }

// type alias
type StudentExerciseSubmission = *genqlient.GetStudentExerciseDetailUserUser_course_relationsUser_course_relationCourseWeeksWeekTopicsTopicExercise_topic_relationsExercise_topic_relationExerciseUser_submissionsSubmission

// type StudentExerciseSubmission struct {
// 	Id             int    `json:"id"`
// 	SubmissionTime string `json:"submission_time"`
// 	// SubmissionStatus string `json:"submission_status"`
// }

type UserExerciseInfo struct {
	UserId     int
	CourseId   int
	ExerciseId int
	Semester   int
}

type StudentExerciseTestCase = util.TestCase

type InstructorExerciseTestCase = StudentExerciseTestCase

type StudentExerciseDetail struct {
	ExerciseId          int                       `json:"id"`
	ExerciseName        string                    `json:"title"`
	ExerciseNum         int                       `json:"exercise_no"`
	ExerciseTopic       string                    `json:"topic"`
	ExerciseDifficulty  string                    `json:"difficulty"`
	ExerciseDescription string                    `json:"description"`
	ExerciseUpdatedAt   string                    `json:"last_update"`
	ExerciseSolution    string                    `json:"solution"`
	ExerciseSolveStatus string                    `json:"solve_status"`
	Language            string                    `json:"language"`
	IssueCount          int                       `json:"issue_count"`
	IssueReportedByUser bool                      `json:"issue_reported_by_user"`
	TestCases           []StudentExerciseTestCase `json:"test_cases"`
	Submissions         []*SubmissionSummary      `json:"submissions"`
}

type IssueSummary struct {
	Id          int    `json:"id"`
	Description string `json:"description"`
	Reporter    string `json:"reporter"`
	IssueType   string `json:"issue_type"`
	ReportTime  string `json:"report_time"`
}

type IssueListReturnValue struct {
	Issues   []IssueSummary `json:"issues"` // list of issues
	NumPages int            `json:"num_pages"`
}

type IssueDetail struct {
	Description string `json:"description"`
	ReporterId  int    `json:"reporter_id"`
	IssueType   string `json:"issue_type"`
}

type IssueEntry struct {
	Description string `json:"description"`
	IssueTypeId int    `json:"issue_type_id"`
}

type InstructorExerciseDetail struct {
	ExerciseId          int                          `json:"id"`
	ExerciseName        string                       `json:"title"`
	ExerciseNum         int                          `json:"exercise_no"`
	ExerciseTopic       string                       `json:"topic"`
	ExerciseDifficulty  *string                      `json:"difficulty"`
	ExerciseDescription string                       `json:"description"`
	ExerciseUpdatedAt   string                       `json:"last_update"`
	ExerciseSolution    *string                      `json:"solution"`
	ExerciseStage       string                       `json:"stage"`
	Language            string                       `json:"language"`
	IssueCount          int                          `json:"issue_count"`
	TestCases           []InstructorExerciseTestCase `json:"test_cases"`
	PassRate            *float64                     `json:"pass_rate"`
}

type StudentExerciseSummary struct {
	Id          int    `json:"id"`
	Difficulty  string `json:"difficulty"`
	QuestionNo  int    `json:"question_no"`
	Title       string `json:"title"`
	Topic       string `json:"topic"`
	SolveStatus string `json:"solve_status"`
	IsReported  bool   `json:"is_reported"`
}

type StudentExerciseList struct {
	Exercises []StudentExerciseSummary `json:"exercises"`
	NumPages  int                      `json:"num_pages"`
}

type InstructorExerciseSummary struct {
	Id            int      `json:"id"`
	Difficulty    string   `json:"difficulty"`
	QuestionNo    int      `json:"question_no"`
	Title         string   `json:"title"`
	Topic         string   `json:"topic"`
	ReleaseStatus string   `json:"release_status"`
	ReportCount   int      `json:"report_count"`
	PassRate      *float64 `json:"pass_rate"`
}

type InstructorExerciseList struct {
	Exercises []InstructorExerciseSummary `json:"exercises"`
	NumPages  int                         `json:"num_pages"`
}

type InstructorExerciseUpdateData struct {
	Name        string                       `json:"title"`
	Difficulty  string                       `json:"difficulty"`
	Status      string                       `json:"status"`
	Description string                       `json:"description"`
	TestCases   []InstructorExerciseTestCase `json:"test_cases"`
	Solution    string                       `json:"solution"`
}

type TestCaseResult struct {
	IsCorrect    bool   `json:"is_correct"`
	ErrorMessage string `json:"error_message"`
	Output       string `json:"output"`
}

type ExecutionResult struct {
	Results []TestCaseResult `json:"results"`
}

type InstructorExerciseUpdateFormat struct {
	Exercise InstructorExerciseUpdateData `json:"exercise"`
}

type SubmissionSummary struct {
	Id     int    `json:"submission_id"`
	Status string `json:"submission_status"`
	Time   string `json:"submission_time"`
}
