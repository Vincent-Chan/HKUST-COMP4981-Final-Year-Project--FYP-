package course

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
)

func (ic *InstructorCourseController) processGetInstructorCourseInformationRequest(userId int, courseId int, semester int) (*util.Payload, error) {
	// retrieve information
	instructorCourseInformationResponse, err := genqlient.GetInstructorCourseInformation(context.Background(), ic.hasura, &userId, &courseId, &semester)
	if err != nil {
		return nil, err
	}

	// gather values
	// studentList := instructorCourseInformationResponse.User[0].User_course_relations[0].Course.Student_list
	courseName := instructorCourseInformationResponse.User[0].User_course_relations[0].Course.Name
	courseCode := instructorCourseInformationResponse.User[0].User_course_relations[0].Course.Course_code
	scheduleList := instructorCourseInformationResponse.User[0].User_course_relations[0].Course.Weeks
	// issueCount := instructorCourseInformationResponse.Issue_count.Aggregate.Count
	// reviewExerciseCount := instructorCourseInformationResponse.Review_exercise_count.Aggregate.Count
	// unpublishedExerciseCount := instructorCourseInformationResponse.Unpublished_exercise_count.Aggregate.Count

	// extract values
	// // student
	// var students []StudentInfo
	// for _, student := range studentList {
	// 	var majors []string
	// 	for _, major := range student.User.User_major_relations {
	// 		majors = append(majors, major.Major.Name)
	// 	}
	// 	students = append(students, StudentInfo{
	// 		Id:    student.User.Id,
	// 		Email: student.User.Email,
	// 		Name:  student.User.Name,
	// 		Major: majors,
	// 	})
	// }
	// week schedule
	schedules := []WeekScheduleSummaryInstructor{}
	for _, weekSchedule := range scheduleList {
		topics := []WeekTopicSummaryInstructor{}
		for _, topic := range weekSchedule.Topics {
			draftExerciseCount := topic.Draft_exercise_count.Aggregate.Count
			publishedExerciseCount := topic.Published_exercise_count.Aggregate.Count
			passedSubmissionCount := 0
			totalSubmissionCount := 0
			for _, exercise := range topic.Exercise_topic_relations {
				passedSubmissionCount += exercise.Exercise.Passed_submission_count.Aggregate.Count
				totalSubmissionCount += exercise.Exercise.Total_submission_count.Aggregate.Count
			}
			var passRate *float64
			if totalSubmissionCount != 0 {
				pR := math.Round((float64(passedSubmissionCount)/float64(totalSubmissionCount))*1000) / 10
				passRate = &pR
			}
			topics = append(topics, WeekTopicSummaryInstructor{
				Id:                     topic.Id,
				Name:                   topic.Name,
				DraftExerciseCount:     draftExerciseCount,
				PublishedExerciseCount: publishedExerciseCount,
				PassRate:               passRate,
			})
		}

		schedules = append(schedules, WeekScheduleSummaryInstructor{
			Weekno: weekSchedule.Week_no,
			Topics: topics,
		})
	}

	// // course statistics
	// statistics := CourseStatistics{
	// 	IssueCount:               issueCount,
	// 	ReviewExerciseCount:      reviewExerciseCount,
	// 	UnpublishedExerciseCount: unpublishedExerciseCount,
	// }

	return &util.Payload{
		Data: InstructorCourseInformation{
			// Students:   students,
			Schedules: schedules,
			// Statistics: statistics,
			Summary: CourseSummary{
				Id:         courseId,
				Name:       courseName,
				CourseCode: courseCode,
			},
		},
	}, nil
}

