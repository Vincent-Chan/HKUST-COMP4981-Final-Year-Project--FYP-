package client

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/Khan/genqlient/graphql"
	"github.com/google/uuid"
	"github.com/minio/minio-go"
)

type GradeResult struct {
	Id           int    `json:"id"`
	Input        string `json:"input"`
	Output       string `json:"output"`
	ActualOutput string `json:"actual_output"`
	ErrorMessage string `json:"error_message"`
	Visibility   string `json:"visibility"`
	Verdict      string `json:"verdict"`
}

type GraderExecTask struct {
	TaskId       uuid.UUID
	UserId       int
	CourseId     int
	ExerciseId   int
	Semester     int
	Code         string
	IsSubmission bool
}

type GraderExecClient struct {
	NumWorkers      int
	TaskQueue       chan GraderExecTask
	Hasura          *graphql.Client
	Minio           *minio.Client
	ResultChanList  map[uuid.UUID]chan util.Payload
	ResultChanMutex sync.RWMutex
	ai              *AiClient
}

type TestCase = util.TestCase

func initGraderExecClient(config config.GraderConfig, hasura *graphql.Client, minio *minio.Client, ai *AiClient) *GraderExecClient {
	return &GraderExecClient{
		NumWorkers:      config.NumWorkers,
		TaskQueue:       make(chan GraderExecTask, 100),
		Hasura:          hasura,
		Minio:           minio,
		ResultChanList:  make(map[uuid.UUID]chan util.Payload),
		ResultChanMutex: sync.RWMutex{},
		ai:              ai,
	}
}

func (c *GraderExecClient) MakeResultChan(uuid uuid.UUID) {
	c.ResultChanMutex.Lock()
	defer c.ResultChanMutex.Unlock()
	c.ResultChanList[uuid] = make(chan util.Payload, 1)
}

func (c *GraderExecClient) Enqueue(task GraderExecTask) {
	c.TaskQueue <- task
	// make the correspoding result channel for the task
	c.MakeResultChan(task.TaskId)
}

func (c *GraderExecClient) Listen() {
	// run in goroutine
	for {
		task := <-c.TaskQueue
		fmt.Println("GraderExecClient: received task", task)
		if err := c.HandleGradeTask(task); err != nil {
			slog.Error("GraderExecClient: failed to handle task", "error", err)
			// close the result channel
			c.ResultChanMutex.Lock()
			if _, ok := c.ResultChanList[task.TaskId]; ok {
				close(c.ResultChanList[task.TaskId])
				delete(c.ResultChanList, task.TaskId)
			}
			c.ResultChanMutex.Unlock()
		}
	}
}

