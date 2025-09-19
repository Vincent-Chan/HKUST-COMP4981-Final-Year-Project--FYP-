package submission

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
)

func (sc *StudentSubmissionController) processGetStudentSubmissionDetailRequest(userId int, courseId int, exerciseId int, submissionId int, semester int) (*util.Payload, error) {
	studentSubmissionDetailResponse, err := genqlient.GetStudentSubmissionDetail(context.Background(), sc.hasura, &userId, &courseId, &exerciseId, &submissionId, &semester)
	if err != nil {
		return nil, err
	}
	// gather return values
	email := studentSubmissionDetailResponse.User[0].Email
	itsc := strings.Split(email, "@")[0]
	courseCode := studentSubmissionDetailResponse.User[0].User_course_relations[0].Course.Course_code
	submissionTime := studentSubmissionDetailResponse.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Submissions[0].Submission_time
	solveStatus := studentSubmissionDetailResponse.User[0].User_course_relations[0].Course.Weeks[0].Topics[0].Exercise_topic_relations[0].Exercise.Submissions[0].Solve_status

	semesterStr := strconv.Itoa(semester)
	exerciseIdStr := strconv.Itoa(exerciseId)
	submissionIdStr := strconv.Itoa(submissionId)

	// gather minio values
	// submission code
	submissionCode, err := util.MinioReadFromObjectasStr(sc.minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "code.py"))
	if err != nil {
		return nil, err
	}

	// submission result
	submissionResult, err := util.MinioReadFromObjectasStr(sc.minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "result.json"))
	if err != nil {
		return nil, err
	}

	// // submission style
	// submissionStyle, err := util.MinioReadFromObjectasStr(sc.minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "style.md"))
	// if err != nil {
	// 	return nil, err
	// }

	var resultJson []interface{}
	err = json.Unmarshal([]byte(submissionResult), &resultJson)
	if err != nil {
		return nil, err
	}

	return &util.Payload{
		Data: StudentSubmissionDetail{
			SolveStatus: solveStatus,
			SubmitTime:  submissionTime.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02 15:04:05"),
			Code:        submissionCode,
			Results:     resultJson,
		},
	}, nil

}

func (sc *StudentSubmissionController) processGetStudentStyleSuggestionRequest(userId int, courseId int, exerciseId int, submissionId int, semester int) (*util.Payload, error) {
	studentSubmissionDetailResponse, err := genqlient.GetStudentSubmissionDetail(context.Background(), sc.hasura, &userId, &courseId, &exerciseId, &submissionId, &semester)
	if err != nil {
		return nil, err
	}

	email := studentSubmissionDetailResponse.User[0].Email
	itsc := strings.Split(email, "@")[0]
	courseCode := studentSubmissionDetailResponse.User[0].User_course_relations[0].Course.Course_code

	semesterStr := strconv.Itoa(semester)
	exerciseIdStr := strconv.Itoa(exerciseId)
	submissionIdStr := strconv.Itoa(submissionId)

	// gather minio values
	styleSuggestion, err := util.MinioReadFromObjectasStr(sc.minio, "submission", filepath.Join("semester", semesterStr, "course", courseCode, "exercise", exerciseIdStr, "user", itsc, "submission", submissionIdStr, "style.md"))
	if err != nil {
		return nil, nil // style suggestion not prepared
	}

	return &util.Payload{
		Data: struct {
			Style string `json:"style"`
		}{
			Style: styleSuggestion,
		},
	}, nil
}

func (sc *StudentSubmissionController) processDownloadStudentSubmissionReqeust() {
	// TODO: TASK-119
}
