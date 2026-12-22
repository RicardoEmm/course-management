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
      path        = "/courses"
      environment = local.table_environment
    },
    delete-course = {
      method      = "DELETE",
      path        = "/courses/{id}"
      environment = local.table_environment
    },
    get-course = {
      method      = "GET",
      path        = "/courses/{id}"
      environment = local.table_environment
    },
    list-courses-by-category = {
      method      = "GET",
      path        = "/courses/category/{category}"
      environment = local.table_environment
    },
    update-course = {
      method      = "PUT",
      path        = "/courses/{id}"
      environment = local.table_environment
    }
  }
}
