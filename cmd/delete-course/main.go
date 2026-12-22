package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/RicardoEmm/course-management/internal/handler"
	"github.com/RicardoEmm/course-management/internal/repository/dynamodb"
	"github.com/RicardoEmm/course-management/internal/service"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	ctx := context.Background()

	tableName := os.Getenv("TABLE_NAME is required")
	if tableName == "" {
		slog.Error("TABLE_NAME is required")
		os.Exit(1)
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		slog.Error("failed to load aws config", "error", err)
		os.Exit(1)
	}

	client := awsdynamodb.NewFromConfig(cfg)

	r := dynamodb.NewCourseRepository(client, tableName)
	s := service.NewCourseService(r)
	h := handler.NewDeleteCourse(s)

	lambda.Start(h.Handle)
}
