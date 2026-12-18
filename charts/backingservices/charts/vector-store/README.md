# Vector Store Helm chart

The Pega `Vector Store` backing service provides semantic and lexical retrieval storage for Pega GenAI workloads in client-managed cloud and on-premises Kubernetes deployments. This chart deploys the three Vector Store workloads (`service`, `background`, and `ingester`) as an independent backing service using a customer-managed PostgreSQL 18 database with `pgvector` and direct AWS Bedrock Amazon Titan Embed Text V2 access.

## Prerequisites

- A customer-managed Kubernetes cluster with Helm and namespace-level deployment permissions (plus an Ingress controller and TLS Secret if you enable `ingress.enabled: true`).
- Access to the three compatible, release-pinned Vector Store container images in Pega Downloads (`pega-docker.downloads.pega.com`) or an internal mirror. Do not use `:latest` or untagged image references.
- A dedicated logical PostgreSQL 18 database for this Vector Store deployment with `pgvector` `0.8.1` installed by a DBA in the `public` schema. The Vector Store database role must have schema and object privileges for the Vector Store database and must not be a superuser.
- TLS enabled on PostgreSQL (`PGSSLMODE=verify-full` is always enforced). If PostgreSQL uses a private Certificate Authority, create a Kubernetes Secret containing the CA certificate and reference it through `database.caSecretName`.
- Regional AWS Bedrock access to `amazon.titan-embed-text-v2:0` and explicit AWS credentials (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and optional `AWS_SESSION_TOKEN`).
- When inbound authentication is enabled (`auth.enabled: true`, the default): a trusted HTTPS JWKS endpoint that issues RS256 expiring tokens carrying the configured isolation claim (`guid` or `isolationId`).
- A stable lowercase `isolation.id` matching the Pega Infinity request path and, when authentication is enabled, the signed token claim.

## Configuring a backing service with your Pega environment

Deploy Vector Store in the `pega` namespace or in a separate namespace within the same Kubernetes cluster. By default (`ingress.enabled: false`), Vector Store is exposed inside the cluster through a `ClusterIP` Service at `http://<release>-<deployment.name>-service.<namespace>.svc.cluster.local` (for example, `http://backingservices-vector-store-service.vector-store.svc.cluster.local`). Configure this internal service URL in your Pega Platform environment.

## Vector Store Docker images

