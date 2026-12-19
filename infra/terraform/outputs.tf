output "dynamo_info" {
  description = "Info of DynamoDB"
  value = {
    name = aws_dynamodb_table.courses.name
    arn  = aws_dynamodb_table.courses.arn
  }
}
