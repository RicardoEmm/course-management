package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/RicardoEmm/course-management/internal/dto"
	"github.com/RicardoEmm/course-management/internal/httpx"
	"github.com/RicardoEmm/course-management/internal/service"
	"github.com/aws/aws-lambda-go/events"
)

type UpdateCourse struct {
	service *service.CourseService
}

func NewUpdateCourse(servcice *service.CourseService) *UpdateCourse {
	return &UpdateCourse{service: servcice}
}

func (h *UpdateCourse) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	requestID := req.RequestContext.RequestID

	id := req.PathParameters["id"]
	body := req.Body
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return httpx.Error(
				http.StatusBadRequest,
				"INVALID_JSON",
				"Invalid JSON",
				requestID,
			), nil
		}
		body = string(decoded)
	}

	var in dto.UpdateCourseRequest
	if err := json.Unmarshal([]byte(body), &in); err != nil {
		if err != nil {
			return httpx.Error(
				http.StatusBadRequest,
				"INVALID_JSON",
				"Invalid JSON",
				requestID,
			), nil
		}
	}

	input := service.UpdateCourseInput{
		Title:          in.Title,
		Category:       in.Category,
		InstructorName: in.InstructorName,
		Status:         in.Status,
	}

	id, err := h.service.Update(ctx, id, input)
	if err != nil {
		return mapError(err, requestID), nil
	}

	return httpx.JSON(http.StatusOK, id), nil
}