For instructions on downloading Pega Docker images, see [Downloading Docker images](https://docs.pega.com/bundle/platform/page/platform/deployment/client-managed-cloud/downloading-docker-images.html#con-downloading-docker-images).

Deploy all three compatible images from the same release version:

- `pega-docker.downloads.pega.com/cloudservices/genai-vector-store:<VERSION>`
- `pega-docker.downloads.pega.com/cloudservices/genai-vector-store-background:<VERSION>`
- `pega-docker.downloads.pega.com/cloudservices/genai-vector-store-ingester:<VERSION>`

Replace `<VERSION>` with the released Vector Store version tag (or the corresponding pinned tag or digest in your private registry mirror).

## Required Secrets

Create the required Kubernetes Secrets in the target namespace before running `helm upgrade --install`:

1. **Image pull Secret** (if pulling from `pega-docker.downloads.pega.com` or a private mirror): reference an existing Secret in `docker.imagePullSecretNames` (recommended), or provide inline `docker.registry.url`, `docker.registry.username`, and `docker.registry.password` so the chart creates a managed registry Secret.
2. **Database credentials Secret** (`database.credentialsSecret`): must contain keys `DB_USR` and `DB_PWD`.
3. **Database CA Secret** (optional, `database.caSecretName`): must contain the PEM CA bundle under `database.caSecretKey` (default `ca.crt`).
4. **AWS Bedrock credentials Secret** (`providerCredentialsSecret`, recommended): must contain keys `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and optional `AWS_SESSION_TOKEN`. If omitted, provide inline `aws.accessKeyId` and `aws.secretAccessKey` so the chart creates a managed Secret. Note: inline credentials (`aws.*`, `docker.registry.*`) are stored in Helm release history Secrets and persist across revisions until purged; prefer pre-created Kubernetes Secrets in production.
5. **Ingress TLS Secret** (optional, `ingress.tlsSecretName`, required only when `ingress.enabled: true`): standard `kubernetes.io/tls` Secret for `ingress.host`.
6. **Proxy credentials Secret** (optional, `proxy.credentialsSecret`): must contain `HTTPS_PROXY` and optional `HTTP_PROXY` and `NO_PROXY`.

## Configuration settings

All settings below are placed under the `vector-store` key when deploying through the `backingservices` chart.

| Configuration | Usage |
|---|---|
| `enabled` | Set to `true` to deploy Vector Store as a backing service. Default: `false` |
| `deployment.name` | Prefix for Vector Store workload, Service, and Ingress names. Default: `vector-store` |
| `docker.registry.url` | Optional Docker registry URL used with `docker.registry.username` and `docker.registry.password` to create a managed image pull Secret. |
| `docker.registry.username` | Optional Docker registry username for the managed image pull Secret. |
| `docker.registry.password` | Optional Docker registry password for the managed image pull Secret. |
| `docker.service.image` | Release-pinned image for the API service workload. Required when enabled. |
| `docker.background.image` | Release-pinned image for the background bootstrap and maintenance workload. Required when enabled. |
| `docker.ingester.image` | Release-pinned image for the chunk ingestion worker workload. Required when enabled. |
| `docker.imagePullSecretNames` | List of existing image pull Secret names in the target namespace. |
| `isolation.id` | Stable lowercase isolation identifier (`1` to `36` characters, `^[a-z0-9][a-z0-9._-]*$`). Required when enabled. |
| `isolation.maxStorageSize` | Requested-capacity metadata (`1` to `999999` followed by `MB`, `GB`, or `TB`). Default: `1GB` |
| `database.host` | PostgreSQL hostname. Required when enabled. |
| `database.port` | PostgreSQL port. Default: `5432` |
| `database.name` | Dedicated PostgreSQL database name. Required when enabled. |
| `database.credentialsSecret` | Existing Secret containing `DB_USR` and `DB_PWD`. Required when enabled. |
| `database.caSecretName` | Optional existing Secret containing a private PostgreSQL CA certificate. |
| `database.caSecretKey` | Key in `database.caSecretName` holding the CA PEM certificate. Default: `ca.crt` |
| `auth.enabled` | Enable inbound RS256 JWT validation on `service`. Disable only behind customer-controlled network or proxy protection. Default: `true` |
| `auth.jwksEndpoint` | Trusted HTTPS JWKS endpoint URL. Required when `auth.enabled` is `true`. |
| `auth.issuer` | Optional HTTPS JWT issuer (`iss`) validation value. |
| `auth.audience` | Optional JWT audience (`aud`) validation value. |
| `awsRegion` | AWS region for Bedrock Titan V2 (for example, `us-east-1` or `eu-central-1`). Required when enabled. |
| `bedrockModelId` | Embedding model identifier. Supported value: `amazon.titan-embed-text-v2:0`. |
| `providerCredentialsSecret` | Existing Secret containing AWS Bedrock credentials. Takes precedence over inline `aws.*`. |
| `aws.accessKeyId` | Inline AWS access key ID used when `providerCredentialsSecret` is empty. |
| `aws.secretAccessKey` | Inline AWS secret access key used when `providerCredentialsSecret` is empty. |
| `aws.sessionToken` | Optional inline AWS session token. |
| `proxy.httpProxy` | Optional outbound `HTTP_PROXY` URL (without embedded credentials). |
| `proxy.httpsProxy` | Optional outbound `HTTPS_PROXY` URL (without embedded credentials). |
| `proxy.noProxy` | Optional comma-separated `NO_PROXY` list. |
| `proxy.credentialsSecret` | Existing Secret for outbound proxy variables (takes precedence over inline `proxy.*`). |
| `ingress.enabled` | Create an optional Ingress exposing `/v1` and `/v2` over TLS. Default: `false` |
| `ingress.className` | Optional IngressClass name. |
| `ingress.annotations` | Optional map of Ingress annotations. |
| `ingress.host` | Public or internal DNS hostname for the Ingress. Required when `ingress.enabled` is `true`. |
| `ingress.tlsSecretName` | TLS Secret name for `ingress.host`. Required when `ingress.enabled` is `true`. |
| `startupWaitTimeout` | Maximum wait for schema bootstrap and isolation lock during startup. Default: `10m` |
| `httpClientTimeout` | Outbound HTTP timeout for embedding provider calls. Default: `5m` |
| `httpClientMaxRetries` | Outbound HTTP retry count for embedding provider calls. Default: `3` |
| `lexicalIndexingEnabled` | Enable lexical indexing and request-time lexical retrieval. Default: `true` |
| `lexicalTextSearchConfig` | PostgreSQL text search analyzer (`simple` or `english`). Default: `simple` |
| `lexicalMaintenanceIntervalSeconds` | Background lexical maintenance interval in seconds (`1` to `9223372036`). Default: `60` |
| `startupProbe.periodSeconds` | Startup probe polling interval in seconds. Default: `10` |
| `startupProbe.failureThreshold` | Startup probe failure threshold before restart. Default: `120` |
| `connectionPools` | Per-workload PostgreSQL connection pool limits (`background`, `generic`, `ingestion`, `search`). |
| `ingestion.workerPoolSize` | Number of concurrent ingestion worker goroutines per ingester pod. Default: `5` |
| `ingestion.concurrencyPerCollection` | Maximum concurrent ingestion tasks per collection. Default: `5` |
| `ingestion.terminationGracePeriodSeconds` | Ingester shutdown drain grace period in seconds (minimum `3811`). Default: `3811` |
| `metrics.scrape.enabled` | Add Prometheus pod scrape annotations for `/metrics` on port `8082`. Default: `false` |
| `components.<name>.replicas` | Replica count for `service`, `background`, or `ingester`. Default: `1` |
| `components.<name>.resources` | CPU and memory requests and limits for `service`, `background`, or `ingester`. |
| `nodeSelector` | Optional pod nodeSelector map. |
| `tolerations` | Optional list of pod tolerations. |
| `affinity` | Optional pod affinity configuration. |

## Example values file

Save a deployment-specific values file (for example, `vector-store-values.yaml`) with SRS disabled when deploying Vector Store standalone through the `backingservices` chart:

```yaml
srs:
  enabled: false
  srsStorage:
    provisionInternalESCluster: false

vector-store:
  enabled: true
  deployment:
    name: vector-store
  docker:
    service:
      image: pega-docker.downloads.pega.com/cloudservices/genai-vector-store:<VERSION>
    background:
      image: pega-docker.downloads.pega.com/cloudservices/genai-vector-store-background:<VERSION>
    ingester:
      image: pega-docker.downloads.pega.com/cloudservices/genai-vector-store-ingester:<VERSION>
    imagePullSecretNames:
      - pega-registry-secret
  isolation:
    id: customer-infinity-01
    maxStorageSize: 1GB
  database:
    host: postgres.example.internal
    port: 5432
    name: vectors
    credentialsSecret: vector-store-db-credentials
    caSecretName: vector-store-db-ca
    caSecretKey: ca.crt
  auth:
    enabled: true
    issuer: https://idp.example.internal
    audience: vector-store
    jwksEndpoint: https://idp.example.internal/jwks
  awsRegion: us-east-1
  providerCredentialsSecret: vector-store-aws-credentials
```

Deploy the chart (note that upgrades with an active `ingester` can wait up to `ingestion.terminationGracePeriodSeconds`, ~64 minutes, for graceful drain under the `Recreate` strategy):

```bash
helm upgrade --install backingservices pega/backingservices \
  --namespace vector-store \
  --values vector-store-values.yaml \
  --wait --timeout 70m
```

## Security and operational notes

- **Hardened workloads**: All three Deployments enforce `runAsNonRoot: true` (without pinning a fixed Pod `runAsUser`/`runAsGroup`, preserving compatibility with OpenShift `restricted-v2` SCC while defaulting to `65532:65532` from the container images), use a read-only root filesystem, drop all Linux capabilities, disable privilege escalation, apply `RuntimeDefault` seccomp, and set `automountServiceAccountToken: false`.
- **Network exposure**: By default (`ingress.enabled: false`), Vector Store is reachable only inside the cluster through the `service` `ClusterIP` Service (port `80` to container port `8080`). When `ingress.enabled: true`, `auth.enabled: true` is required and the optional Ingress exposes only `/v1` and `/v2` with TLS configured; ensure your Ingress controller enforces HTTPS (redirects or rejects plaintext HTTP) so bearer tokens are never sent in cleartext. Health (`/ready`, `/health/liveness`) and Prometheus metrics (`/metrics`) remain on internal pod port `8082`.
- **Authentication**: Inbound JWT settings (`ONPREM_AUTH_*`) are injected only into the `service` workload. Setting `auth.enabled: false` still enforces the single configured `isolation.id` path, but does not verify caller identity; use it only behind customer-controlled network or proxy protection.
- **Chunk ingestion scope**: Raw file and text-file ingestion endpoints are not supported in on-premises deployments and return HTTP `501`. Callers must submit pre-chunked documents.
- **Bootstrap and migrations**: `background` serializes schema bootstrap, database migrations, and isolation initialization; `/ready` returns HTTP `503` until initialization completes.
- **Upgrades and rollouts**: Workloads use the `Recreate` deployment strategy. Plan a maintenance window for upgrades: stop all three workloads, back up PostgreSQL, run the new `background` release to apply schema migrations, and then start the matching `service` and `ingester` release. Helm rollback does not revert PostgreSQL schema migrations.
- **Rotating external Secrets**: Updating the contents of customer-managed Secrets (`database.credentialsSecret`, `database.caSecretName`, `providerCredentialsSecret`, or `proxy.credentialsSecret`) requires restarting the consuming Deployments to pick up new values.
