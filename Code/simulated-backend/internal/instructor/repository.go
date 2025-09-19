package instructor

import (
	"context"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/genqlient"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
)

// TASK-108
func (ic *InstructorController) processGetInstructorBasicInfoRequest(userId int, semester int) (*util.Payload, error) {
	role := "instructor"
	response, err := genqlient.GetUserBasicInfo(context.Background(), ic.hasura, &userId, &semester, &role)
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
