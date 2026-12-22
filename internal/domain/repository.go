package domain

import "context"

type CourseRepository interface {
	Create(ctx context.Context, course *Course) (*Course, error)
	GetCourse(ctx context.Context, id string) (*Course, error)
	ListByCategory(ctx context.Context, category string) ([]Course, error)
	Update(ctx context.Context, course *Course) (*Course, error)
	Delete(ctx context.Context, id string) error
}
