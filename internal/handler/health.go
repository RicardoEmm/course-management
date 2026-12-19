package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/RicardoEmm/course-management/internal/dto"
	"github.com/RicardoEmm/course-management/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type Health struct{}

func NewHealth() *Health {
	return &Health{}
}

func (h *Health) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return httpx.JSON(http.StatusOK, dto.HealthResponse{
		Status:    "ok",
		Service:   "course-management",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}), nil
}
