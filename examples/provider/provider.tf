terraform {
  required_providers {
    upbeat = {
      source  = "momiji-rs/upbeat"
      version = "~> 0.1"
    }
  }
}

provider "upbeat" {
  endpoint  = "http://127.0.0.1:8080"
  api_token = "replace-with-admin-token"
}
