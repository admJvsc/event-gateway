# Architektura systemu — Event Gateway

Dokument opisuje docelowy projekt środowiska `dev` (portfolio) dla **Event Gateway**: usługi przyjmującej webhooki, weryfikującej ich autentyczność, egzekwującej idempotencję i buforującej zdarzenia w kolejce przed dalszym przetwarzaniem.

## 1. Diagram przepływu (high-level)

```mermaid
flowchart LR
    Provider["Dostawca webhooka\n(np. GitHub / Stripe)"] -->|HTTPS POST + HMAC| ALB["Application Load Balancer"]
    ALB --> ECS["ECS Fargate\nGo Event Gateway"]

    ECS -->|ConditionalPut / Get| DDB["DynamoDB\nIdempotency Store + TTL"]
    ECS -->|SendMessage| SQS["Amazon SQS\nEvent Queue"]
    SQS -->|maxReceiveCount| DLQ["Amazon SQS\nDead Letter Queue"]

    ECS -.->|Logs & Metrics| CW["CloudWatch Logs\n& /metrics"]

    subgraph CICD["GitHub Actions (OIDC)"]
        GHA["CI/CD Workflows"] -->|AssumeRoleWithWebIdentity| IAM["AWS IAM OIDC Role"]
        GHA -->|Push sha tag| ECR["Amazon ECR"]
        GHA -->|Plan / Apply / Destroy| TF["Terraform State (S3)"]
    end

    ECR -.->|Pull image| ECS