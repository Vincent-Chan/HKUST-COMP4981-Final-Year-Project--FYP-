package client

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/cohesion-org/deepseek-go"
	"github.com/google/uuid"
	"github.com/minio/minio-go"
)

//go:embed template/config.properties
var configProperties string

type AiClient struct {
	Client                     *deepseek.Client
	hasura                     graphql.Client
	minio                      *minio.Client
	grader                     *GraderExecClient
	ExerciseListUpdateChan     chan struct{}
	FirstRoundGenerationQueue  chan FirstRoundGenerationTask
	SecondRoundGenerationQueue chan SecondRoundGenerationTask
	StyleSuggestionQueue       chan StyleGenerationTask
	databaseMu                 sync.Mutex
	logger                     *slog.Logger
}

func initAIClient(aiConfig config.AIConfig, hasura graphql.Client, minio *minio.Client, grader *GraderExecClient, logger *slog.Logger) *AiClient {
	client := &AiClient{
		Client:                     deepseek.NewClient(aiConfig.APIKey), //, aiConfig.BaseURL),
		hasura:                     hasura,
		minio:                      minio,
		grader:                     grader,
		ExerciseListUpdateChan:     make(chan struct{}, 100),
		FirstRoundGenerationQueue:  make(chan FirstRoundGenerationTask, 100),
		SecondRoundGenerationQueue: make(chan SecondRoundGenerationTask, 100),
		StyleSuggestionQueue:       make(chan StyleGenerationTask, 100),
		logger:                     logger,
	}
	return client
}

func (ai *AiClient) FirstRoundGenerationEnqueue(task FirstRoundGenerationTask) {
	ai.FirstRoundGenerationQueue <- task
}

func (ai *AiClient) SecondRoundGenerationEnqueue(task SecondRoundGenerationTask) {
	ai.SecondRoundGenerationQueue <- task
}

func (ai *AiClient) StyleSuggestionEnqueue(task StyleGenerationTask) {
	ai.StyleSuggestionQueue <- task
}

func (ai *AiClient) ListenFirstRoundGeneration() {
	for {
		data := <-ai.FirstRoundGenerationQueue
		ai.logger.Info("AI agent: First round generation task received and processing...")
		if err := ai.HandleFirstRoundGeneration(data); err != nil {
			ai.logger.Info("AI agent: Error in first round generation task", slog.String("error", err.Error()))
		}
	}
}

func (ai *AiClient) ListenSecondRoundGeneration() {
	for {
		data := <-ai.SecondRoundGenerationQueue
		ai.logger.Info("AI agent: Second round generation task received and processing...")
		if err := ai.HandleSecondRoundGeneration(data); err != nil {
			ai.logger.Info("AI agent: Error in second round generation task", slog.String("error", err.Error()))
		}
	}
}

func (ai *AiClient) ListenStyleSuggestionGeneration() {
	for {
		data := <-ai.StyleSuggestionQueue
		ai.logger.Info("AI agent: Style suggestion task received and processing...")
		if err := ai.HandleStyleSuggestionGeneration(data); err != nil {
			ai.logger.Info("AI agent: Error in style suggestion generation task", slog.String("error", err.Error()))
		}
	}
}

