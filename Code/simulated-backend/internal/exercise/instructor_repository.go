package exercise

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go"
)

func (ic *InstructorExerciseController) processGetInstructorIssueListRequest(userId, courseId, exerciseId, semester, page int) (*util.Payload, error) {
	issuePerPage := 10
	pageIdx := page - 1

	response, err := genqlient.GetInstructorIssueList(context.Background(), ic.hasura, &userId, &courseId, &exerciseId, &semester)
	if err != nil {
		return nil, err
	}

	// extract items from query
	issueIdList := response.Issue
	courseCode := response.Course[0].Course_code

	// retrieve item from minio
	semesterStr := strconv.Itoa(semester)
	exerciseStr := strconv.Itoa(exerciseId)

	issueList := IssueListReturnValue{Issues: []IssueSummary{}, NumPages: 0}

	for _, issueJson := range issueIdList {
		issueId := strconv.Itoa(issueJson.Issue_id)
		issuerName := issueJson.User.Name
		issueTime := issueJson.Updated_at
		issue, err := util.MinioReadFromObjectasJson(ic.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseStr, "issue", issueId, "issue.json"), &IssueDetail{})
		if err != nil {
			return nil, err
		}
		issueList.Issues = append(issueList.Issues, IssueSummary{
			Id:          issueJson.Issue_id,
			Reporter:    issuerName,
			ReportTime:  issueTime.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02 15:04:05"),
			Description: issue.(*IssueDetail).Description,
			IssueType:   issue.(*IssueDetail).IssueType,
		})
	}

	// pagination
	issueList.NumPages = int(math.Ceil(float64(len(issueIdList)) / float64(issuePerPage)))
	issueList.Issues = issueList.Issues[min(pageIdx*issuePerPage, len(issueList.Issues)):min((pageIdx+1)*issuePerPage, len(issueList.Issues))]

	return &util.Payload{
		Data: issueList,
	}, nil
}

func (ic *InstructorExerciseController) ProcessGetInstructorExerciseDetailRequest(userId int, courseId int, exerciseId int, semester int) (*util.Payload, error) {
	response, err := genqlient.GetInstructorExerciseDetail(context.Background(), ic.hasura, &userId, &courseId, &exerciseId, &semester)
	if err != nil {
		return nil, err
	}
	// gather return values
	// email := response.User[0].Email
	exerciseName := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_name
	exerciseNum := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_number
	exerciseTopic := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Topic.Name
	exerciseUpdatedAt := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_updated_at
	exerciseDifficulty := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Difficulty
	exerciseStage := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Stage
	// courseCode := response.User[0].User_course_relations[0].Course.Course_code
	language := response.User[0].User_course_relations[0].Course.Language.Name
	issueCount := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Issues_aggregate.Aggregate.Count
	passSubmissionCount := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Pass_submission_count.Aggregate.Count
	totalSubmissionCount := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Total_submission_count.Aggregate.Count

	// gather minio values
	courseCode := response.User[0].User_course_relations[0].Course.Course_code

	semesterStr := strconv.Itoa(semester)
	exerciseIdStr := strconv.Itoa(exerciseId)

	// exercise description
	description, err := util.MinioReadFromObjectasStr(ic.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "description.md"))
	if err != nil {
		return nil, err
	}
	// // exercise hint (nullable)
	// var exerciseHint *string
	// hint, err := util.MinioReadFromObjectasStr(ic.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "hint.md"))
	// if err != nil {
	// 	exerciseHint = nil
	// } else {
	// 	exerciseHint = &hint
	// }
	// exercise solution (nullable)
	var exerciseSolution *string
	solution, err := util.MinioReadFromObjectasStr(ic.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "solution.py"))
	if err != nil {
		exerciseSolution = nil
	} else {
		exerciseSolution = &solution
	}
	// test cases
	testCases, err := util.MinioReadFromObjectasJson(ic.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "test_cases.json"), &[]InstructorExerciseTestCase{})
	if err != nil {
		return nil, err
	}

	var passRate *float64
	if totalSubmissionCount == 0 {
		passRate = nil
	} else {
		pR := math.Round((float64(passSubmissionCount)/float64(totalSubmissionCount))*1000) / 10
		passRate = &pR
	}

	return &util.Payload{
		Data: &InstructorExerciseDetail{
			ExerciseId:          exerciseId,
			ExerciseName:        exerciseName,
			ExerciseNum:         exerciseNum,
			ExerciseTopic:       exerciseTopic,
			ExerciseDifficulty:  exerciseDifficulty,
			ExerciseDescription: description,
			ExerciseUpdatedAt:   exerciseUpdatedAt.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02 15:04:05"),
			ExerciseSolution:    exerciseSolution,
			ExerciseStage:       exerciseStage,
			Language:            language,
			IssueCount:          issueCount,
			TestCases:           *testCases.(*[]InstructorExerciseTestCase),
			PassRate:            passRate,
		},
	}, nil
}

