package misc

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (mc *MiscController) HandleIntrospection(c echo.Context) error {
	m, err := mc.buildInfo.MarshalJSON()
	if err != nil {
		c.JSON(http.StatusInternalServerError, struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		}{
			Status:  "error",
			Message: err.Error(),
		})
		return err
	}
	c.JSONBlob(http.StatusOK, m)
	return nil
}
