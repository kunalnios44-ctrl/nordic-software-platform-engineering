# Pinned Terraform CLI image for repeatable infrastructure validation.
FROM hashicorp/terraform:1.14.0

WORKDIR /workspace

ENV TF_IN_AUTOMATION=1 \
    TF_INPUT=0

COPY infrastructure/terraform/ /workspace/infrastructure/terraform/
COPY infrastructure/scripts/validate.sh /workspace/infrastructure/scripts/validate.sh

RUN chmod 0555 /workspace/infrastructure/scripts/validate.sh

ENTRYPOINT ["/bin/sh", "/workspace/infrastructure/scripts/validate.sh"]