func (ai *AiClient) HandleFirstRoundGeneration(task FirstRoundGenerationTask) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ai.hasura, &task.CourseId)

	// generate question description
	ai.logger.Info("AI Agent: Generating question description...")
	questionDescriptionJSON, err := ai.QuestionDesignAgent(task.Difficulty, task.TargetTopic, task.AllowedTopics)
	if err != nil {
		return err
	}

	formattedQuestionDescription := fmt.Sprintf("**Description**\n\n%s\n\n**Input Format**\n\n%s\n\n**Output Format**\n\n%s", questionDescriptionJSON.Description, questionDescriptionJSON.InputFormat, questionDescriptionJSON.OutputFormat)
	ai.logger.Info("AI Agent: Question description finish generation.")

	// generate test cases
	ai.logger.Info("AI Agent: Generating test cases...")
	testCasesJSON, err := ai.TestDesignAgent(formattedQuestionDescription)
	if err != nil {
		return err
	}
	ai.logger.Info("AI Agent: Test cases finish generation.")

	// convert generated test case to the struct TestCase
	// temporary set all id to -1
	var testCases []util.TestCase
	for i := range testCasesJSON {
		testCases = append(testCases, util.TestCase{
			Id:         -1,
			Input:      testCasesJSON[i].Input,
			Output:     testCasesJSON[i].Output,
			Visibility: testCasesJSON[i].Visibility,
		})
	}

	ai.databaseMu.Lock()
	// get the question no for this new exercise
	questionNoResponse, err := genqlient.GetCurrentExerciseQueNo(context.Background(), ai.hasura, &task.CourseId)
	if err != nil {
		return err
	}

	curQuestionNo := questionNoResponse.Exercise_aggregate.Aggregate.Max.Question_no
	var questionNo int
	if curQuestionNo == nil {
		questionNo = 1
	} else {
		questionNo = *curQuestionNo + 1
	}

	// store the generated results to hasura
	status := "draft_round1"
	exerciseIdResponse, err := genqlient.InsertExercise(context.Background(), ai.hasura, &questionDescriptionJSON.Title, &status, &questionNo, &task.Difficulty, &task.TopicId)
	if err != nil {
		return err
	}
	exerciseId := exerciseIdResponse.Insert_exercise_one.Id

	for i, testCase := range testCases {
		testCaseInsertResponse, err := genqlient.InsertTestCase(context.Background(), ai.hasura, &exerciseId, &testCase.Visibility)
		if err != nil {
			return err
		}

		// update the test case id
		testCases[i].Id = testCaseInsertResponse.Insert_test_case.Returning[0].Id
	}

	// convert test cases to json string
	testCasesBytes, err := json.Marshal(testCases)
	if err != nil {
		return err
	}

	testCasesStr := string(testCasesBytes)

	// generate new config file
	configFileContent, err := GenerateConfigFile(testCases)
	if err != nil {
		return err
	}

	// store the generated results to minio
	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/description.md", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(formattedQuestionDescription), int64(len(formattedQuestionDescription)), minio.PutObjectOptions{ContentType: "text/plain"})
	if err != nil {
		return err
	}

	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/test_cases.json", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(testCasesStr), int64(len(testCasesStr)), minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		return err
	}

	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/config.yaml", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(configFileContent), int64(len(configFileContent)), minio.PutObjectOptions{ContentType: "application/x-yaml"})
	if err != nil {
		return err
	}

	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/config.properties", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(configProperties), int64(len(configProperties)), minio.PutObjectOptions{ContentType: "application/text"})
	if err != nil {
		return err
	}

	// store a empty solution
	solution := ""
	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/solution.py", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(solution), int64(len(solution)), minio.PutObjectOptions{ContentType: "application/x-python"})
	if err != nil {
		return err
	}

	ai.databaseMu.Unlock()

	// notify the frontend that the exercise list has been updated
	ai.ExerciseListUpdateChan <- struct{}{}

	ai.logger.Info("AI Agent: First round generation task completed", slog.Int("exercise id", exerciseId))
	return nil
}

