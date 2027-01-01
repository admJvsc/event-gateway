# Event Gateway (Go + Terraform + Docker + GitHub Actions + AWS)

Produkcyjnie zaprojektowany gateway do przyjmowania webhooków z weryfikacją podpisu HMAC, idempotencją, kolejkowaniem w SQS oraz pełnym cyklem IaC i CI/CD (z uwierzytelnianiem OIDC, bez statycznych kluczy AWS).

## Struktura Repozytorium

.github/workflows/       # ci-go.yml, tf-plan.yml, deploy-dev.yml, tf-destroy.yml
cmd/gateway/             # punkt wejścia HTTP (/healthz, /readyz, /metrics)
internal/                # domain, ports, security, ingest
deploy/docker/           # wieloetapowy Dockerfile
infra/terraform/         # modules/ oraz envs/dev/
docs/                    # architecture.md, cost-and-teardown.md

## Architektura (skrót)

```text
Client/Webhook -> ALB -> ECS Fargate (Go Gateway)
                         |-- Idempotency Store (DynamoDB)
                         `-- Event Queue (SQS) -> Worker (opcjonalnie / kolejny etap)