func (ic *InstructorExerciseController) processPostInstructorUpdateExerciseRequest(courseId int, semester int, exerciseId int, updateData InstructorExerciseUpdateData) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ic.hasura, &courseId)

	// update exercise info in hasura
	_, err = genqlient.UpdateExerciseDetail(context.Background(), ic.hasura, &exerciseId, &updateData.Name, &updateData.Difficulty, &updateData.Status)
	if err != nil {
		return err
	}

	// update description
	_, err = ic.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/description.md", semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(updateData.Description), int64(len(updateData.Description)), minio.PutObjectOptions{ContentType: "text/plain"})
	if err != nil {
		return err
	}

	// update test cases in hasura
	// first get the current list of test cases
	testCasesResponse, err := genqlient.GetExerciseTestCaseId(context.Background(), ic.hasura, &exerciseId)
	if err != nil {
		return err
	}

	var oldTestCaseList []int
	for _, testCase := range testCasesResponse.Test_case {
		oldTestCaseList = append(oldTestCaseList, testCase.Id)
	}

	var newTestCaseList []int
	for _, testCase := range updateData.TestCases {
		newTestCaseList = append(newTestCaseList, testCase.Id)
	}

	// delete test cases
	for _, testCaseId := range oldTestCaseList {
		if !util.ContainInt(newTestCaseList, testCaseId) {
			_, err := genqlient.DeleteTestCase(context.Background(), ic.hasura, &testCaseId)
			if err != nil {
				return err
			}
		}
	}

	// insert new test cases / update existing test cases
	for i, testCase := range updateData.TestCases {
		if testCase.Id == -1 { // new test case
			insertTestCaseResponse, err := genqlient.InsertTestCase(context.Background(), ic.hasura, &exerciseId, &testCase.Visibility)
			if err != nil {
				return err
			}

			// assign the test case id to the test case
			updateData.TestCases[i].Id = insertTestCaseResponse.Insert_test_case.Returning[0].Id
		} else { // update existing test case
			_, err := genqlient.UpdateTestCase(context.Background(), ic.hasura, &testCase.Id, &testCase.Visibility)
			if err != nil {
				return err
			}
		}
	}

	// convert test cases to json string
	testCasesBytes, err := json.Marshal(updateData.TestCases)
	if err != nil {
		return err
	}

	testCasesStr := string(testCasesBytes)

	// update test cases in minio
	_, err = ic.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/test_cases.json", semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(testCasesStr), int64(len(testCasesStr)), minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		return err
	}

	// update solution
	_, err = ic.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/solution.py", semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(updateData.Solution), int64(len(updateData.Solution)), minio.PutObjectOptions{ContentType: "application/x-python"})
	if err != nil {
		return err
	}

	// remove all current submissions (avoid inconsistency in the new set of test cases and stores execution results)
	submissionResponse, err := genqlient.DeleteExerciseSubmission(context.Background(), ic.hasura, &exerciseId)
	if err != nil {
		return err
	}

	// remove all current submissions from minio
	for _, submissionInfo := range submissionResponse.Delete_submission.Returning {
		submissionId := submissionInfo.Id
		reporter := strings.Split(submissionInfo.User.Email, "@")[0]

		err = ic.minio.RemoveObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/code.py", semester, courseCodeResponse.Course[0].Course_code, exerciseId, reporter, submissionId))
		if err != nil {
			return err
		}

		err = ic.minio.RemoveObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/result.json", semester, courseCodeResponse.Course[0].Course_code, exerciseId, reporter, submissionId))
		if err != nil {
			return err
		}

		err = ic.minio.RemoveObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/style.md", semester, courseCodeResponse.Course[0].Course_code, exerciseId, reporter, submissionId))
		if err != nil {
			return err
		}
	}

	// generate new config file and store to minio
	configFileContent, err := client.GenerateConfigFile(updateData.TestCases)
	if err != nil {
		return err
	}

	_, err = ic.minio.PutObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/config.yaml", semester, courseCodeResponse.Course[0].Course_code, exerciseId), strings.NewReader(configFileContent), int64(len(configFileContent)), minio.PutObjectOptions{ContentType: "application/x-yaml"})
	if err != nil {
		return err
	}

	return nil
}

