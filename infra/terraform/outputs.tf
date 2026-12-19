output "dynamo_info" {
  description = "Info of DynamoDB"
  value = {
    name = aws_dynamodb_table.courses.name
    arn  = aws_dynamodb_table.courses.arn
  }
}

output "apigw_info" {
  value = {
    name = aws_apigatewayv2_api.courses.name
    url  = aws_apigatewayv2_stage.this.invoke_url
  }
}

output "endpoint_urls" {
  value = [
    for name, route in local.lambdas : {
      name   = name
      method = route.method
      path   = route.path
      url    = "${aws_apigatewayv2_stage.this.invoke_url}${route.path}"
    }
  ]
}
