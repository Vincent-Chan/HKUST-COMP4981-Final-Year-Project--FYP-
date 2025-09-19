package exercise

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/google/uuid"
)

func (sc *StudentExerciseController) processGetStudentExerciseDetailRequest(userId int, courseId int, exerciseId int, semester int) (*util.Payload, error) {
	response, err := genqlient.GetStudentExerciseDetail(context.Background(), sc.hasura, &userId, &courseId, &exerciseId, &semester)
	if err != nil {
		return nil, err
	}
	// gather return values
	exerciseName := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_name
	exerciseNum := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_number
	exerciseUpdatedAt := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Exercise_updated_at
	exerciseDifficulty := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Difficulty
	courseCode := response.User[0].User_course_relations[0].Course.Course_code
	language := response.User[0].User_course_relations[0].Course.Language.Name
	IssueCount := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Issues_aggregate.Aggregate.Count
	IssueReportedByUser := len(response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Have_report_issues) > 0
	submissions := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.User_submissions
	exerciseTopic := response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Topic.Name
	var exerciseSolveStatus string
	// if not contains a user_exercise_relation -> unattempted
	if len(response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.User_exercise_relations) == 0 {
		exerciseSolveStatus = "unattempted"
	} else {
		// contains a user_exercise_relation -> get the status
		exerciseSolveStatus = response.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.User_exercise_relations[0].Solve_status.Status
	}

	semesterStr := strconv.Itoa(semester)
	exerciseIdStr := strconv.Itoa(exerciseId)

	// gather minio values
	// exercise description
	description, err := util.MinioReadFromObjectasStr(sc.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "description.md"))
	if err != nil {
		return nil, err
	}

	// exercise solution
	solution, err := util.MinioReadFromObjectasStr(sc.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "solution.py"))
	if err != nil {
		return nil, err
	}

	// exercise hint
	// hint, err := util.MinioReadFromObjectasStr(sc.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "hint.md"))
	// if err != nil {
	// 	return nil, err
	// }

	// test cases
	testCases, err := util.MinioReadFromObjectasJson(sc.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "test_cases.json"), &[]StudentExerciseTestCase{})
	if err != nil {
		return nil, err
	}

	subs := []*SubmissionSummary{}
	for _, submission := range submissions {
		subs = append(subs, &SubmissionSummary{
			Id:     submission.Submission_id,
			Status: submission.Submission_status,
			Time:   submission.Submission_time.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02 15:04:05"),
		})
	}

	return &util.Payload{
		Data: StudentExerciseDetail{
			ExerciseId:          exerciseId,
			ExerciseName:        exerciseName,
			ExerciseNum:         exerciseNum,
			ExerciseTopic:       exerciseTopic,
			ExerciseDifficulty:  *exerciseDifficulty,
			ExerciseDescription: description,
			ExerciseUpdatedAt:   exerciseUpdatedAt.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02 15:04:05"),
			ExerciseSolution:    solution,
			ExerciseSolveStatus: exerciseSolveStatus,
			Language:            language,
			IssueCount:          IssueCount,
			IssueReportedByUser: IssueReportedByUser,
			TestCases:           *testCases.(*[]StudentExerciseTestCase),
			Submissions:         subs,
		},
	}, nil
}

// TASK-109
func (sc *StudentExerciseController) processGetStudentExerciseListRequest(userId int, topicsIdxArr []int, page int) (*StudentExerciseList, error) {
	exercisePerPage := 10
	pageIdx := page - 1

	if len(topicsIdxArr) == 0 {
		studentExerciseList := StudentExerciseList{Exercises: []StudentExerciseSummary{}, NumPages: 0}
		return &studentExerciseList, nil
	}

	exerciseList, err := genqlient.GetStudentCourseExerciseList(context.Background(), sc.hasura, userId, topicsIdxArr)
	if err != nil {
		return nil, err
	}

	// convert to StudentExerciseList
	studentExerciseList := StudentExerciseList{Exercises: []StudentExerciseSummary{}, NumPages: 0}
	for _, exercise := range exerciseList.Exercises {
		isReported := len(exercise.Issues) > 0
		solveStatus := "unattempted"
		if len(exercise.User_exercise_relations) > 0 {
			solveStatus = exercise.User_exercise_relations[0].Status
		}
		studentExerciseList.Exercises = append(studentExerciseList.Exercises, StudentExerciseSummary{
			Id:          exercise.Id,
			Difficulty:  *exercise.Difficulty,
			QuestionNo:  exercise.Question_no,
			Title:       exercise.Title,
			Topic:       exercise.Exercise_topic_relations[0].Topic.Name,
			SolveStatus: solveStatus,
			IsReported:  isReported,
		})
	}

	// pagiation
	studentExerciseList.NumPages = int(math.Ceil(float64(len(studentExerciseList.Exercises)) / float64(exercisePerPage)))
	studentExerciseList.Exercises = studentExerciseList.Exercises[min(pageIdx*exercisePerPage, len(studentExerciseList.Exercises)):min((pageIdx+1)*exercisePerPage, len(studentExerciseList.Exercises))]

	return &studentExerciseList, nil
}

