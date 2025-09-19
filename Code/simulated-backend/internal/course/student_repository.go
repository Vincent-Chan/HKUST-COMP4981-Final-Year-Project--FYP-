package course

import (
	"context"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
)

func (sc *StudentCourseController) processGetStudentCourseListRequest(userId int, semester int) (*util.Payload, error) {
	response, err := genqlient.GetStudentCourseList(context.Background(), sc.hasura, &userId, &semester)
	if err != nil {
		return nil, err
	}
	return &util.Payload{
		Data: response,
	}, nil
}
func (sc *StudentCourseController) processGetStudentCourseWeeklyScheduleRequest(courseId int) (*util.Payload, error) {
	response, err := genqlient.GetStudentWeeklySchedule(context.Background(), sc.hasura, &courseId)
	if err != nil {
		return nil, err
	}
	summary := response.Summary[0]
	schedules := response.Schedules
	return &util.Payload{
		Data: struct {
			Summary   *genqlient.GetStudentWeeklyScheduleSummaryCourse   `json:"summary"`
			Schedules []*genqlient.GetStudentWeeklyScheduleSchedulesWeek `json:"schedules"`
		}{
			Summary:   summary,
			Schedules: schedules,
		},
	}, nil
}
