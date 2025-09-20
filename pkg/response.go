package pkg

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func JSON(c echo.Context, status int, message string, data interface{}) error {
	return c.JSON(status, Response{
		Status:  http.StatusText(status),
		Message: message,
		Data:    data,
	})
}