func (ai *AiClient) MockHandleFirstRoundGeneration(task FirstRoundGenerationTask) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ai.hasura, &task.CourseId)

	// generate question description
	questionDescriptionJSON, err := ExerciseDescription{
		Title:        "Fibbonacci Sequence",
		Description:  "Write a Python program to generate the first `n` terms of the Fibonacci sequence starting from 1. The Fibonacci sequence is defined such that each number is the sum of the two preceding ones, starting with 1 and 1. ",
		InputFormat:  "A single integer `n` (1 ≤ n ≤ 1000) representing the number of terms to generate.",
		OutputFormat: "A list of integers representing the first `n` terms of the Fibonacci sequence.",
	}, nil
	if err != nil {
		return err
	}

	formattedQuestionDescription := fmt.Sprintf("**Description**\n\n%s\n\n**Input Format**\n\n%s\n\n**Output Format**\n\n%s", questionDescriptionJSON.Description, questionDescriptionJSON.InputFormat, questionDescriptionJSON.OutputFormat)

	// generate test cases
	// testCasesJSON, err := ai.TestDesignAgent(formattedQuestionDescription)
	// if err != nil {
	// 	return err
	// }
	testCasesJSON := []GeneratedTestCase{
		{
			Input:      "5",
			Output:     "1 1 2 3 5\nline 2\nline 3",
			Visibility: "visible",
		},
		{
			Input:      "10",
			Output:     "1 1 2 3 5 8 13 21 34 55",
			Visibility: "hidden",
		},
		{
			Input:      "3",
			Output:     "1 1 2",
			Visibility: "visible",
		},
		{
			Input:      "4",
			Output:     "1 1 2 3",
			Visibility: "visible",
		},
		{
			Input:      "10",
			Output:     "1 1 2 3 5 8 13 21 34 55",
			Visibility: "hidden",
		},
	}
	// mock time passed for generation
	time.Sleep(5 * time.Second)

	// convert generated test case to the struct TestCase
	// temporary set all id to -1
	var testCases []util.TestCase
	for i := range testCasesJSON {
		testCases = append(testCases, util.TestCase{
			Id:         -1,
			Input:      testCasesJSON[i].Input,
			Output:     testCasesJSON[i].Output,
			Visibility: testCasesJSON[i].Visibility,
		})
	}

	ai.databaseMu.Lock()
	// get the question no for this new exercise
	questionNoResponse, err := genqlient.GetCurrentExerciseQueNo(context.Background(), ai.hasura, &task.CourseId)
	if err != nil {
		return err
	}

	curQuestionNo := questionNoResponse.Exercise_aggregate.Aggregate.Max.Question_no
	var questionNo int
	if curQuestionNo == nil {
		questionNo = 1
	} else {
		questionNo = *curQuestionNo + 1
	}

	// store the generated results to hasura
	status := "draft_round1"
	exerciseIdResponse, err := genqlient.InsertExercise(context.Background(), ai.hasura, &questionDescriptionJSON.Title, &status, &questionNo, &task.Difficulty, &task.TopicId)
	if err != nil {
		return err
	}
	exerciseId := exerciseIdResponse.Insert_exercise_one.Id

	for i, testCase := range testCases {
		testCaseInsertResponse, err := genqlient.InsertTestCase(context.Background(), ai.hasura, &exerciseId, &testCase.Visibility)
		if err != nil {
			return err
		}

		// update the test case id
		testCases[i].Id = testCaseInsertResponse.Insert_test_case.Returning[0].Id
	}

	// convert test cases to json string
	testCasesBytes, err := json.Marshal(testCasesJSON)
	if err != nil {
		return err
	}

	testCasesStr := string(testCasesBytes)

	// generate new config file
	configFileContent, err := GenerateConfigFile(testCases)
	if err != nil {
		return err
	}

	// store the generated results to minio
	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/description.md", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(formattedQuestionDescription), int64(len(formattedQuestionDescription)), minio.PutObjectOptions{ContentType: "text/plain"})
	if err != nil {
		return err
	}

	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/test_cases.json", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(testCasesStr), int64(len(testCasesStr)), minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		return err
	}

	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/config.yaml", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(configFileContent), int64(len(configFileContent)), minio.PutObjectOptions{ContentType: "application/x-yaml"})
	if err != nil {
		return err
	}

	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/config.properties", task.Semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(configProperties), int64(len(configProperties)), minio.PutObjectOptions{ContentType: "application/text"})
	if err != nil {
		return err
	}

	ai.databaseMu.Unlock()

	// notify the frontend that the exercise list has been updated
	ai.ExerciseListUpdateChan <- struct{}{}

	return nil
}

