package main

import (
	"github.com/RicardoEmm/course-management/internal/handler"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	h := handler.NewHealth()

	lambda.Start(h.Handle)
}
