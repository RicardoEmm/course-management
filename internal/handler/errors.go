package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/RicardoEmm/course-management/internal/domain"
	"github.com/RicardoEmm/course-management/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

func mapError(err error, requestID string) events.APIGatewayV2HTTPResponse {
	switch {
	case errors.Is(err, domain.ErrInvalidCourse):
		return httpx.Error(http.StatusBadRequest, "INVALID_COURSE", err.Error(), requestID)

	case errors.Is(err, domain.ErrCourseNotFound):
		return httpx.Error(http.StatusNotFound, "COURSE_NOT_FOUND", "Course not found", requestID)

	case errors.Is(err, domain.ErrCourseAlreadyExists):
		return httpx.Error(http.StatusConflict, "COURSE_ALREADY_EXISTS", "Course already exists", requestID)

	default:
		slog.Error("unhandled error", "request_id", requestID, "error", err)
		return httpx.Error(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", requestID)
	}
}