func (ai *AiClient) HandleSecondRoundGeneration(task SecondRoundGenerationTask) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ai.hasura, &task.CourseId)
	if err != nil {
		return err
	}
	courseCode := courseCodeResponse.Course[0].Course_code

	// extract description from minio
	description, err := util.MinioReadFromObjectasStr(ai.minio, "exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/description.md", task.Semester, courseCode, task.ExerciseId))
	if err != nil {
		return err
	}

	// extract test cases from minio
	testCasesJSON, err := util.MinioReadFromObjectasJson(ai.minio, "exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/test_cases.json", task.Semester, courseCode, task.ExerciseId), &[]util.TestCase{})
	if err != nil {
		return err
	}
	testCases := *testCasesJSON.(*[]util.TestCase)

	generatedSolution, err := ai.SolutionGenerationAgent(description, testCases, 0, task)
	if err != nil {
		return err
	}

	// store the generated solution to minio
	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/solution.py", task.Semester, courseCode, task.ExerciseId), strings.NewReader(generatedSolution), int64(len(generatedSolution)), minio.PutObjectOptions{ContentType: "application/x-python"})
	if err != nil {
		return err
	}

	// update the exercise status
	exerciseDetail, err := genqlient.GetInstructorExerciseDetail(context.Background(), ai.hasura, &task.UserId, &task.CourseId, &task.ExerciseId, &task.Semester)
	exerciseName := exerciseDetail.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_name
	exerciseDifficulty := exerciseDetail.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Difficulty

	exerciseStatus := "draft_round2"
	_, err = genqlient.UpdateExerciseDetail(context.Background(), ai.hasura, &task.ExerciseId, &exerciseName, exerciseDifficulty, &exerciseStatus)
	if err != nil {
		return err
	}

	// notify the frontend that the exercise list has been updated
	ai.ExerciseListUpdateChan <- struct{}{}

	ai.logger.Info("AI Agent: Second round generation task completed", slog.Int("exercise id", task.ExerciseId))

	return nil
}

//go:embed mock_generation_data/solution.py
var MockSolution string

func (ai *AiClient) MockHandleSecondRoundGeneration(task SecondRoundGenerationTask) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ai.hasura, &task.CourseId)
	if err != nil {
		return err
	}
	courseCode := courseCodeResponse.Course[0].Course_code

	// extract description from minio
	description, err := util.MinioReadFromObjectasStr(ai.minio, "exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/description.md", task.Semester, courseCode, task.ExerciseId))
	if err != nil {
		return err
	}

	// extract test cases from minio
	testCasesJSON, err := util.MinioReadFromObjectasJson(ai.minio, "exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/test_cases.json", task.Semester, courseCode, task.ExerciseId), &[]util.TestCase{})
	if err != nil {
		return err
	}
	testCases := *testCasesJSON.(*[]util.TestCase)

	_, _ = description, testCases // silences variable declare and unused

	generatedSolution := MockSolution

	time.Sleep(5 * time.Second)

	// generatedSolution, err := ai.SolutionGenerationAgent(description, testCases, 0, task)
	// if err != nil {
	// 	return err
	// }

	// store the generated solution to minio
	_, err = ai.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/solution.py", task.Semester, courseCode, task.ExerciseId), strings.NewReader(generatedSolution), int64(len(generatedSolution)), minio.PutObjectOptions{ContentType: "application/x-python"})
	if err != nil {
		return err
	}

	// update the exercise status
	exerciseDetail, err := genqlient.GetInstructorExerciseDetail(context.Background(), ai.hasura, &task.UserId, &task.CourseId, &task.ExerciseId, &task.Semester)
	exerciseName := exerciseDetail.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_name
	exerciseDifficulty := exerciseDetail.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Difficulty

	exerciseStatus := "draft_round2"
	_, err = genqlient.UpdateExerciseDetail(context.Background(), ai.hasura, &task.ExerciseId, &exerciseName, exerciseDifficulty, &exerciseStatus)
	if err != nil {
		return err
	}

	// notify the frontend that the exercise list has been updated
	ai.ExerciseListUpdateChan <- struct{}{}

	return nil
}

