package common

import (
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func NewAPIResponse(statusCode int, body interface{}) events.APIGatewayProxyResponse {
	var bodyStr string
	if body != nil {
		if str, ok := body.(string); ok {
			bodyStr = str
		} else {
			bodyBytes, _ := json.Marshal(body)
			bodyStr = string(bodyBytes)
		}
	}

	return events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Body:       bodyStr,
		Headers: map[string]string{
			"Content-Type":                 "application/json",
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
			"Access-Control-Allow-Headers": "Content-Type, Authorization, X-Request-Id",
		},
	}
}

func NewErrorResponse(statusCode int, error string, message ...string) events.APIGatewayProxyResponse {
	errorResp := ErrorResponse{Error: error}
	if len(message) > 0 {
		errorResp.Message = message[0]
	}
	return NewAPIResponse(statusCode, errorResp)
}

func NewSuccessResponse(body interface{}) events.APIGatewayProxyResponse {
	return NewAPIResponse(200, body)
}

func NewCreatedResponse(body interface{}) events.APIGatewayProxyResponse {
	return NewAPIResponse(201, body)
}

func NewNotFoundResponse(message string) events.APIGatewayProxyResponse {
	return NewErrorResponse(404, "Not Found", message)
}

func NewBadRequestResponse(message string) events.APIGatewayProxyResponse {
	return NewErrorResponse(400, "Bad Request", message)
}

func NewInternalServerErrorResponse(message string) events.APIGatewayProxyResponse {
	return NewErrorResponse(500, "Internal Server Error", message)
}
