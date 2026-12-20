package dto

type CreateCourseRequest struct {
	Title          string `json:"title"`
	Category       string `json:"category"`
	InstructorName string `json:"instructor_name"`
}
