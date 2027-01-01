variable "aws_region" {
  type    = string
  default = "eu-central-1"
}

variable "project_name" {
  type    = string
  default = "event-gateway"
}

variable "env" {
  type    = string
  default = "dev"
}

variable "image_tag" {
  type        = string
  default     = "latest"
  description = "Tag obrazu w ECR (w CI/CD nadpisywany SHA commita)"
}

variable "enable_nat_gateway" {
  type    = bool
  default = false
}

variable "desired_count" {
  type    = number
  default = 1
}