package handler

import (
	"context"
	"net/http"

	"github.com/RicardoEmm/course-management/internal/httpx"
	"github.com/RicardoEmm/course-management/internal/service"
	"github.com/aws/aws-lambda-go/events"
)

type DeleteCourse struct {
	service *service.CourseService
}

func NewDeleteCourse(service *service.CourseService) *DeleteCourse {
	return &DeleteCourse{service: service}
}

func (h *DeleteCourse) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	requestID := req.RequestContext.RequestID

	id := req.PathParameters["id"]

	if err := h.service.Delete(ctx, id); err != nil {
		return mapError(err, requestID), nil
	}

	return httpx.JSON(http.StatusOK, "course was deleted successfully"), nil
}