func (ai *AiClient) HandleStyleSuggestionGeneration(task StyleGenerationTask) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ai.hasura, &task.CourseId)
	if err != nil {
		return err
	}
	courseCode := courseCodeResponse.Course[0].Course_code

	// get user itsc
	role := "student"
	userBasicInfoResponse, err := genqlient.GetUserBasicInfo(context.Background(), ai.hasura, &task.UserId, &task.Semester, &role)
	if err != nil {
		return err
	}
	email := userBasicInfoResponse.User[0].Email
	itsc := strings.Split(email, "@")[0]

	// generate style suggestion
	ai.logger.Info("AI Agent: Generating style suggestion...")
	styleSuggestion, err := ai.StyleSuggestionAgent(task.Code)
	if err != nil {
		return err
	}
	ai.logger.Info("AI Agent: Style suggestion finish generation.")

	// store the generated style suggestion to minio
	_, err = ai.minio.PutObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/style.md", task.Semester, courseCode, task.ExerciseId, itsc, task.SubmissionId), strings.NewReader(styleSuggestion), int64(len(styleSuggestion)), minio.PutObjectOptions{ContentType: "text/plain"})
	if err != nil {
		return err
	}

	ai.logger.Info("AI Agent: Style suggestion task completed", slog.Int("submission id", task.SubmissionId))
	return nil
}

func (ai *AiClient) MockHandleStyleSuggestionGeneration(task StyleGenerationTask) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ai.hasura, &task.CourseId)
	if err != nil {
		return err
	}
	courseCode := courseCodeResponse.Course[0].Course_code

	// get user itsc
	role := "student"
	userBasicInfoResponse, err := genqlient.GetUserBasicInfo(context.Background(), ai.hasura, &task.UserId, &task.Semester, &role)
	if err != nil {
		return err
	}
	email := userBasicInfoResponse.User[0].Email
	itsc := strings.Split(email, "@")[0]

	// generate style suggestion
	ai.logger.Info("AI Agent: Generating style suggestion...")
	styleSuggestion, err := "This is an example style suggestion.\n\n1. Use meaningful variable names.\n2. Follow PEP 8 style guide.\n3. Write docstrings for functions.", nil
	time.Sleep(5 * time.Second)
	ai.logger.Info("AI Agent: Style suggestion finish generation.")

	// store the generated style suggestion to minio
	_, err = ai.minio.PutObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/style.md", task.Semester, courseCode, task.ExerciseId, itsc, task.SubmissionId), strings.NewReader(styleSuggestion), int64(len(styleSuggestion)), minio.PutObjectOptions{ContentType: "text/plain"})
	if err != nil {
		return err
	}

	ai.logger.Info("AI Agent: Style suggestion task completed", slog.Int("submission id", task.SubmissionId))
	return nil
}

//go:embed ai_prompt/question_design_agent_prompt.txt
var questionAgentSystemPromptTemplate string

func (ai *AiClient) QuestionDesignAgent(difficulty string, targetTopic string, allowedTopics string) (ExerciseDescription, error) {
	// insert the dynamic values into the prompt
	tmpl, err := template.New("question design prompt").Parse(questionAgentSystemPromptTemplate)
	if err != nil {
		return ExerciseDescription{}, fmt.Errorf("failed to parse question design agent's prompt template: %w", err)
	}

	data := QuestionDesignPromptVariables{
		Difficulty:    strings.ToUpper(difficulty),
		TargetTopic:   targetTopic,
		AllowedTopics: allowedTopics,
	}

	var systemPrompt bytes.Buffer

	if err := tmpl.Execute(&systemPrompt, data); err != nil {
		return ExerciseDescription{}, fmt.Errorf("failed to execute question design agent's prompt template: %w", err)
	}

	systemPromptStr := systemPrompt.String()

	// Create a chat completion request
	request := &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekReasoner, // DeepSeek V3
		Messages: []deepseek.ChatCompletionMessage{
			{Role: deepseek.ChatMessageRoleSystem, Content: systemPromptStr},
			{Role: deepseek.ChatMessageRoleUser, Content: "Generate one question description based on the system prompt."},
		},
	}

	// Send the request and handle the response
	retry_attempt := 0
	MAX_RETRY_ATTEMPT := 3
	for retry_attempt < MAX_RETRY_ATTEMPT {
		response, err := ai.Client.CreateChatCompletion(context.Background(), request)
		if err == nil {
			// Attempt to unmarshal the generated content
			var questionDescriptionJSON ExerciseDescription
			if unmarshalErr := json.Unmarshal([]byte(response.Choices[0].Message.Content), &questionDescriptionJSON); unmarshalErr == nil {
				return questionDescriptionJSON, nil
			}
		}
		retry_attempt++
		time.Sleep(5 * time.Second)
	}

	return ExerciseDescription{}, fmt.Errorf("failed to generate valid question description after %d attempts", MAX_RETRY_ATTEMPT)
}