func (sc *StudentExerciseController) processPostStudentExerciseTestRequest(info UserExerciseInfo, code string, isSubmission bool) (uuid.UUID, error) {
	// TODO: TASK-117
	// construct task to run
	taskId := uuid.New()
	task := client.GraderExecTask{
		TaskId:       taskId,
		UserId:       info.UserId,
		CourseId:     info.CourseId,
		ExerciseId:   info.ExerciseId,
		Semester:     info.Semester,
		Code:         code,
		IsSubmission: isSubmission,
	}
	// put into grading
	sc.grader.Enqueue(task)

	return taskId, nil
}

// a test command to execute functions in container
// exitCode, output, err := container.ExecuteCommand([]string{"/bin/sh", "-c", "pwd && echo hello world && java -version"})
// fmt.Println(exitCode, output)
// http POST localhost:3080/v1/student/courses/2/exercises/46/test cookie:user_id=1 semester==2430 code=print\(\"hello\ \"\+input\(\)\)
// http localhost:3080/v1/student/courses/2/exercises/46/grade_result cookie:user_id=1 task_id==

// http POST localhost:3080/v1/student/courses/2/exercises/46/test cookie:user_id=1 semester==2430 code=cHJpbnQoImhlbGxvICIraW5wdXQoKSk%3D

//debug code:
// a, b, err := container.ExecuteCommand([]string{"/bin/sh", "-c", "ls /var/run/"})
// fmt.Println(a, b, err)
// a, b, err = container.ExecuteCommand([]string{"/bin/sh", "-c", "pwd && cd /root && ls -la && java -jar zinc-grader-standalone.jar run --profile=$PWD/config.properties --config=$PWD/config.yaml"})
// fmt.Println(a, b, err)

func (sc *StudentExerciseController) processPostStudentExerciseIssueRequest(userId int, courseId int, exerciseId int, semester int, issue IssueEntry) error {
	fmt.Println("receive issue: ", issue.IssueTypeId, issue.Description)
	response, err := genqlient.PostStudentExerciseIssue(context.Background(), sc.hasura, &userId, &courseId, &exerciseId, &semester, &issue.IssueTypeId)
	if err != nil {
		return err
	}

	// retrieve values and store description into minio as json format
	issueId := response.Insert_issue_one.Issue_id
	issueType := response.Insert_issue_one.Issue_type.Description
	courseCode := response.Insert_issue_one.Exercise.Exercise_topic_relations[0].Topic.Week.Course.Course_code

	issueJson := IssueDetail{
		Description: issue.Description,
		ReporterId:  userId,
		IssueType:   issueType,
	}

	// issue storage path in minio: exercise/<semester>/<course_code>/<exercise_id>/<issue_id>/issue.json

	semesterStr := strconv.Itoa(semester)
	exerciseIdStr := strconv.Itoa(exerciseId)
	issueIdStr := strconv.Itoa(issueId)

	if err := util.MinioWriteObjectAsJson(sc.minio, "exercise", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "issue", issueIdStr, "issue.json"), &issueJson); err != nil {
		return err
	}
	return nil
}

func (sc *StudentExerciseController) processGetStudentLastSubmissionRequest(userId int, courseId int, exerciseId int, semester int) (*util.Payload, error) {
	response, err := genqlient.GetStudentLastSubmission(context.Background(), sc.hasura, &userId, &exerciseId)
	if err != nil {
		return nil, err
	}

	var lastSubmissionId *int
	if len(response.Submission) > 0 {
		lastSubmissionId = &response.Submission[0].Id
	}

	return &util.Payload{
		Data: struct {
			Id *int `json:"id"`
		}{
			Id: lastSubmissionId,
		},
	}, nil
}
