# Cost & Teardown (`dev`)

## Założenia FinOps
- Środowisko `dev` jest zaprojektowane pod niskie koszty utrzymania poza oknem testów.
- **DynamoDB:** `PAY_PER_REQUEST` + TTL (`expires_at`), brak stałego kosztu za rezerwację pojemności.
- **SQS:** kolejka główna + DLQ z SSE (`sqs_managed_sse_enabled = true`), płatność za ruch.
- **ECR:** lifecycle policy ograniczająca liczbę przechowywanych obrazów (`keep_last_images`).
- **VPC / NAT Gateway:** domyślnie `enable_nat_gateway = false` (brak stałego kosztu NAT Gateway; pamiętaj, że bez NAT/VPC endpoints taski Fargate w prywatnych subnetach mogą nie mieć wyjścia na zewnątrz — włączaj NAT tylko na czas testów E2E).
- **ECS Fargate + ALB:** główne źródła kosztów stałych podczas aktywnego `desired_count >= 1`.

## Uwaga o backendzie S3 i SCP
- Zdalny stan Terraforma (`infra/terraform/envs/dev/backend.tf`) zakłada bucket S3 z wersjonowaniem, szyfrowaniem i blokowaniem przez `use_lockfile = true`.
- Na kontach objętych restrykcyjnym AWS Organizations SCP (np. blokada `s3:CreateBucket` lub `iam:*`) bootstrap stanu i roli OIDC musi wykonać administrator konta/organizacji (lub należy użyć niezależnego konta sandbox).

## Teardown (sprzątanie po testach)
1. **Przez GitHub Actions:** uruchom workflow `tf-destroy` (`workflow_dispatch`) i wpisz `DESTROY`.
2. **Ręcznie (gdy masz dostęp do backendu):**
   ```bash
   terraform -chdir=infra/terraform/envs/dev destroy