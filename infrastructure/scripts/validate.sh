#!/usr/bin/env sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
TERRAFORM_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/../terraform" && pwd)

export TF_IN_AUTOMATION=1
export TF_INPUT=0

if ! command -v terraform >/dev/null 2>&1; then
  printf '%s\n' "error: terraform is required but was not found in PATH" >&2
  exit 127
fi

for environment in development production; do
  environment_dir="$TERRAFORM_DIR/environments/$environment"
  if [ ! -d "$environment_dir" ]; then
    printf 'error: Terraform environment directory is missing: %s\n' "$environment_dir" >&2
    exit 1
  fi
done

printf '%s\n' "Checking Terraform formatting..."
terraform -chdir="$TERRAFORM_DIR" fmt -check -recursive

for environment in development production; do
  environment_dir="$TERRAFORM_DIR/environments/$environment"

  printf 'Initializing %s environment (backend disabled)...\n' "$environment"
  terraform -chdir="$environment_dir" init -backend=false -input=false -no-color

  printf 'Validating %s environment...\n' "$environment"
  terraform -chdir="$environment_dir" validate -no-color
done

printf '%s\n' "Terraform formatting and environment validation passed."
