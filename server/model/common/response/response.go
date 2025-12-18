package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response defines the structure of a JSON response.
type Response struct {
	Code int         `json:"code"` // Response status code
	Data interface{} `json:"data"` // Response data
	Msg  string      `json:"msg"`  // Response message
}

// Constants for response status codes.
const (
	ERROR   = 7 // Error status code
	SUCCESS = 0 // Success status code
)

// Result creates a JSON response with the given parameters.
func Result(code int, data interface{}, msg string, c *gin.Context) {
	// Record the start time (not present in the original code, added for clarity)
	c.JSON(http.StatusOK, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

// Ok creates a success response with an empty data object and a default success message.
func Ok(c *gin.Context) {
	Result(SUCCESS, map[string]interface{}{}, "Operation successful", c)
}

// OkWithMessage creates a success response with an empty data object and a custom message.
func OkWithMessage(message string, c *gin.Context) {
	Result(SUCCESS, map[string]interface{}{}, message, c)
}

// OkWithData creates a success response with the given data and a default success message.
func OkWithData(data interface{}, c *gin.Context) {
	Result(SUCCESS, data, "Query successful", c)
}

// OkWithDetailed creates a success response with the given data and a custom message.
func OkWithDetailed(data interface{}, message string, c *gin.Context) {
	Result(SUCCESS, data, message, c)
}

// Fail creates a failure response with an empty data object and a default failure message.
func Fail(c *gin.Context) {
	Result(ERROR, map[string]interface{}{}, "Operation failed", c)
}

// FailWithMessage creates a failure response with an empty data object and a custom message.
func FailWithMessage(message string, c *gin.Context) {
	Result(ERROR, map[string]interface{}{}, message, c)
}

// FailWithDetailed creates a failure response with the given data and a custom message.
func FailWithDetailed(data interface{}, message string, c *gin.Context) {
	Result(ERROR, data, message, c)
}
