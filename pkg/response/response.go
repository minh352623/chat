package response

import (
	"time"

	"github.com/gin-gonic/gin"
)

type ResponseData struct {
	Code      int    `json:"code"`
	Timestamp int64  `json:"timestamp"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	Success   bool   `json:"success"`
}

// success response
func SuccessResponse(c *gin.Context, code int, data interface{}) {
	c.JSON(code, ResponseData{
		Code:    code,
		Message: msg[code],
		Data:    data,
		Success: true,
		// get milliseconds
		Timestamp: time.Now().UnixMilli(),
	})
}

// error response
// default message is ""
func ErrorResponse(c *gin.Context, code int, message string) {
	if message == "" {
		message = msg[code]
	}
	c.JSON(code, ResponseData{
		Code:      code,
		Message:   message,
		Data:      nil,
		Success:   false,
		Timestamp: time.Now().Unix(),
	})
}
