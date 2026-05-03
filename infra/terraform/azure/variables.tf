variable "location" {
  description = "Azure region for all resources. Defaults to North Europe (Stockholm-adjacent)."
  type        = string
  default     = "northeurope"
}

variable "db_admin_username" {
  description = "Administrator login name for the PostgreSQL Flexible Server."
  type        = string
  default     = "tenantiqadmin"
}

variable "db_admin_password" {
  description = "Administrator password for the PostgreSQL Flexible Server. Must be at least 8 characters and contain uppercase, lowercase, digit, and special characters."
  type        = string
  sensitive   = true
}

variable "jwt_secret" {
  description = "JWT signing secret used by the backend service. Use a long, random, high-entropy string."
  type        = string
  sensitive   = true
}

variable "openai_api_key" {
  description = "OpenAI API key injected into the AI service container."
  type        = string
  sensitive   = true
}

variable "qdrant_url" {
  description = "URL of the Qdrant Cloud cluster (e.g. https://<cluster-id>.us-east4-0.gcp.cloud.qdrant.io)."
  type        = string
}

variable "backend_image" {
  description = "Fully-qualified ACR image URI for the backend service, including tag (e.g. tenantiqregistry.azurecr.io/backend:abc1234)."
  type        = string
  default     = ""
}

variable "ai_service_image" {
  description = "Fully-qualified ACR image URI for the AI service, including tag (e.g. tenantiqregistry.azurecr.io/ai-service:abc1234)."
  type        = string
  default     = ""
}
