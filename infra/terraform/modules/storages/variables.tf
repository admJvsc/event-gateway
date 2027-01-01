variable "name_prefix" {
  type        = string
  description = "Prefiks nazwy zasobów (np. event-gateway-dev)"
}

variable "ttl_attribute_name" {
  type        = string
  default     = "expires_at"
  description = "Nazwa atrybutu TTL w tabeli DynamoDB"
}

variable "enable_point_in_time_recovery" {
  type        = bool
  default     = false
  description = "Czy włączyć PITR (w dev zwykle false dla oszczędności)"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Wspólne tagi przypisywane do zasobów"
}