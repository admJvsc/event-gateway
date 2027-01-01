variable "name_prefix" {
  type        = string
  description = "Prefiks nazwy repozytorium ECR"
}

variable "keep_last_images" {
  type        = number
  default     = 10
  description = "Liczba ostatnich obrazów zachowywanych przez lifecycle policy"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Wspólne tagi zasobów"
}