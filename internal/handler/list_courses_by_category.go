package handler

import (
	"context"
	"net/http"

	"github.com/RicardoEmm/course-management/internal/domain"
	"github.com/RicardoEmm/course-management/internal/dto"
	"github.com/RicardoEmm/course-management/internal/httpx"
	"github.com/RicardoEmm/course-management/internal/service"
	"github.com/aws/aws-lambda-go/events"
)

type ListCoursesByCategory struct {
	service *service.CourseService
}

func NewListCoursesByCategory(service *service.CourseService) *ListCoursesByCategory {
	return &ListCoursesByCategory{service: service}
}

func (h *ListCoursesByCategory) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	requestID := req.RequestContext.RequestID

	category := req.PathParameters["category"]

	courses, err := h.service.List(ctx, category)
	if err != nil {
		return mapError(err, requestID), nil
	}

	return httpx.JSON(http.StatusOK, toCoursesByCategory(category, courses)), nil
}

func toCoursesByCategory(category string, courses []domain.Course) dto.CoursesByCategoryResponse {
	response := make([]dto.CourseWithoutCategory, 0, len(courses))

	for _, course := range courses {
		response = append(response, dto.CourseWithoutCategory{
			ID:             course.CourseID,
			Title:          course.Title,
			InstructorName: course.InstructorName,
			Status:         course.Status,
		})
	}

	return dto.CoursesByCategoryResponse{
		Category: category,
		Courses:  response,
	}
}