func (ic *InstructorExerciseController) processDeleteInstructorExerciseRequest(courseId int, semester int, exerciseId int) error {
	// delete exercise from hasura
	deleteExerciseResponse, err := genqlient.DeleteExercise(context.Background(), ic.hasura, &exerciseId)
	if err != nil {
		return err
	}

	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ic.hasura, &courseId)
	if err != nil {
		return err
	}

	// delete exercise content from minio
	err = ic.minio.RemoveObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/description.md", semester, courseCodeResponse.Course[0].Course_code, exerciseId))
	if err != nil {
		return err
	}

	err = ic.minio.RemoveObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/test_cases.json", semester, courseCodeResponse.Course[0].Course_code, exerciseId))
	if err != nil {
		return err
	}

	err = ic.minio.RemoveObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/solution.py", semester, courseCodeResponse.Course[0].Course_code, exerciseId))
	if err != nil {
		return err
	}

	// delete related submissions
	for _, submissionInfo := range deleteExerciseResponse.Delete_submission.Returning {
		submissionId := submissionInfo.Id
		reporter := strings.Split(submissionInfo.User.Email, "@")[0]

		err = ic.minio.RemoveObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/code.py", semester, courseCodeResponse.Course[0].Course_code, exerciseId, reporter, submissionId))
		if err != nil {
			return err
		}

		err = ic.minio.RemoveObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/result.json", semester, courseCodeResponse.Course[0].Course_code, exerciseId, reporter, submissionId))
		if err != nil {
			return err
		}

		err = ic.minio.RemoveObject("submission", fmt.Sprintf("semester/%d/course/%s/exercise/%d/user/%s/submission/%d/style.md", semester, courseCodeResponse.Course[0].Course_code, exerciseId, reporter, submissionId))
		if err != nil {
			return err
		}
	}

	// delete related issues
	for _, issueId := range deleteExerciseResponse.Delete_issue.Returning {
		err = ic.minio.RemoveObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/issue/%d/issue.json", semester, courseCodeResponse.Course[0].Course_code, exerciseId, issueId.Id))
		if err != nil {
			return err
		}
	}

	return nil
}

func (ic *InstructorExerciseController) processDeleteInstructorIssueRequest(userId int, courseId int, exerciseId int, issueId int, semester int) error {
	response, err := genqlient.DeleteIssue(context.Background(), ic.hasura, &userId, &courseId, &exerciseId, &issueId, &semester)
	if err != nil {
		return err
	}
	affectedRows := response.Delete_issue.Affected_rows
	// if no rows affected, issue does not exist
	if affectedRows == 0 {
		return nil
	}
	// get course code
	courseCode := response.Delete_issue.Returning[0].Exercise.Exercise_topic_relations[0].Topic.Week.Course.Course_code

	// type conversion
	semesterStr := strconv.Itoa(semester)
	issueIdStr := strconv.Itoa(issueId)
	exerciseIdStr := strconv.Itoa(exerciseId)
	// fmt.Println(semesterStr, courseCode, exerciseIdStr, issueIdStr)
	// delete issue from minio
	err = ic.minio.RemoveObject("exercise", fmt.Sprintf("semester/%s/course/%s/exercise/%s/issue/%s/issue.json", semesterStr, courseCode, exerciseIdStr, issueIdStr))
	if err != nil {
		return err
	}
	return nil
}

func (ic *InstructorExerciseController) processGetInstructorExerciseListRequest(courseId int, page int, stage string) (*InstructorExerciseList, error) {
	exercisePerPage := 10
	pageIdx := page - 1

	var stageArr []string
	if stage == "all" {
		stageArr = []string{"unpublished", "published", "draft_round1", "draft_round2"}
	} else {
		stageArr = []string{stage}
	}

	exerciseList, err := genqlient.GetInstructorCourseExerciseList(context.Background(), ic.hasura, &courseId, stageArr)
	if err != nil {
		return nil, err
	}

	totalSubmissionCount, err := genqlient.GetInstructorCourseExerciseListSubmissionCount(context.Background(), ic.hasura, &courseId, stageArr)
	if err != nil {
		return nil, err
	}

	// convert to InstructorExerciseList
	instructorExerciseList := InstructorExerciseList{Exercises: []InstructorExerciseSummary{}, NumPages: 0}
	for i, exercise := range exerciseList.Exercises {
		// calculate pass rate
		var passRate *float64 = (*float64)(nil)
		if totalSubmissionCount.Exercises[i].Submissions_aggregate.Aggregate.Count > 0 {
			calculatedPassRate := math.Round(float64(exercise.Submissions_aggregate.Aggregate.Passed_count)/float64(totalSubmissionCount.Exercises[i].Submissions_aggregate.Aggregate.Count)*1000) / 10
			passRate = &calculatedPassRate
		}

		instructorExerciseList.Exercises = append(instructorExerciseList.Exercises, InstructorExerciseSummary{
			Id:            exercise.Id,
			Difficulty:    *exercise.Difficulty,
			QuestionNo:    exercise.Question_no,
			Title:         exercise.Title,
			Topic:         exercise.Exercise_topic_relations[0].Topic.Name,
			ReleaseStatus: exercise.Release_status,
			ReportCount:   exercise.Issues_aggregate.Aggregate.Count,
			PassRate:      passRate,
		})
	}

	// pagination
	instructorExerciseList.NumPages = int(math.Ceil(float64(len(exerciseList.Exercises)) / float64(exercisePerPage)))
	instructorExerciseList.Exercises = instructorExerciseList.Exercises[min(pageIdx*exercisePerPage, len(instructorExerciseList.Exercises)):min((pageIdx+1)*exercisePerPage, len(instructorExerciseList.Exercises))]

	return &instructorExerciseList, nil
}

func (ic *InstructorExerciseController) sendInstructorExerciseList(c echo.Context, exerciseList *InstructorExerciseList) error {
	exerciseListJSON, err := json.Marshal(exerciseList)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(c.Response(), "data: %s\n\n", exerciseListJSON); err != nil {
		return err
	}

	c.Response().Flush()
	return nil
}
