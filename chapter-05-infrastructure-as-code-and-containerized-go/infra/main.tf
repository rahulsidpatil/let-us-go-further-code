terraform {
  required_version = ">= 1.6, < 2.0"
}

variable "environment" {
  description = "Disposable environment represented by this teaching fixture."
  type        = string
  default     = "lab"

  validation {
    condition     = contains(["lab", "staging", "production"], var.environment)
    error_message = "environment must be lab, staging, or production"
  }
}

locals {
  order_api_contract = {
    environment = var.environment
    service     = "order-api"
    port        = 8080
    replicas    = var.environment == "production" ? 3 : 2
  }
}

# terraform_data is built into Terraform. It makes plan and state behavior
# observable without provisioning a cloud resource or requiring credentials.
resource "terraform_data" "order_api_contract" {
  input = local.order_api_contract
}

output "order_api_contract" {
  value = terraform_data.order_api_contract.output
}
