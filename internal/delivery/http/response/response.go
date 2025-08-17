package response

import (
	"github.com/gin-gonic/gin"
)

type SuccessResponse struct {
	Status int         `json:"status"`
	Data   interface{} `json:"data"`
}

type ErrorResponse struct {
	Status      int                    `json:"status"`
	Data        interface{}            `json:"data"`
	UserMessage UserMessage            `json:"user_message"`
	Validation  map[string]interface{} `json:"validation,omitempty"`
}

type UserMessage struct {
	Title   string `json:"title"`
	Message string `json:"message"`
}

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, SuccessResponse{
		Status: status,
		Data:   data,
	})
}

func Error(c *gin.Context, status int, title, message string, validation ...map[string]interface{}) {
	errorResponse := ErrorResponse{
		Status: status,
		Data:   nil,
		UserMessage: UserMessage{
			Title:   title,
			Message: message,
		},
	}

	if len(validation) > 0 {
		errorResponse.Validation = validation[0]
	}

	c.JSON(status, errorResponse)
}