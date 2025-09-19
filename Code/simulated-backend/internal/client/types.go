package client

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

type GeneratedTestCase struct {
	Input      string `json:"input"`
	Output     string `json:"output"`
	Visibility string `json:"visibility"`
}

type ExerciseDescription struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	InputFormat  string `json:"input_format"`
	OutputFormat string `json:"output_format"`
}

type QuestionDesignPromptVariables struct {
	Difficulty    string
	TargetTopic   string
	AllowedTopics string
}

type FirstRoundGenerationTask struct {
	Difficulty    string
	TargetTopic   string
	AllowedTopics string
	CourseId      int
	TopicId       int
	Semester      int
}

type SecondRoundGenerationTask struct {
	UserId        int
	CourseId      int
	ExerciseId    int
	Semester      int
	TargetTopic   string
	AllowedTopics string
}

type SolutionGenerationSystemPromptVariables struct {
	Description   string
	TestCases     []util.TestCase
	TargetTopic   string
	AllowedTopics string
}

type StyleGenerationTask struct {
	UserId       int
	CourseId     int
	ExerciseId   int
	Semester     int
	SubmissionId int
	Code         string
}