//go:embed ai_prompt/test_design_agent_prompt.txt
var testDesignAgentSystemPromptTemplate string

func (ai *AiClient) TestDesignAgent(questionDescription string) ([]GeneratedTestCase, error) {
	// Create a chat completion request
	request := &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekReasoner, // deepseek.OpenRouterDeepSeekR1
		Messages: []deepseek.ChatCompletionMessage{
			{Role: deepseek.ChatMessageRoleSystem, Content: testDesignAgentSystemPromptTemplate},
			{Role: deepseek.ChatMessageRoleUser, Content: questionDescription},
		},
	}

	// Send the request and handle the response
	retry_attempt := 0
	MAX_RETRY_ATTEMPT := 3
	for retry_attempt < MAX_RETRY_ATTEMPT {
		response, err := ai.Client.CreateChatCompletion(context.Background(), request)
		if err == nil {
			//unmarshal the generated content
			var testCases []GeneratedTestCase
			if unmarshalErr := json.Unmarshal([]byte(response.Choices[0].Message.Content), &testCases); unmarshalErr == nil {
				return testCases, nil
			}
		}
		retry_attempt++
		time.Sleep(5 * time.Second)
	}

	return nil, fmt.Errorf("failed to generate valid test cases after %d attempts", MAX_RETRY_ATTEMPT)
}

func (ai *AiClient) GradeAndGetResult(userId int, courseId int, exerciseId int, semester int, code string) (*util.Payload, error) {

	taskId := uuid.New()
	task := GraderExecTask{
		TaskId:       taskId,
		UserId:       userId,
		CourseId:     courseId,
		ExerciseId:   exerciseId,
		Semester:     semester,
		Code:         code,
		IsSubmission: false,
	}

	// enqueue the task
	ai.grader.Enqueue(task)

	// get result
	for {
		ai.grader.ResultChanMutex.RLock()
		taskChan, ok := ai.grader.ResultChanList[taskId]
		ai.grader.ResultChanMutex.RUnlock()
		if !ok {
			return nil, fmt.Errorf("AIAgentClient: Error occured in grading")
		}
		select {
		case gradeResult, ok := <-taskChan:
			if !ok {
				ai.grader.ResultChanMutex.Lock()
				delete(ai.grader.ResultChanList, taskId)
				ai.grader.ResultChanMutex.Unlock()
				return nil, fmt.Errorf("AIAgentClient: Channel closed unexpectedly")
			}
			ai.grader.ResultChanMutex.Lock()
			close(ai.grader.ResultChanList[taskId])
			delete(ai.grader.ResultChanList, taskId)
			ai.grader.ResultChanMutex.Unlock()
			return &gradeResult, nil
		default:
			time.Sleep(5 * time.Second)
		}
	}
}

//go:embed ai_prompt/solution_generation_agent_system_prompt.txt
var solutionGenerationAgentSystemPromptTemplate string

//go:embed ai_prompt/solution_generation_agent_user_prompt.txt
var solutionGenerationAgentUserPromptTemplate string

