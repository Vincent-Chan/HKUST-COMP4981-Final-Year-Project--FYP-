package instructor

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

func (ic *InstructorController) RegisterRoutes(group util.Group) {
	ic.Group = group.Group("/instructor")

	ic.Group.GET("", ic.HandleGetInstructorBasicInfoRequest) // TASK-108
}