func (c *GraderExecClient) HandleGradeTask(task GraderExecTask) error {
	// start process the task
	// get course code for a certain course for minio retrieval
	response, err := genqlient.GetCourseCodeFromId(context.Background(), *c.Hasura, &task.CourseId)
	if err != nil {
		return err
	}
	courseCode := response.Course[0].Course_code
	// int -> str
	semesterStr := strconv.Itoa(task.Semester)
	exerciseIdStr := strconv.Itoa(task.ExerciseId)

	// retrieve config.yaml, config.properties from minio
	configYaml, err := util.MinioReadFromObjectasStr(c.Minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "config.yaml"))
	if err != nil {
		return err
	}
	configProperties, err := util.MinioReadFromObjectasStr(c.Minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "config.properties"))
	if err != nil {
		return err
	}

	// create a docker container for grader
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	container := util.NewDockerGradeContainer()
	err = container.Init(logger)
	if err != nil {
		return err
	}
	defer container.Terminate(logger)

	// container created successfully, send files into the container
	// zinc grader jar
	if err := container.InsertFile("jar/zinc-grader-standalone.jar", "/root/zinc-grader-standalone.jar"); err != nil { // this path may need to be changed
		return err
	}

	// config.yaml, config.properties
	if err := container.WriteAsFile(configYaml, "/root/config.yaml"); err != nil {
		return err
	}
	if err := container.WriteAsFile(configProperties, "/root/config.properties"); err != nil {
		return err
	}

	// user's submitted code
	if _, _, err := container.ExecuteCommand([]string{"/bin/sh", "-c", "mkdir /root/code && mkdir /root/code/submission"}); err != nil {
		return err
	}
	if err := container.WriteAsFile(task.Code, "/root/code/submission/main.py"); err != nil {
		return err
	}

	// grade
	_, _, err = container.ExecuteCommand([]string{"/bin/sh", "-c", "cd /root && java -jar zinc-grader-standalone.jar run --profile=$PWD/config.properties --config=$PWD/config.yaml && ls grader-out"})
	if err != nil {
		return err
	}

	// cd to /root/grader-out/output-folder <- there will be only one folder with complicated name in grader-out after the execution
	_, _, err = container.ExecuteCommand([]string{"/bin/sh", "-c", "cd /root/grader-out/*/ && ls && xz -d report.json.xz"})
	if err != nil {
		return err
	}

	outputJsonStr, err := container.ReadFile("/root/grader-out/*/report.json")
	if err != nil {
		return err
	}

	// prepare the result object
	buffer := []GradeResult{}
	globalSubmissionStatus := "passed"

	// clean the string by finding the first '{' character and last '}' character
	startBraceIdx := strings.Index(outputJsonStr, "{")
	stopBraceIdx := strings.LastIndex(outputJsonStr, "}")
	if startBraceIdx > stopBraceIdx {
		return fmt.Errorf("GraderExecClient: invalid json string")
	}
	// special case: cannot detect the braces, due to no test cases
	if startBraceIdx != -1 && stopBraceIdx != -1 {
		outputJsonStr = outputJsonStr[startBraceIdx : stopBraceIdx+1]

		// Get the result body
		var outputBody map[string]interface{}
		err = json.Unmarshal([]byte(outputJsonStr), &outputBody)
		if err != nil {
			return err
		}

		// focus on "stageReports" -> "stdioTest"
		stageReports := outputBody["stageReports"].(map[string]interface{})
		if _, ok := stageReports["stdioTest"]; !ok {
			return fmt.Errorf("GraderExecClient: stdioTest not found in stageReports")
		}
		stdioTest := stageReports["stdioTest"].([]interface{})
		for _, stdioTestItem := range stdioTest {
			stdin := strings.Join(util.InterfaceSliceToStringSlice(stdioTestItem.(map[string]interface{})["stdin"].([]interface{})), "\n")
			stdout := strings.Join(util.InterfaceSliceToStringSlice(stdioTestItem.(map[string]interface{})["stdout"].([]interface{})), "\n")
			stderr := strings.Join(util.InterfaceSliceToStringSlice(stdioTestItem.(map[string]interface{})["stderr"].([]interface{})), "\n")
			expect := strings.Join(util.InterfaceSliceToStringSlice(stdioTestItem.(map[string]interface{})["expect"].([]interface{})), "\n")
			hasTimedOut := stdioTestItem.(map[string]interface{})["hasTimedOut"].(bool)
			visibility := stdioTestItem.(map[string]interface{})["visibility"].(string)
			testCaseId := int(stdioTestItem.(map[string]interface{})["id"].(float64))
			verdict := "passed"

			// set visibility
			if visibility == "ALWAYS_HIDDEN" {
				visibility = "hidden"
			} else if visibility == "ALWAYS_VISIBLE" {
				visibility = "visible"
			}

			// update globalSubmissionStatus and verdict
			if stderr != "" {
				globalSubmissionStatus = "error"
				verdict = "error"
			}

			if globalSubmissionStatus != "error" && (hasTimedOut || stdout != expect) {
				globalSubmissionStatus = "failed"
			}

			if verdict != "error" && (hasTimedOut || stdout != expect) {
				verdict = "failed"
			}

			// if timeout, set error message to show timeout
			if hasTimedOut {
				stderr = "Execution time limit exceeded"
			}

			// construct return body
			buffer = append(buffer, GradeResult{
				Id:           testCaseId,
				Input:        stdin,
				Output:       expect,
				ActualOutput: stdout,
				ErrorMessage: stderr,
				Visibility:   visibility,
				Verdict:      verdict,
			})
		}
	}
	// if isSubmission, store records into db, store code and result into minio
	// get user itsc
	if task.IsSubmission {

		// store records in submission table
		responsePost, err := genqlient.PostStudentSubmissionResult(context.Background(), *c.Hasura, &task.UserId, &task.ExerciseId, &globalSubmissionStatus)
		if err != nil {
			return err
		}
		submissionId := responsePost.Insert_submission_one.Submission_id

		// update solve_status in user_exercise_relation
		solveStatus := "attempted"
		if globalSubmissionStatus == "passed" {
			solveStatus = "solved"
		}
		responseGetSolveStatus, err := genqlient.GetStudentExerciseSolveStatus(context.Background(), *c.Hasura, &task.UserId, &task.ExerciseId)
		if err != nil {
			return err
		}
		if len(responseGetSolveStatus.User_exercise_relation) == 0 {
			// unattempted
			_, err = genqlient.InsertStudentExerciseSolveStatus(context.Background(), *c.Hasura, &task.UserId, &task.ExerciseId, &solveStatus)
			if err != nil {
				return err
			}
		} else {
			// update
			_, err = genqlient.UpdateStudentExerciseSolveStatus(context.Background(), *c.Hasura, &task.UserId, &task.ExerciseId, &solveStatus)
			if err != nil {
				return err
			}
		}

		submissionIdStr := strconv.Itoa(submissionId)

		role := "student"
		userBasicInfoResponse, err := genqlient.GetUserBasicInfo(context.Background(), *c.Hasura, &task.UserId, &task.Semester, &role)
		if err != nil {
			return err
		}
		email := userBasicInfoResponse.User[0].Email
		itsc := strings.Split(email, "@")[0]

		err = util.MinioWriteObjectAsJson(c.Minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "result.json"), buffer)
		if err != nil {
			return err
		}
		err = util.MinioWriteAsFile(c.Minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "code.py"), task.Code)
		if err != nil {
			return err
		}

		// call style suggestion agent
		task := StyleGenerationTask{
			UserId:       task.UserId,
			CourseId:     task.CourseId,
			ExerciseId:   task.ExerciseId,
			Semester:     task.Semester,
			SubmissionId: submissionId,
			Code:         task.Code,
		}

		c.ai.StyleSuggestionEnqueue(task)
	}

	// we got the outputJsonStr, send it to the result channel
	c.ResultChanList[task.TaskId] <- util.Payload{
		Data: buffer,
	}

	// perform delayed cleanup on the channel
	go func() {
		// sleep 1 minute
		time.Sleep(1 * time.Minute)
		// check if the Channel still exist
		c.ResultChanMutex.Lock()
		defer c.ResultChanMutex.Unlock()
		_, ok := c.ResultChanList[task.TaskId]
		if !ok {
			return
		}
		// exist, close and delete the channel
		close(c.ResultChanList[task.TaskId])
		delete(c.ResultChanList, task.TaskId)
		slog.Info("GraderExecClient: result retrieval expired, cleaned up result channel", "task_id", task.TaskId)
		slog.Info("GraderExecClient: current no. of result channels: ", "count", len(c.ResultChanList))
	}()

	return nil
}

