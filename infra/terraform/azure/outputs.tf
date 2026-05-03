output "acr_login_server" {
  description = "Login server hostname of the Azure Container Registry."
  value       = azurerm_container_registry.main.login_server
}

output "backend_url" {
  description = "Public HTTPS URL of the backend Container App."
  value       = "https://${azurerm_container_app.backend.ingress[0].fqdn}"
}

output "ai_service_url" {
  description = "Public HTTPS URL of the AI service Container App."
  value       = "https://${azurerm_container_app.ai_service.ingress[0].fqdn}"
}

output "postgres_fqdn" {
  description = "Fully-qualified domain name of the PostgreSQL Flexible Server."
  value       = azurerm_postgresql_flexible_server.main.fqdn
}

output "storage_account_name" {
  description = "Name of the Azure Storage Account used for document blobs."
  value       = azurerm_storage_account.main.name
}

output "redis_hostname" {
  description = "Hostname of the Azure Cache for Redis instance."
  value       = azurerm_redis_cache.main.hostname
}

output "log_analytics_workspace_id" {
  description = "Resource ID of the Log Analytics Workspace."
  value       = azurerm_log_analytics_workspace.main.id
}

output "application_insights_connection_string" {
  description = "Application Insights connection string for SDK instrumentation."
  value       = azurerm_application_insights.main.connection_string
  sensitive   = true
}

output "application_insights_instrumentation_key" {
  description = "Application Insights instrumentation key (legacy SDK compatibility)."
  value       = azurerm_application_insights.main.instrumentation_key
  sensitive   = true
}
