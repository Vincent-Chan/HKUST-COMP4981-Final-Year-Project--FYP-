package util

import (
	"context"
	"fmt"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/Khan/genqlient/graphql"
	"github.com/labstack/echo/v4"
)

func UserVerification(hasura graphql.Client, userId int) (func(echo.Context, error), error) {
	userInfo, err := genqlient.UserVerification(context.Background(), hasura, &userId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	// check if the user exist
	isValidated := len(userInfo.User) > 0 && userInfo.User[0].Name != ""
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("invalid user id: %d", userId)
	}

	return nil, nil
}

func CourseVerification(hasura graphql.Client, courseId int) (func(echo.Context, error), error) {
	courseInfo, err := genqlient.CourseVerification(context.Background(), hasura, &courseId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	// check if the course exist
	isValidated := len(courseInfo.Course) > 0 && courseInfo.Course[0].Name != ""
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("invalid course id: %d", courseId)
	}

	return nil, nil
}

// verify if the exercise exist
func ExerciseVerification(hasura graphql.Client, exerciseId int) (func(echo.Context, error), error) {
	exerciseInfo, err := genqlient.ExerciseVerification(context.Background(), hasura, &exerciseId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	isValidated := len(exerciseInfo.Exercise) > 0 && exerciseInfo.Exercise[0].Name != ""
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("invalid exercise id: %d", exerciseId)
	}

	return nil, nil
}

// verify if the submission exist
func SubmissionVerification(hasura graphql.Client, submissionId int) (func(echo.Context, error), error) {
	submissionInfo, err := genqlient.SubmissionVerification(context.Background(), hasura, &submissionId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	isValidated := len(submissionInfo.Submission) > 0
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("invalid submission id: %d", submissionId)
	}

	return nil, nil
}

func IssueVerification(hasura graphql.Client, issueId int) (func(echo.Context, error), error) {
	issueInfo, err := genqlient.IssueVerification(context.Background(), hasura, &issueId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	isValidated := len(issueInfo.Issue) > 0
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("invalid issue id: %d", issueId)
	}

	return nil, nil
}

// to verify the student (instructor) is studying (teaching) the course he/she is requesting for access
func UserAuthentication(hasura graphql.Client, userId, courseId int, role string) (func(echo.Context, error), error) {
	relation, err := genqlient.UserAuthentication(context.Background(), hasura, &userId, &courseId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	// check if the role match
	isAuthenticated := len(relation.Role) > 0 && relation.Role[0].Role == role
	if !isAuthenticated {
		return BadRequestErrorHandling, fmt.Errorf("authorization Failed. You are not a %s of the course.", role)
	}

	return nil, nil
}

func CourseExerciseVerification(hasura graphql.Client, courseId, exerciseId int) (func(echo.Context, error), error) {
	relation, err := genqlient.CourseExerciseVerification(context.Background(), hasura, &courseId, &exerciseId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	isValidated := len(relation.Course) > 0
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("Verification Failed. This course does not contain this exercise.")
	}
	return nil, nil
}

func ExerciseSubmissionVerification(hasura graphql.Client, exerciseId, submissionId int) (func(echo.Context, error), error) {
	relation, err := genqlient.ExerciseSubmissionVerification(context.Background(), hasura, &exerciseId, &submissionId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	isValidated := len(relation.Exercise) > 0
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("Verification Failed. This exercise does not contain this submission.")
	}
	return nil, nil
}

func ExerciseIssueVerification(hasura graphql.Client, exerciseId, issueId int) (func(echo.Context, error), error) {
	relation, err := genqlient.ExerciseIssueVerification(context.Background(), hasura, &exerciseId, &issueId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	isValidated := len(relation.Issue) > 0
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("Verification Failed. This exercise does not contain this issue.")
	}
	return nil, nil
}

// to verify all the provided topic id is linked to the provided course id, i.e. all the topics are included in the course
func TopicAuthentication(hasura graphql.Client, courseId int, topicsIdxArr []int) (func(echo.Context, error), error) {
	existTopicIdxObj, err := genqlient.TopicVerification(context.Background(), hasura, &courseId)
	if err != nil {
		return InternalServerErrorHandling, err
	}

	// flatten realTopicIdxAObj to []int
	var realTopicIdxArr []int
	for _, week := range existTopicIdxObj.Course[0].Weeks {
		for _, topic := range week.Topics {
			realTopicIdxArr = append(realTopicIdxArr, topic.Id)
		}
	}

	// check if every topic id exist and is related to the course
	diff := SetDifference(topicsIdxArr, realTopicIdxArr)
	if len(diff) > 0 {
		return BadRequestErrorHandling, fmt.Errorf("invalid topic id: %v", diff)
	}

	return nil, nil
}

func PublishedExerciseVerification(hasura graphql.Client, exerciseId int) (func(echo.Context, error), error) {
	exerciseInfo, err := genqlient.ExerciseVerification(context.Background(), hasura, &exerciseId)
	if err != nil {
		return InternalServerErrorHandling, err
	}
	isValidated := len(exerciseInfo.Exercise) > 0 && exerciseInfo.Exercise[0].Status == "published"
	if !isValidated {
		return BadRequestErrorHandling, fmt.Errorf("exercise not published, exercise id: %d", exerciseId)
	}

	return nil, nil
}
