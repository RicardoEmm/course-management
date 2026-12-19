locals {
  prefix = "${var.project_name}-${var.environment}"

  lambdas = {
    health = {
      method = "GET",
      path   = "/health"
    }
  }
}
