package instructor

import (
	"net/http"
	"strconv"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
)

// TASK-108
func (ic *InstructorController) HandleGetInstructorBasicInfoRequest(c echo.Context) error {
	// validation //
	semesterStr := c.QueryParam("semester")
	userIdCookie, err := c.Cookie("user_id")

	if err != nil {
		util.BadRequestErrorHandling(c, err)
		return err
	}

	userId, err := strconv.Atoi(userIdCookie.Value)
	if err != nil {
		util.InputConversionErrorHandling(c, "user id", err)
		return err
	}

	semester, err := strconv.Atoi(semesterStr)
	if err != nil {
		util.InputConversionErrorHandling(c, "semester", err)
		return err
	}

	// verify instructor identity
	if errType, err := util.UserVerification(ic.hasura, userId); err != nil {
		errType(c, err)
		return err
	}

	// handle request //
	basicInfo, err := ic.processGetInstructorBasicInfoRequest(userId, semester)
	if err != nil {
		util.InternalServerErrorHandling(c, err)
		return err
	}
	c.JSON(http.StatusOK, basicInfo)
	return nil
}