func (ai *AiClient) SolutionGenerationAgent(description string, testCases []util.TestCase, userId int, task SecondRoundGenerationTask) (string, error) {
	// insert the dynamic values into the prompt
	sysTmpl, err := template.New("solution generation system prompt").Parse(solutionGenerationAgentSystemPromptTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse solution generation agent's system prompt template: %w", err)
	}

	data := SolutionGenerationSystemPromptVariables{
		Description:   description,
		TestCases:     testCases,
		TargetTopic:   task.TargetTopic,
		AllowedTopics: task.AllowedTopics,
	}

	var systemPrompt bytes.Buffer

	if err := sysTmpl.Execute(&systemPrompt, data); err != nil {
		return "", fmt.Errorf("failed to execute solution generation agent's system prompt template: %w", err)
	}
	systemPromptStr := systemPrompt.String()

	userTmpl, err := template.New("solution generation user prompt").Parse(solutionGenerationAgentUserPromptTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse solution generation agent's user prompt template: %w", err)
	}

	var userPrompt bytes.Buffer

	// start the iterative generation process
	messages := []deepseek.ChatCompletionMessage{
		{
			Role:    deepseek.ChatMessageRoleSystem,
			Content: systemPromptStr,
		},
		{
			Role:    deepseek.ChatMessageRoleUser,
			Content: "Generate a solution for the question description and test cases provided in the system prompt. The solution should be in Python and should pass all the test cases.",
		},
	}

	isSolutionCorrect := false
	MAX_GENERATION_ATTEMPT := 3
	var generatedSolution string

	for attempt := 0; attempt < MAX_GENERATION_ATTEMPT; attempt++ {
		// generate solution
		response, err := ai.Client.CreateChatCompletion(context.Background(), &deepseek.ChatCompletionRequest{
			Model:    deepseek.DeepSeekReasoner, // deepseek.OpenRouterDeepSeekR1
			Messages: messages,
		})
		if err != nil {
			return "", fmt.Errorf("Solution generation agent failed: %v", err)
		}

		generatedSolution = response.Choices[0].Message.Content

		executionResultPayload, err := ai.GradeAndGetResult(userId, task.CourseId, task.ExerciseId, task.Semester, generatedSolution)
		if err != nil {
			return "", err
		}

		executionResult := executionResultPayload.Data.([]GradeResult)

		// loop through the test cases to see if there is any incorrect test cases
		isSolutionCorrect = true
		for _, testCase := range executionResult {
			isSolutionCorrect = isSolutionCorrect && (testCase.Verdict == "passed")
		}

		if isSolutionCorrect {
			return generatedSolution, nil
		}

		// insert execution results to user prompt
		if err := userTmpl.Execute(&userPrompt, executionResult); err != nil {
			return "", fmt.Errorf("failed to execute solution generation agent's user prompt template: %w", err)
		}
		userPromptStr := userPrompt.String()

		// add the generated solution and execution result to the message sequence
		generatedSolutionMessage, err := deepseek.MapMessageToChatCompletionMessage(response.Choices[0].Message)
		if err != nil {
			return "", fmt.Errorf("failed to map generated solution message in solution generation agent: %w", err)
		}
		messages = append(messages, generatedSolutionMessage)

		messages = append(messages, deepseek.ChatCompletionMessage{
			Role:    deepseek.ChatMessageRoleUser,
			Content: userPromptStr,
		})
	}

	// add a line "# this solution is incorrect" to indicate the generation failed to get a correct solution
	generatedSolution = fmt.Sprintf("# this solution is incorrect, please perform further modification\n%s", generatedSolution)
	return generatedSolution, nil
}

//go:embed ai_prompt/style_suggestion_agent_prompt.txt
var styleSuggestionAgentSystemPrompt string

func (ai *AiClient) StyleSuggestionAgent(code string) (string, error) {
	// Create a chat completion request
	request := &deepseek.ChatCompletionRequest{
		Model: deepseek.DeepSeekReasoner, // DeepSeek R1
		Messages: []deepseek.ChatCompletionMessage{
			{Role: deepseek.ChatMessageRoleSystem, Content: styleSuggestionAgentSystemPrompt},
			{Role: deepseek.ChatMessageRoleUser, Content: code},
		},
	}

	// Send the request and handle the response
	response, err := ai.Client.CreateChatCompletion(context.Background(), request)
	if err != nil {
		// Attempt to unmarshal the generated content
		ai.logger.Info("AI agent: Style suggestion generation failed.", slog.String("error", err.Error()))
		return "The service is current not available.", nil
	}

	return response.Choices[0].Message.Content, nil
}
