output "repository_name" {
  value       = aws_ecr_repository.app.name
  description = "Nazwa repozytorium ECR"
}

output "repository_url" {
  value       = aws_ecr_repository.app.repository_url
  description = "URL repozytorium ECR do pushowania obrazów"
}

output "repository_arn" {
  value       = aws_ecr_repository.app.arn
  description = "ARN repozytorium ECR"
}