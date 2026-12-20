package handler

import (
	"context"
	"net/http"

	"github.com/RicardoEmm/course-management/internal/dto"
	"github.com/RicardoEmm/course-management/internal/httpx"
	"github.com/RicardoEmm/course-management/internal/service"
	"github.com/aws/aws-lambda-go/events"
)

type GetCourse struct {
	service *service.CourseService
}

func NewGetCourse(service *service.CourseService) *GetCourse {
	return &GetCourse{service: service}
}

func (s *GetCourse) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	requestID := req.RequestContext.RequestID

	id := req.PathParameters["id"]

	course, err := s.service.Get(ctx, id)
	if err != nil {
		return mapError(err, requestID), nil
	}

	return httpx.JSON(http.StatusOK, dto.CourseResponse{
		ID:             course.CourseID,
		Title:          course.Title,
		Category:       course.Category,
		InstructorName: course.InstructorName,
		Status:         course.Status,
	}), nil
}
