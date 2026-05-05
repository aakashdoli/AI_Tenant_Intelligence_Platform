output "ecr_backend_url" {
  description = "ECR repository URL for the backend image"
  value       = aws_ecr_repository.backend.repository_url
}

output "ecr_ai_service_url" {
  description = "ECR repository URL for the AI service image"
  value       = aws_ecr_repository.ai_service.repository_url
}

output "rds_endpoint" {
  description = "RDS PostgreSQL endpoint"
  value       = aws_db_instance.postgres.endpoint
}

output "s3_bucket" {
  description = "S3 bucket name for document storage"
  value       = aws_s3_bucket.documents.bucket
}

output "ecs_cluster" {
  description = "ECS cluster name"
  value       = aws_ecs_cluster.main.name
}

output "cognito_user_pool_id" {
  description = "Cognito User Pool ID"
  value       = aws_cognito_user_pool.main.id
}

output "cognito_client_id" {
  description = "Cognito App Client ID (no secret, for API use)"
  value       = aws_cognito_user_pool_client.api_client.id
}

output "cognito_domain" {
  description = "Cognito hosted UI base URL"
  value       = "https://${aws_cognito_user_pool_domain.main.domain}.auth.${var.aws_region}.amazoncognito.com"
}

output "rds_secret_arn" {
  description = "Secrets Manager ARN storing RDS credentials"
  value       = aws_secretsmanager_secret.rds_credentials.arn
}
