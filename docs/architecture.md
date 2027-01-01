# Architektura: Event Gateway (`dev`)

## Stan obecny aplikacji

Usługa odpowiada tylko na `/healthz`, `/readyz` i `/metrics`. Nie łączy się z DynamoDB ani SQS.

## Architektura docelowa

Linie przerywane oznaczają elementy, których aplikacja jeszcze nie obsługuje.

```mermaid
flowchart LR
    Provider["Dostawca webhooka"] -.->|POST + HMAC| ALB["Application Load Balancer"]
    ALB --> ECS["ECS Fargate: Go Gateway"]
    ECS -.->|rezerwacja klucza| DDB["DynamoDB z TTL"]
    ECS -.->|SendMessage| SQS["SQS"]
    SQS -.->|po nieudanych próbach| DLQ["Dead Letter Queue"]
    SQS -.-> Worker["Worker"]
```

## Planowany przepływ żądania

1. Weryfikacja podpisu HMAC. Błędny podpis oznacza odrzucenie.
2. Rezerwacja klucza `source:event_id`. Duplikat nie trafia do kolejki.
3. Publikacja do SQS. Przy błędzie klucz jest zwalniany.
4. Oznaczenie klucza jako przetworzonego.

Kroki 2-4 są zaimplementowane w `internal/ingest` i przetestowane na atrapach.

## CI/CD

```mermaid
flowchart LR
    GHA["GitHub Actions"] -->|OIDC| IAM["Rola IAM"]
    GHA -->|obraz z tagiem SHA| ECR["Amazon ECR"]
    GHA -->|plan, apply, destroy| TF["Terraform"]
    TF --> S3["Stan w S3"]
    ECR --> ECS["ECS Fargate"]
```