# Run the repository's Terraform validation script in a pinned tool image.
FROM hashicorp/terraform:1.14.0

WORKDIR /workspace

COPY infrastructure/terraform/ /workspace/infrastructure/terraform/
COPY infrastructure/scripts/validate.sh /workspace/infrastructure/scripts/validate.sh

RUN chmod 0755 /workspace/infrastructure/scripts/validate.sh

ENTRYPOINT ["/bin/sh", "/workspace/infrastructure/scripts/validate.sh"]
