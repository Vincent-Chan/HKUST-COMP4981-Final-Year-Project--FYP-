package util

import (
	"github.com/labstack/echo/v4"
)

type Group interface {
	Group(prefix string, middleware ...echo.MiddlewareFunc) (sg *echo.Group)
}

type Payload struct {
	Data interface{} `json:"data"`
}

type TestCase struct {
	Id         int    `json:"id"`
	Input      string `json:"input"`
	Output     string `json:"output"`
	Visibility string `json:"visibility"`
}
