#!/usr/bin/env sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TERRAFORM_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/../terraform" && pwd)

if ! command -v terraform >/dev/null 2>&1; then
  echo "error: terraform is required but was not found in PATH" >&2
  exit 127
fi

echo "Checking Terraform formatting..."
terraform -chdir="$TERRAFORM_DIR" fmt -check -recursive

for environment in development production; do
  environment_dir="$TERRAFORM_DIR/environments/$environment"

  echo "Validating $environment environment..."
  terraform -chdir="$environment_dir" init -backend=false -input=false -no-color
  terraform -chdir="$environment_dir" validate -no-color
done

echo "Terraform formatting and configuration validation passed."