func (c *GraderExecClient) CallStyleSuggestionAndStore(itsc string, semesterStr string, courseCode string, exerciseIdStr string, submissionIdStr string, code string) error {
	// this func is being called in goroutine
	slog.Info("GraderExecClient: calling style suggestion and store", "itsc", itsc, "semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "submission", submissionIdStr)
	response, err := MockStyleSuggestionFunc(code) // response: string, error
	if err != nil {
		// error in generation, still write error inside minio
		errInner := util.MinioWriteAsFile(c.Minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "style.md"), "An error occured in style suggestion generation.")
		if errInner != nil {
			slog.Error("GraderExecClient: failed to write error in style suggestion generation", "error", err)
			panic(errInner)
		}
		return err
	}
	// fmt.Println("response", response)
	// store in minio
	err = util.MinioWriteAsFile(c.Minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "style.md"), response)
	if err != nil {
		return err
	}
	return nil
}

//go:embed mock_generation_data/style.md
var MockStyleSuggestion string

func MockStyleSuggestionFunc(code string) (string, error) {
	time.Sleep(5 * time.Second)
	return MockStyleSuggestion, nil
}

func GenerateConfigFile(testCases []TestCase) (string, error) {
	// define template helper functions
	isTestCaseVisible := func(visibility string) bool {
		return visibility == "visible"
	}

	indentInputOutput := func(s string) string {
		lines := strings.Split(s, "\n")
		if len(lines) <= 1 {
			return s
		}

		for i := 1; i < len(lines); i++ {
			lines[i] = "        " + lines[i]
		}
		return strings.Join(lines, "\n")
	}

	// read the template file
	templateString, err := os.ReadFile("internal/client/template/template_config.yaml")
	if err != nil {
		panic(err)
	}

	// Parse the template
	t := template.New("grader config").Funcs(template.FuncMap{
		"isTestCaseVisible": isTestCaseVisible,
		"indentInputOutput": indentInputOutput,
	})

	t, err = t.Parse(string(templateString))
	if err != nil {
		panic(err)
	}

	var configFile bytes.Buffer

	if err := t.Execute(&configFile, testCases); err != nil {
		return "", err
	}

	return configFile.String(), nil
}
