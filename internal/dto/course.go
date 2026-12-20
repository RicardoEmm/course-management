package dto

type CreateCourseRequest struct {
	Title          string `json:"title"`
	Category       string `json:"category"`
	InstructorName string `json:"instructor_name"`
}

type CourseResponse struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Category       string `json:"category"`
	InstructorName string `json:"instructor_name"`
	Status         string `json:"status"`
}
