package util

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

func BadRequestErrorHandling(c echo.Context, err error) {
	c.JSON(http.StatusBadRequest, struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "error",
		Message: err.Error(),
	})
}

func InternalServerErrorHandling(c echo.Context, err error) {
	c.JSON(http.StatusInternalServerError, struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "error",
		Message: err.Error(),
	})
}

func InputConversionErrorHandling(c echo.Context, field string, err error) {
	BadRequestErrorHandling(c, fmt.Errorf("invalid %s conversion: %s", field, err.Error()))
}
