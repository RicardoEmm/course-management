variable "aws_region" {
  type = string
}

variable "project_name" {
  type    = string
  default = "course-management"
}

variable "environment" {
  type = string
}

variable "role_arn" {
  type = string
}

variable "lambda_runtime" {
  type    = string
  default = "provided.al2023"
}

variable "lambda_architecture" {
  type    = string
  default = "arm64"
}

variable "lambda_handler" {
  type    = string
  default = "boostrap"
}

variable "lambda_memory_mb" {
  type    = number
  default = 128
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 10
}
