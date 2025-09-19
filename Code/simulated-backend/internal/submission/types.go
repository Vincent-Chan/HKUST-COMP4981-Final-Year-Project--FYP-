package submission

import (
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/exercise"
)

type StudentExerciseSubmissionResultByTestCase struct {
	TestCase     exercise.StudentExerciseTestCase `json:"test_case"`
	ActualOutput string                           `json:"actual_output"`
	ErrorMessage string                           `json:"error_message"`
	Verdict      string                           `json:"verdict"`
}

type StudentSubmissionDetail struct {
	SolveStatus string        `json:"solve_status"`
	SubmitTime  string        `json:"submit_time"`
	Code        string        `json:"code"`
	Results     []interface{} `json:"results"`
}
