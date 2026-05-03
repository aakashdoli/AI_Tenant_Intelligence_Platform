variable "aws_region" {
  description = "AWS region to deploy resources"
  type        = string
  default     = "eu-north-1"
}

variable "db_password" {
  description = "Password for the RDS PostgreSQL instance"
  type        = string
  sensitive   = true
}

variable "jwt_secret" {
  description = "JWT secret key for the backend service"
  type        = string
  sensitive   = true
}

variable "openai_api_key" {
  description = "OpenAI API key for the AI service"
  type        = string
  sensitive   = true
}

variable "qdrant_url" {
  description = "URL of the Qdrant Cloud instance"
  type        = string
}

variable "redis_url" {
  description = "Redis connection URL"
  type        = string
}

variable "backend_image" {
  description = "Docker image URI for the backend service (ECR)"
  type        = string
  default     = ""
}

variable "ai_service_image" {
  description = "Docker image URI for the AI service (ECR)"
  type        = string
  default     = ""
}
