package dto

type CreateCourseRequest struct {
	Title          string `json:"title"`
	Category       string `json:"category"`
	InstructorName string `json:"instructor_name"`
}

type UpdateCourseRequest struct {
	Title          string `json:"title"`
	Category       string `json:"category"`
	InstructorName string `json:"instructor_name"`
	Status         string `json:"status"`
}

type CourseResponse struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Category       string `json:"category"`
	InstructorName string `json:"instructor_name"`
	Status         string `json:"status"`
}

type CourseWithoutCategory struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	InstructorName string `json:"instructor_name"`
	Status         string `json:"status"`
}

type CoursesByCategoryResponse struct {
	Category string                  `json:"category"`
	Courses  []CourseWithoutCategory `json:"courses"`
}
