# Event Gateway (Go + Terraform + Docker + GitHub Actions + AWS)

Produkcyjnie zaprojektowany gateway do przyjmowania webhooków z weryfikacją podpisu HMAC, idempotencją, kolejkowaniem w SQS oraz pełnym cyklem IaC i CI/CD (z uwierzytelnianiem OIDC, bez statycznych kluczy AWS).

## Architektura (skrót)

Client/Webhook -> ALB -> ECS Fargate (Go Gateway)
                         |-- Idempotency Store (DynamoDB)
                         `-- Event Queue (SQS) -> Worker (opcjonalnie / kolejny etap)

Szczegóły i diagramy: [`docs/architecture.md`](docs/architecture.md).

## Szybki start lokalny

```bash
docker-compose up --build
make test