terraform {
  backend "s3" {
    bucket       = "CHANGE-ME-tfstate-bucket"
    key          = "event-gateway/dev/terraform.tfstate"
    region       = "eu-north-1"
    encrypt      = true
    use_lockfile = true
  }
}