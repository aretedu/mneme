terraform {
  required_version = ">= 1.10"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.7"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 5.30"
    }
  }

  backend "s3" {
    use_lockfile = true
    encrypt      = true
  }

  encryption {
    key_provider "aws_kms" "state" {
      kms_key_id = "alias/mneme-tofu-state"
      region     = var.region
      key_spec   = "AES_256"
    }

    method "aes_gcm" "state" {
      keys = key_provider.aws_kms.state
    }

    state {
      method   = method.aes_gcm.state
      enforced = true
    }

    plan {
      method   = method.aes_gcm.state
      enforced = true
    }
  }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      Project     = "mneme"
      Environment = var.environment
      ManagedBy   = "opentofu"
    }
  }
}

provider "cloudflare" {}

data "aws_caller_identity" "current" {}

data "aws_ec2_instance_type" "host" {
  instance_type = var.instance_type
}

locals {
  name       = "mneme-${var.environment}"
  account_id = data.aws_caller_identity.current.account_id
  arm        = contains(data.aws_ec2_instance_type.host.supported_architectures, "arm64")
  platform   = local.arm ? "linux/arm64" : "linux/amd64"
  registry   = "${local.account_id}.dkr.ecr.${var.region}.amazonaws.com"
}

resource "aws_ssm_parameter" "image_tag" {
  name           = "/mneme/${var.environment}/image-tag"
  description    = "Tag of the images the service runs; task push sets it, tofu apply deploys it"
  type           = "String"
  insecure_value = "none"

  lifecycle {
    ignore_changes = [insecure_value]
  }
}

locals {
  image_tag = aws_ssm_parameter.image_tag.insecure_value
  deployed  = local.image_tag != "none"
}
