package service

import (
	"context"

	"github.com/RicardoEmm/course-management/internal/domain"
)

type CourseService struct {
	repo domain.CourseRepository
}

func NewCourseService(repo domain.CourseRepository) *CourseService {
	return &CourseService{repo: repo}
}

type CreateCourseInput struct {
	Title          string
	Category       string
	InstructorName string
}

type UpdateCourseInput struct {
	Title          string
	Category       string
	InstructorName string
	Status         string
}

func (s *CourseService) Create(ctx context.Context, in CreateCourseInput) (string, error) {
	course, err := domain.NewCourse(in.Title, in.Category, in.InstructorName)

	if err != nil {
		return "", err
	}

	result, err := s.repo.Create(ctx, course)
	if err != nil {
		return "", err
	}

	return result.CourseID, nil
}

func (s *CourseService) Get(ctx context.Context, id string) (*domain.Course, error) {
	return s.repo.GetCourse(ctx, id)
}

func (s *CourseService) List(ctx context.Context, category string) ([]domain.Course, error) {
	return s.repo.ListByCategory(ctx, category)
}

func (s *CourseService) Update(ctx context.Context, id string, in UpdateCourseInput) (string, error) {
	course, err := s.Get(ctx, id)

	if err != nil {
		return "", err
	}

	if err := course.Update(in.Title, in.Category, in.InstructorName, in.Status); err != nil {
		return "", err
	}

	result, err := s.repo.Update(ctx, course)
	if err != nil {
		return "", err
	}

	return result.CourseID, nil
}

func (s *CourseService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
