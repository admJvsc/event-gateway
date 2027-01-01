variable "name_prefix" {
  type        = string
  description = "Prefiks nazwy zasobów (np. event-gateway-dev)"
}

variable "max_receive_count" {
  type        = number
  default     = 5
  description = "Liczba prób odczytu przed przeniesieniem wiadomości do DLQ"
}

variable "visibility_timeout_seconds" {
  type        = number
  default     = 30
  description = "Czas widoczności wiadomości dla konsumenta"
}

variable "message_retention_seconds" {
  type        = number
  default     = 345600 # 4 dni
  description = "Czas przechowywania wiadomości w kolejce głównej"
}

variable "dlq_retention_seconds" {
  type        = number
  default     = 1209600 # 14 dni
  description = "Czas przechowywania wiadomości w Dead Letter Queue"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Wspólne tagi przypisywane do zasobów"
}