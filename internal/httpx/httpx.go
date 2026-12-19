package httpx

import (
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

type errorBody struct {
	Code      string
	Message   string
	RequestID string
}

func JSON(status int, payload any) events.APIGatewayV2HTTPResponse {
	body, _ := json.Marshal(payload)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Contenty-Type": "application/json",
		},
		Body: string(body),
	}
}

func Error(status int, code, message, requestID string) events.APIGatewayV2HTTPResponse {
	return JSON(status, errorBody{
		Code:      code,
		Message:   message,
		RequestID: requestID,
	})
}
