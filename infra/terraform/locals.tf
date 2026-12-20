locals {
  prefix = "${var.project_name}-${var.environment}"

  table_environment = {
    TABLE_NAME = aws_dynamodb_table.courses.name
  }

  lambdas = {
    health = {
      method = "GET",
      path   = "/health"
    },
    create-course = {
      method      = "POST"
      path        = "/"
      environment = local.table_environment
    }
  }
}
