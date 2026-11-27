package response

import "github.com/gin-gonic/gin"

type Envelope struct {
	Data  interface{} `json:"data,omitempty"`
	Meta  interface{} `json:"meta,omitempty"`
	Error *APIError   `json:"error,omitempty"`
}

type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func OK(c *gin.Context, status int, data interface{}, meta interface{}) {
	c.JSON(status, Envelope{Data: data, Meta: meta})
}

func Fail(c *gin.Context, status int, code, message string, details interface{}) {
	c.JSON(status, Envelope{Error: &APIError{Code: code, Message: message, Details: details}})
}
