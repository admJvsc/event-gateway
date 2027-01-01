# Event Gateway (Go, Terraform, Docker, GitHub Actions, AWS)

Projekt portfolio: docelowo gateway przyjmujący webhooki, z weryfikacją HMAC, idempotencją i kolejkowaniem w SQS.

**Status: w budowie.** Aplikacja nie przyjmuje jeszcze webhooków.

## Co jest, a czego brakuje

| Element | Stan |
|---|---|
| Serwer HTTP z logami JSON i graceful shutdown | działa |
| `/healthz`, `/readyz` (zawsze zwraca 200) | działa |
| `/metrics`: uptime, goroutines, pamięć heap | działa |
| Weryfikacja HMAC-SHA256 | biblioteka z testami, niepodpięta do HTTP |
| Logika idempotencji i publikacji | interfejsy i testy na atrapach, niepodpięta |
| Endpoint webhooka | brak |
| Adaptery DynamoDB i SQS | brak |
| Worker konsumujący kolejkę | brak |

## Uruchomienie lokalne

Wymagany Go 1.24 lub nowszy.

```bash
make run        # serwer na :8080 (zmienna HTTP_ADDR)
make test       # testy z detektorem wyścigów
make lint       # gofmt i go vet
curl localhost:8080/healthz
```

`make compose-up` uruchamia tylko LocalStack (SQS, DynamoDB). Aplikacja jeszcze z niego nie korzysta.

## CI/CD

| Workflow | Kiedy | Co robi |
|---|---|---|
| `ci-go.yml` | PR i push do `main` (zmiany w kodzie) | gofmt, vet, testy, golangci-lint |
| `tf-plan.yml` | PR ze zmianami w Terraform | fmt, validate, TFLint, plan w komentarzu |
| `deploy-dev.yml` | push do `main` lub ręcznie | ECR, build, skan Trivy, push, `terraform apply` |
| `tf-destroy.yml` | ręcznie, po wpisaniu `DESTROY` | `terraform destroy` |

Uwierzytelnianie w AWS odbywa się przez OIDC, bez statycznych kluczy. Przed wdrożeniem trzeba ręcznie utworzyć providera OIDC, rolę IAM i bucket S3 na stan Terraforma oraz ustawić zmienną `AWS_OIDC_ROLE_ARN`.

## Struktura

```text
cmd/gateway/      serwer HTTP
internal/         domain, ports, security, ingest
deploy/docker/    wieloetapowy Dockerfile (distroless, non-root)
infra/terraform/  modules/ (vpc, ecr, ecs-service, sqs, storages) i envs/dev/
docs/             architektura, koszty i sprzątanie
```

## Dokumentacja

- [Architektura](docs/architecture.md)
- [Koszty i sprzątanie](docs/cost_and_teardown.md)

## Plan

1. `POST /webhook` z weryfikacją HMAC.
2. Adaptery DynamoDB i SQS.
3. Test end-to-end na LocalStack.
4. Worker i alarmy.