output "queue_url" {
  value       = aws_sqs_queue.events.url
  description = "URL głównej kolejki zdarzeń"
}

output "queue_arn" {
  value       = aws_sqs_queue.events.arn
  description = "ARN głównej kolejki zdarzeń (do polityki IAM task_role)"
}

output "dlq_url" {
  value       = aws_sqs_queue.dlq.url
  description = "URL Dead Letter Queue"
}

output "dlq_arn" {
  value       = aws_sqs_queue.dlq.arn
  description = "ARN Dead Letter Queue"
}