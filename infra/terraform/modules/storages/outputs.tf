output "table_name" {
  value       = aws_dynamodb_table.idempotency.name
  description = "Nazwa tabeli DynamoDB do idempotencji"
}

output "table_arn" {
  value       = aws_dynamodb_table.idempotency.arn
  description = "ARN tabeli DynamoDB (do polityki IAM task_role)"
}