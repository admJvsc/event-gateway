terraform {
  backend "s3" {
    bucket       = "event-gateway-tfstate-469144744276"
    key          = "event-gateway/dev/terraform.tfstate"
    region       = "eu-north-1"
    encrypt      = true
    use_lockfile = true
  }
}