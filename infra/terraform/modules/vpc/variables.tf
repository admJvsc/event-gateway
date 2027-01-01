variable "name_prefix" {
  type        = string
  description = "Prefiks nazwy sieci"
}

variable "cidr_block" {
  type        = string
  default     = "10.20.0.0/16"
  description = "CIDR dla VPC"
}

variable "enable_nat_gateway" {
  type        = bool
  default     = false
  description = "Czy tworzyć NAT Gateway (koszt stały w AWS; w dev można włączyć na czas testów)"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Wspólne tagi zasobów"
}