package student

import (
	"context"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"golang.org/x/exp/rand"
)

// TASK-114
func (sc *StudentController) processGetStudentRecommendedTopicListRequest(userId int, semester int, weekNo int) (*util.Payload, error) {
	// the idea here is to prioritize topics that are not attempted yet,
	// then recommend topics that are attempted but have not been touched for the longest time

	// total number of recommended topics to return
	totalReturnNum := 6

	// get attempted topic list ordered by last attempted time
	attemptedTopicList, err := genqlient.GetStudentAttemptedTopicList(context.Background(), sc.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}

	// get all topics that are taught in or before the current week
	taughtTopicList, err := genqlient.GetStudentLearnedTopicList(context.Background(), sc.hasura, &userId, &semester, &weekNo)
	if err != nil {
		return nil, err
	}

	// randomize the order of the taught topic list
	for i := range taughtTopicList.Topic {
		j := rand.Intn(i + 1)
		taughtTopicList.Topic[i], taughtTopicList.Topic[j] = taughtTopicList.Topic[j], taughtTopicList.Topic[i]
	}

	// get all topics that are not in the attempted topic list, i.e. all unattempted topics
	recommendedTopicList := []StudentRecommendedTopic{}
	for _, taughtTopic := range taughtTopicList.Topic {
		if totalReturnNum == 0 {
			break
		}

		found := false
		for _, attemptedTopic := range attemptedTopicList.User_topic_relation {
			if taughtTopic.Id == attemptedTopic.Topic.Id {
				found = true
				break
			}
		}
		if !found {
			recommendedTopicList = append(recommendedTopicList, StudentRecommendedTopic{
				Id:         taughtTopic.Id,
				Name:       taughtTopic.Name,
				CourseCode: taughtTopic.Week.Course.Course_code,
			})
			totalReturnNum--
		}
	}

	// get topics from attempted topic list if not enough recommended topics
	for i := 0; i < min(totalReturnNum, len(attemptedTopicList.User_topic_relation)); i++ {
		recommendedTopicList = append(recommendedTopicList, StudentRecommendedTopic{
			Id:         attemptedTopicList.User_topic_relation[i].Topic.Id,
			Name:       attemptedTopicList.User_topic_relation[i].Topic.Name,
			CourseCode: attemptedTopicList.User_topic_relation[i].Topic.Week.Course.Course_code,
		})
	}

	return &util.Payload{
		Data: StudentRecommendedTopicListResponse{recommendedTopicList},
	}, nil
}

// TASK-107
func (sc *StudentController) processGetStudentBasicInfoRequest(userId int, semester int) (*util.Payload, error) {
	role := "student"
	response, err := genqlient.GetUserBasicInfo(context.Background(), sc.hasura, &userId, &semester, &role)
	if err != nil {
		return nil, err
	}
	courses := response.Courses
	user := response.User[0]
	return &util.Payload{
		Data: struct {
			Courses []*genqlient.GetUserBasicInfoCoursesCourse `json:"courses"`
			User    *genqlient.GetUserBasicInfoUser            `json:"user"`
		}{
			Courses: courses,
			User:    user,
		},
	}, nil
}

func (sc *StudentController) processGetStudentStatisticsRequest(userId int, semester int) (*util.Payload, error) { //TASK-122
	statisticTotalSolveResponse, err := genqlient.GetStudentStatisticsTotalSolve(context.Background(), sc.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var todayBeginTime, todayEndTime time.Time
	if now.Hour() < 16 {
		todayBeginTime = time.Date(now.Year(), now.Month(), now.Day()-1, 16, 0, 0, 0, now.Location())
		todayEndTime = time.Date(now.Year(), now.Month(), now.Day(), 16, 0, 0, 0, now.Location())
	} else {
		todayBeginTime = time.Date(now.Year(), now.Month(), now.Day(), 16, 0, 0, 0, now.Location())
		todayEndTime = time.Date(now.Year(), now.Month(), now.Day()+1, 16, 0, 0, 0, now.Location())
	}
	// debug
	// todayBegin := todayBeginTime.Format("2006-01-02T15:04:05.000000-07:00")
	// todayEnd := todayEndTime.Format("2006-01-02T15:04:05.000000-07:00")
	// fmt.Print(todayBegin, todayEnd)
	statisticTodaySolveResponse, err := genqlient.GetStudentStatisticsTodaySolve(context.Background(), sc.hasura, &userId, &semester, &todayBeginTime, &todayEndTime)
	if err != nil {
		return nil, err
	}
	// statisticStreakResponse, err := genqlient.GetStudentStatisticsStreak(context.Background(), tc.hasura, &userId, &semester)
	// if err != nil {
	// 	return nil, err
	// }
	totalSolveCount := statisticTotalSolveResponse.User[0].User_exercise_relations_aggregate.Aggregate.Count
	todaySolveCount := statisticTodaySolveResponse.User[0].User_exercise_relations_aggregate.Aggregate.Count
	return &util.Payload{
		Data: &StudentStatisticsResponse{
			totalSolveCount,
			todaySolveCount,
		},
	}, nil
}

func (sc *StudentController) processGetStudentRecommendedExerciseListRequest(userId int, semester int) (*StudentRecommendExerciseList, error) {
	numExercise := 4
	allExercistList, err := genqlient.GetStudentRecommendedExerciseList(context.Background(), sc.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}

	// convert to StudentRecommendExerciseList
	recommendedExerciseList := StudentRecommendExerciseList{Exercises: []StudentRecommendExerciseSummary{}}
	for i, exercise := range allExercistList.User_exercise_relation {
		if i >= numExercise {
			break
		}

		recommendedExerciseList.Exercises = append(recommendedExerciseList.Exercises, StudentRecommendExerciseSummary{
			ExerciseId:        exercise.Exercise.Id,
			CourseId:          exercise.Exercise.Exercise_topic_relations[0].Topic.Week.Course.Id,
			CourseCode:        exercise.Exercise.Exercise_topic_relations[0].Topic.Week.Course.Course_code,
			Title:             exercise.Exercise.Name,
			Topic:             exercise.Exercise.Exercise_topic_relations[0].Topic.Name,
			Difficulty:        *exercise.Exercise.Difficulty,
			LastAttemptedTime: exercise.Updated_at.In(time.FixedZone("UTC+8", 8*60*60)).Format("2006-01-02 15:04:05"),
		})
	}

	return &recommendedExerciseList, nil
}

func (sc *StudentController) processGetStudentAttemptedExerciseListRequest() {
	// TODO: TASK-124
}