func (ic *InstructorCourseController) processPostInstructorModifyWeeklyScheduleRequest(courseId int, semester int, ModifyWeeklySchedule ModifyWeeklyScheduleData) error {
	// get course code
	courseCodeResponse, err := genqlient.GetCourseCode(context.Background(), ic.hasura, &courseId)
	if err != nil {
		return err
	}

	/* remove deleted topics, associated exercises, submissions, reported issues */
	for _, topic := range ModifyWeeklySchedule.DeleteTopics {
		// get the list of exercise id related to the topic
		exerciseIdResponse, err := genqlient.GetDeleteExerciseId(context.Background(), ic.hasura, &topic.Id)
		if err != nil {
			return err
		}
		// TODO: test deleting a topic without any exercise
		// remove exercise from hasura and minio
		for _, exerciseId := range exerciseIdResponse.Exercise {
			// remove from hasura
			deleteExerciseResponse, err := genqlient.DeleteExercise(context.Background(), ic.hasura, &exerciseId.Id)
			if err != nil {
				return err
			}

			// remove exercise related content from minio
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

			// remove related submissions from minio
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

			// remove related reported issues from minio
			for _, issueId := range deleteExerciseResponse.Delete_issue.Returning {
				err = ic.minio.RemoveObject("exercise", fmt.Sprintf("semester/%d/course/%s/exercise/%d/issue/%d/issue.json", semester, courseCodeResponse.Course[0].Course_code, exerciseId, issueId.Id))
				if err != nil {
					return err
				}
			}
		}

		// remove the topic from hasura
		_, err = genqlient.DeleteCourseTopic(context.Background(), ic.hasura, &topic.Id)
		if err != nil {
			return err
		}
	}

	/* add new topics or modify existing topics */
	// get existing weeks of the course
	weeks, err := genqlient.GetCourseWeek(context.Background(), ic.hasura, &courseId)
	if err != nil {
		return err
	}

	var existingWeeks []int
	var existingWeeksIdMap = make(map[int]int)
	for _, week := range weeks.Week {
		existingWeeks = append(existingWeeks, week.Week_no)
		existingWeeksIdMap[week.Week_no] = week.Id
	}

	// add new topic into the schedule/update existing topic
	for _, weekSchedule := range ModifyWeeklySchedule.NewWeeklySchedule {
		week_no := weekSchedule.Weekno
		// first create the week if it does not exist
		if !slices.Contains(existingWeeks, week_no) {
			week_id, err := genqlient.InsertCourseWeek(context.Background(), ic.hasura, &courseId, &week_no)
			if err != nil {
				return err
			}
			existingWeeks = append(existingWeeks, week_no)
			existingWeeksIdMap[week_no] = week_id.Insert_week.Returning[0].Id
		}

		// then add/update the topics
		for idx, topic := range weekSchedule.Topics {
			order := idx + 1
			weekId := existingWeeksIdMap[week_no]
			if topic.Id == -1 { // add new topic
				_, err := genqlient.InsertCourseTopic(context.Background(), ic.hasura, &topic.Name, &weekId, &order)
				if err != nil {
					return err
				}
			} else { // update existing topic

				_, err := genqlient.UpdateCourseTopic(context.Background(), ic.hasura, &topic.Id, &topic.Name, &weekId, &order)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (ic *InstructorCourseController) processGetInstructorCourseStudentListRequest(courseId int, page int) (*StudentList, error) {
	studentPerPage := 10
	pageIdx := page - 1

	studentListResponse, err := genqlient.GetInstructorCourseStudentList(context.Background(), ic.hasura, &courseId)
	if err != nil {
		return nil, err
	}

	// convert to CourseStudentList
	studentList := StudentList{Students: []StudentInfoSummary{}, NumPages: 0}
	for _, student := range studentListResponse.User {
		var majors []string
		for _, major := range student.User_major_relations {
			majors = append(majors, major.Major_name)
		}

		studentList.Students = append(studentList.Students, StudentInfoSummary{
			Id:    student.Id,
			Email: student.Email,
			Name:  student.Name,
			Major: majors,
		})
	}

	// pagination
	studentList.NumPages = int(math.Ceil(float64(len(studentList.Students)) / float64(studentPerPage)))
	studentList.Students = studentList.Students[min(pageIdx*studentPerPage, len(studentList.Students)):min((pageIdx+1)*studentPerPage, len(studentList.Students))]

	return &studentList, nil
}

func (ic *InstructorCourseController) processGetInstructorCourseListRequest(userId int, semester int) (*genqlient.GetInstructorCourseListResponse, error) {
	return genqlient.GetInstructorCourseList(context.Background(), ic.hasura, &userId, &semester)
}

func (ic *InstructorCourseController) processGetCoursesReviewExerciseCountRequest(userId int, semester int) ([]int, error) {
	coursesReviewExerciseCounHasura, err := genqlient.GetCoursesReviewExerciseCount(context.Background(), ic.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}

	var coursesReviewExerciseCount []int

	for _, course := range coursesReviewExerciseCounHasura.Course {
		var count int
		for _, week := range course.Weeks {
			for _, topic := range week.Topics {
				count += topic.Exercise_topic_relations_aggregate.Aggregate.Count
			}
		}
		coursesReviewExerciseCount = append(coursesReviewExerciseCount, count)
	}

	return coursesReviewExerciseCount, nil
}

func (ic *InstructorCourseController) processGetCoursesUnpublishedExerciseCountRequest(userId int, semester int) ([]int, error) {
	coursesUnpublishedExerciseCountHasura, err := genqlient.GetCoursesUnpublishedExerciseCount(context.Background(), ic.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}

	var coursesUnpublishedExerciseCount []int

	for _, course := range coursesUnpublishedExerciseCountHasura.Course {
		var count int
		for _, week := range course.Weeks {
			for _, topic := range week.Topics {
				count += topic.Exercise_topic_relations_aggregate.Aggregate.Count
			}
		}
		coursesUnpublishedExerciseCount = append(coursesUnpublishedExerciseCount, count)
	}

	return coursesUnpublishedExerciseCount, nil
}

func (ic *InstructorCourseController) processGetCourseIssueCount(userId int, semester int) ([]int, error) {
	coursesIssueCountHasura, err := genqlient.GetCoursesIssueCount(context.Background(), ic.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}

	var coursesIssueCount []int

	for _, course := range coursesIssueCountHasura.Course {
		var count int
		for _, week := range course.Weeks {
			for _, topic := range week.Topics {
				for _, exerciseTopicRelation := range topic.Exercise_topic_relations {
					count += exerciseTopicRelation.Exercise.Issues_aggregate.Aggregate.Count
				}
			}
		}
		coursesIssueCount = append(coursesIssueCount, count)
	}

	return coursesIssueCount, nil
}

func (ic *InstructorCourseController) processExerciseGenerateRound1Request(requestData []ExerciseGenerationRound1RequestTask, courseId int, semester int) error {
	for _, request := range requestData {
		// extract target topic's info
		topicIndexInfo, err := genqlient.GetTargetTopicInfo(context.Background(), ic.hasura, &request.TopicId)
		if err != nil {
			return err
		}

		if len(topicIndexInfo.Topic) == 0 {
			return fmt.Errorf("invalid topic id: %d", request.TopicId)
		}

		// get allowed topic list
		var allowedTopicList []string
		allowedTopicResponse, err := genqlient.GetAllowedTopicList(context.Background(), ic.hasura, &topicIndexInfo.Topic[0].Week.Id, &topicIndexInfo.Topic[0].Week.Course_id, &topicIndexInfo.Topic[0].Order)

		for _, topic := range allowedTopicResponse.Topic {
			allowedTopicList = append(allowedTopicList, topic.Name)
		}

		allowedTopicStr := strings.Join(allowedTopicList, ", ")

		// add to the generation queue
		task := client.FirstRoundGenerationTask{
			Difficulty:    request.Difficulty,
			TargetTopic:   topicIndexInfo.Topic[0].Name,
			AllowedTopics: allowedTopicStr,
			CourseId:      courseId,
			TopicId:       request.TopicId,
			Semester:      semester,
		}

		for range request.Amount {
			ic.ai.FirstRoundGenerationEnqueue(task)
		}
	}

	return nil
}

func (ic *InstructorCourseController) processExerciseGenerateRound2Request(requestData ExerciseGenerationRound2RequestData, courseId int, semester int, userId int) error {
	// get topic id of the exercise
	topicIdResponse, err := genqlient.GetExerciseTopicId(context.Background(), ic.hasura, &requestData.ExerciseId)
	if err != nil {
		return err
	}
	topicId := topicIdResponse.Exercise[0].Exercise_topic_relations[0].Topic_id

	// extract target topic's info
	topicIndexInfo, err := genqlient.GetTargetTopicInfo(context.Background(), ic.hasura, &topicId)
	if err != nil {
		return err
	}

	if len(topicIndexInfo.Topic) == 0 {
		return fmt.Errorf("invalid topic id: %d", topicId)
	}

	// get allowed topic list
	var allowedTopicList []string
	allowedTopicResponse, err := genqlient.GetAllowedTopicList(context.Background(), ic.hasura, &topicIndexInfo.Topic[0].Week.Id, &topicIndexInfo.Topic[0].Week.Course_id, &topicIndexInfo.Topic[0].Order)

	for _, topic := range allowedTopicResponse.Topic {
		allowedTopicList = append(allowedTopicList, topic.Name)
	}

	allowedTopicStr := strings.Join(allowedTopicList, ", ")

	task := client.SecondRoundGenerationTask{
		UserId:        userId,
		CourseId:      courseId,
		ExerciseId:    requestData.ExerciseId,
		Semester:      semester,
		TargetTopic:   topicIndexInfo.Topic[0].Name,
		AllowedTopics: allowedTopicStr,
	}

	// add to the generation queue
	ic.ai.SecondRoundGenerationEnqueue(task)

	return nil
}
