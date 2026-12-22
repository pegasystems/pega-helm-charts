# Dedicated Infinity Rules MCP backing-service chart: design

- **Date:** 2026-12-22
- **Status:** Approved
- **Branch:** `feature/infinity-rules-mcp-dedicated-chart`
- **Scope:** new subchart `charts/backingservices/charts/infinity-rules-mcp`, plus registration in the parent
  `backingservices` chart. The Autopilot subchart is out of scope and is not changed.

## 1. Summary

Add an opt-in `infinity-rules-mcp` subchart to `backingservices` that deploys the Infinity Rules MCP server for
**external AI and MCP clients** (for example VS Code). Every request needs `Authorization: Bearer <Pega access token>`
(passthrough token mode). The chart is off by default (`infinity-rules-mcp.enabled: false`).

The Autopilot subchart's built-in MCP (`autopilot.infinityRulesMcp`, resources named `infinity-rules-mcp-service`)
keeps working exactly as today. Both can run in the same release and namespace.

## 2. Goals and non-goals

### Goals

- A dedicated, opt-in MCP deployment for external clients, installed through the `backingservices` chart.
- Zero change to the Autopilot chart: no file under `charts/backingservices/charts/autopilot/**` changes, and its
  rendered output is identical whether or not the new chart is enabled.
- Bearer authentication is always on. There is no unauthenticated or trusted-header mode.
- Optional Ingress for external clients, plus opt-in NetworkPolicy, HorizontalPodAutoscaler, PodDisruptionBudget and
  ServiceAccount.
- Unsafe or inconsistent values fail at render time with a clear message.

### Non-goals (v1)

- Serving Autopilot. Autopilot continues to use its built-in MCP through `vcs.infinityRulesMcpUrl`.
- Exchange token mode (identity-provider tokens swapped for Pega tokens).
- Trusted-header mode.
- `helm test` hook, Vault integration, `PEGA_INTERNAL_URL` and knowledge-tool settings as first-class values
  (`extraEnv` covers the latter two).
- Gateway API `HTTPRoute`, public URLs with a path prefix, topology spread constraints.

## 3. Prerequisites

| Component | Requirement |
|---|---|
| MCP image | `infinity-rules-skills-mcp` containing **infinity-rules-mcp 0.7.17 or later** (bearer passthrough and `/actuator/health/*` probes). The exact published tag must be confirmed with the MCP team before release. |
| Pega OAuth client | A public OAuth 2.0 client registration for AI clients: authorization code with PKCE, the clients' redirect URIs, least-privilege access group. Its ID goes in `auth.audiences`. MCP's built-in public client is also accepted. |
| Pega endpoints | OIDC discovery, JWKS and token endpoints reachable from the MCP pods over HTTPS. Tokens carry `iss = urn:<pega-host>`. |
| Pega TLS | Pega's certificate chain trusted by the MCP JVM, or a trust store Secret (`trustStore`). |
| Ingress | An Ingress controller (or other gateway) that terminates TLS for the `auth.publicUrl` host. |

## 4. Architecture

```text
              ┌──────── backingservices release ─────────────────────────────────────────┐
AI/MCP client │ Ingress infinity-rules-mcp  (optional)                                   │
 ─HTTPS──────►│   host = auth.publicUrl host; /mcp (Exact), /.well-known/oauth-protected-│
 Bearer: Pega │   resource (Prefix); /actuator never routed                              │
 token        │        ▼                                                                 │
 X-Pega-Host  │ Service infinity-rules-mcp (ClusterIP :80) ─► pods :8090 ─HTTPS─► Pega
              │ Deployment, PDB, HPA*, NetworkPolicy*, ServiceAccount*  (*opt-in)         │
              │                                                                          │
              │ autopilot subchart (NOT TOUCHED): infinity-rules-mcp-service, trusted    │
              │ headers, used only by Autopilot via vcs.infinityRulesMcpUrl              │
              └──────────────────────────────────────────────────────────────────────────┘
```

Request flow for an external client:

1. The client is configured with `https://<mcp-host>/mcp` and the header `X-Pega-Host: https://<pega-host>`.
2. An unauthenticated request gets `401` with a `resource_metadata` link to
   `/.well-known/oauth-protected-resource/mcp`, whose `authorization_servers` entry is the Pega host's OAuth base URL.
3. The user signs in to Pega with authorization code and PKCE.
4. The client calls `/mcp` with the Pega token. MCP checks the host against `allowedHosts`, validates the token's
   signature, issuer, audience and expiry against that host's keys, then calls Pega with the same token.

### 4.1 Isolation from the Autopilot MCP

| Aspect | Autopilot built-in MCP | Dedicated chart |
|---|---|---|
| Values | `autopilot.infinityRulesMcp.*`, `autopilot.docker.infinityRulesMcp.*` | `infinity-rules-mcp.*` |
| Resource names | `infinity-rules-mcp-service` | `deployment.name` (default `infinity-rules-mcp`), without a release prefix |
| Pod selector | `app: infinity-rules-mcp-service` | `app.kubernetes.io/name: infinity-rules-mcp`, `app.kubernetes.io/instance: <release>` |
| Registry Secret | `autopilot-registry-secret` | `<name>-registry-secret` (only when inline credentials are given) |
| Ports | Service 80, container 8090 | Service 80, container 8090 (named `http`) |

- Selectors are disjoint, so the new NetworkPolicy and PodDisruptionBudget can never select Autopilot MCP pods.
- Equal port numbers do not conflict: each Service has its own ClusterIP and each pod its own IP. No `hostPort`,
  `hostNetwork` or fixed `NodePort` is used. The image fixes `--server.port=8090`, so changing the container port
  would break probes; both ports remain configurable.
- The parent chart gets no cross-chart validation template. A render-time check (V12) rejects `deployment.name:
  infinity-rules-mcp-service`, the only setting that would collide with the Autopilot MCP.
- Autopilot's OAuth client ID is **not** added to accepted audiences, because Autopilot does not call this deployment.

## 5. Files

| File | Change |
|---|---|
| `charts/backingservices/charts/infinity-rules-mcp/Chart.yaml` | New. `version: 1.0.0`, `appVersion: "0.7.17"`. |
| `.../infinity-rules-mcp/values.yaml` | New (section 6). |
| `.../infinity-rules-mcp/values.schema.json` | New. Types and simple formats; all defaults valid. |
| `.../infinity-rules-mcp/README.md` | New (section 10). |
| `.../infinity-rules-mcp/templates/_helpers.tpl` | New. Name, labels, environment, validation helpers. |
| `.../templates/deployment.yaml`, `service.yaml`, `ingress.yaml`, `hpa.yaml`, `poddisruptionbudget.yaml`, `networkpolicy.yaml`, `serviceaccount.yaml`, `registry-secret.yaml` | New. |
| `charts/backingservices/Chart.yaml` | Add dependency `infinity-rules-mcp` `1.0.0`. |
| `charts/backingservices/values.yaml` | Add `infinity-rules-mcp: {enabled: false}`. |
| `charts/backingservices/README.md` | Add a link to the new README. |
| `.github/CODEOWNERS` | `charts/backingservices/charts/infinity-rules-mcp/*  @pegasystems/genai-engineering` |
| `terratest/src/test/backingservices/infinity-rules-mcp_test.go` | New (section 9). |

## 6. Values

```yaml
infinity-rules-mcp:
  enabled: false
  deployment:
    name: infinity-rules-mcp            # resource name; must not be infinity-rules-mcp-service

  docker:
    image: ""                           # required; pinned tag or @sha256 digest
    imagePullPolicy: IfNotPresent
    registry: {url: "", username: "", password: ""}   # all three: chart creates a pull Secret
    imagePullSecretNames: []

  replicas: 2                           # ignored when autoscaling.enabled

  auth:
    publicUrl: ""                       # required: https://mcp.example.com (host root, no path)
    audiences: []                       # Pega OAuth client IDs of AI-client registrations; quote each
  allowedHosts: []                      # required: Pega host names or "*.domain"
  infinityVersion: ""                   # optional default skills version, for example "26-1"

  service:
    port: 80
    targetPort: 8090                    # always ClusterIP

  ingress:
    enabled: false
    className: ""
    annotations: {}
    tls:
      secretName: ""

  trustStore:
    secretName: ""
    key: truststore.p12
    passwordKey: ""

  proxy:
    host: ""
    port: 0
    noProxy: []
    credentialsSecret: {name: "", usernameKey: username, passwordKey: password}

  autoscaling: {enabled: false, minReplicas: 2, maxReplicas: 6, targetCPUUtilizationPercentage: 70}
  podDisruptionBudget: {enabled: true, minAvailable: 1}
  serviceAccount: {create: false, name: "", annotations: {}}
  networkPolicy:
    enabled: false
    ingressFrom: []
    egressTo: []
    egressPorts: [{port: 443, protocol: TCP}]
    allowDNS: true

  resources: {requests: {cpu: 500m, memory: 768Mi}, limits: {cpu: "1", memory: 1Gi}}
  podSecurityContext: {runAsNonRoot: true, runAsUser: 1001, runAsGroup: 1001, fsGroup: 1001,
                       seccompProfile: {type: RuntimeDefault}}
  securityContext: {allowPrivilegeEscalation: false, readOnlyRootFilesystem: true, capabilities: {drop: [ALL]}}
  startupProbe:   {periodSeconds: 5,  failureThreshold: 30, timeoutSeconds: 2}
  readinessProbe: {periodSeconds: 10, failureThreshold: 3,  timeoutSeconds: 2}
  livenessProbe:  {periodSeconds: 20, failureThreshold: 3,  timeoutSeconds: 2}
  terminationGracePeriodSeconds: 90
  podAnnotations: {}
  podLabels: {}
  nodeSelector: {}
  tolerations: []
  affinity: {}
  extraEnv: []
```

## 7. Rendering

All resources render only when `enabled` is true.

### 7.1 Deployment

- `replicas` from `replicas`, omitted when `autoscaling.enabled`.
- Rolling update with `maxSurge: 25%` and `maxUnavailable: 0`.
- Pod: `automountServiceAccountToken: false`; `serviceAccountName` when one is created or named; pod and container
  security contexts from values; `terminationGracePeriodSeconds`; `nodeSelector`, `tolerations`, `affinity`;
  `podAnnotations`; labels are the chart labels plus `podLabels`.
- Image pull Secrets: the chart's registry Secret (when created), then `docker.imagePullSecretNames`.
- Container `infinity-rules-mcp`, port `http` = `service.targetPort`.
- Volumes: `emptyDir` at `/tmp` and `/opt/mcp/logs`, so `readOnlyRootFilesystem` can stay on; the trust store Secret
  read-only at `/opt/mcp/truststore` when `trustStore.secretName` is set.
- Probes: startup and liveness `httpGet /actuator/health/liveness`, readiness `httpGet /actuator/health/readiness`, all
  on port `http`. These endpoints need no authentication and never call Pega.

Environment, in this order:

| Variable | Source |
|---|---|
| `SERVER_PORT` | `service.targetPort` |
| `PEGA_SKILLS_PATH` | fixed `/opt/infinity-skills` |
| `PEGA_INBOUND_AUTH` | fixed `bearer` |
| `PEGA_TOKEN_MODE` | fixed `passthrough` |
| `MCP_PUBLIC_URL` | `auth.publicUrl`, trailing `/` removed |
| `PEGA_ALLOWED_HOSTS` | `allowedHosts`, comma-joined |
| `PEGA_TOKEN_AUDIENCES` | `auth.audiences`, comma-joined; omitted when empty |
| `PEGA_INFINITY_VERSION` | `infinityVersion`; omitted when empty |
| `SERVER_MAX_HTTP_REQUEST_HEADER_SIZE` | fixed `16KB` |
| `HTTP_PROXY_HOST`, `HTTP_PROXY_PORT` | `proxy.host`, `proxy.port`; when `proxy.host` is set |
| `NO_PROXY` | `proxy.noProxy`, pipe-joined; when `proxy.host` is set and the list is not empty |
| `HTTP_PROXY_USERNAME`, `HTTP_PROXY_PASSWORD` | `secretKeyRef` from `proxy.credentialsSecret`; when its name is set |
| `MCP_TRUSTSTORE_PASSWORD` | `secretKeyRef` `trustStore.secretName`/`passwordKey`; when `passwordKey` is set |
| `JDK_JAVA_OPTIONS` | `-Djavax.net.ssl.trustStore=/opt/mcp/truststore/<key>` and, with a password, `-Djavax.net.ssl.trustStorePassword=$(MCP_TRUSTSTORE_PASSWORD)`; when `trustStore.secretName` is set |
| `POD_NAMESPACE`, `POD_NAME` | Downward API |
| `extraEnv` | appended; `value` is rendered as a string, `valueFrom` is passed through |

`PEGA_WRITE_ENABLED`, `PEGA_ALLOW_INSECURE_HTTP` and `PEGA_HTTP_TRUST_ALL_TLS` are never rendered.

### 7.2 Service

`ClusterIP`, port `http` = `service.port`, `targetPort: http`, selector = chart selector labels.

### 7.3 Ingress

When `ingress.enabled`: host = host of `auth.publicUrl`; paths `/mcp` (`Exact`) and
`/.well-known/oauth-protected-resource` (`Prefix`) to the Service port `http`; `tls` for that host when
`ingress.tls.secretName` is set; `ingressClassName` and `annotations` passed through. `/actuator` is never routed.

### 7.4 HorizontalPodAutoscaler

When `autoscaling.enabled`: `autoscaling/v2`, CPU utilization target, `minReplicas`, `maxReplicas`.

### 7.5 PodDisruptionBudget

When `podDisruptionBudget.enabled` and the effective minimum replica count (`autoscaling.minReplicas` when autoscaling,
otherwise `replicas`) is at least 2: `policy/v1`, `minAvailable` from values, chart selector.

### 7.6 ServiceAccount

When `serviceAccount.create`: named `serviceAccount.name` or the resource name, with `annotations` and
`automountServiceAccountToken: false`. When `create` is false and `name` is set, the pod uses that existing account.

### 7.7 NetworkPolicy

When `networkPolicy.enabled`: selects the chart's pods; `Ingress` and `Egress` policy types; ingress only from
`ingressFrom` on the container port; egress to `egressTo` on `egressPorts`, plus UDP and TCP 53 to any destination
when `allowDNS`. Everything else is denied.

### 7.8 Registry Secret

When any of `docker.registry.url`, `username`, `password` is set: a `kubernetes.io/dockerconfigjson` Secret named
`<name>-registry-secret`.

## 8. Validation

Two layers. `values.schema.json` checks types and simple formats and accepts all defaults, because Helm validates the
subchart schema even when the chart is disabled. Template checks (`infinityRulesMcp.validate`) run only when
`enabled` is true and fail with the prefix `infinity-rules-mcp:`.

| ID | Rule |
|---|---|
| V1 | `docker.image` is set, is not a `YOUR_…` placeholder and does not use the `latest` tag |
| V2 | `auth.publicUrl` is `https://host[:port]` with an optional trailing `/` and no path, query, fragment or credentials |
| V3 | `allowedHosts` is a non-empty list; each entry is a host name or `*.domain` with no scheme, port or path |
| V4 | Each `auth.audiences` entry is a quoted string with no commas or whitespace |
| V5 | With `ingress.enabled`, the `auth.publicUrl` host is a DNS name, not an IP address |
| V6 | `trustStore.passwordKey` requires `trustStore.secretName`; `secretName` requires `key` |
| V7 | `proxy.host` requires `proxy.port` between 1 and 65535; `proxy.credentialsSecret.name` requires `proxy.host` |
| V8 | `docker.registry` has all three of `url`, `username`, `password`, or none |
| V9 | `extraEnv` entries have a `name` and do not set a chart-managed or unsafe variable (below) |
| V10 | With `networkPolicy.enabled`, `ingressFrom` and `egressTo` are not empty |
| V11 | With `autoscaling.enabled`, `1 ≤ minReplicas ≤ maxReplicas` |
| V12 | The resolved resource name is not `infinity-rules-mcp-service` |
| V13 | `podLabels` does not set `app.kubernetes.io/name` or `app.kubernetes.io/instance` |

V9 compares names after upper-casing and removing every character other than letters and digits, so Spring
relaxed-binding spellings such as `PEGA_HTTP_TRUSTALLTLS` or `pega.http.trust-all-tls` are caught. Rejected:

- every variable in section 7.1;
- `PEGA_BASE_URL`, `PEGA_ALLOW_INSECURE_HTTP`, `PEGA_HTTP_TRUST_ALL_TLS`, `PEGA_TOKEN_ISSUER_TEMPLATE`,
  `SPRING_PROFILES_ACTIVE`, `SPRING_APPLICATION_JSON`, `JAVA_TOOL_OPTIONS`, `_JAVA_OPTIONS`;
- names starting with `PEGA_RESOURCE_SERVER`, `PEGA_EXCHANGE`, `PEGA_HTTP_PROXY`, `PEGA_VAULT`, `MANAGEMENT` or
  `SPRING_CONFIG`.

## 9. Testing

### 9.1 Go render tests

New file `terratest/src/test/backingservices/infinity-rules-mcp_test.go` (resources are named `infinity-rules-mcp`):

| Area | Cases |
|---|---|
| Disabled | Default values render no resource of the chart |
| Naming | The name is the same for different release names; a custom `deployment.name` renames every resource, the registry Secret and the Ingress backend; the selector still carries the release name |
| Minimal install | Deployment, Service and PDB render; Ingress, HPA, NetworkPolicy, ServiceAccount and registry Secret do not; names, labels, selector, replicas, rolling update, security contexts, token automount, volumes |
| Environment | Exact chart-managed variables and values in order; forbidden variables absent |
| Probes and port | HTTP probes on port `http`; Service `targetPort: http`; `ClusterIP` |
| Ingress | Host from `publicUrl`; two paths and path types; TLS only with a Secret; class and annotations |
| Optional features | HPA (Deployment has no `replicas`); PDB skipped below 2 replicas; ServiceAccount created or referenced; NetworkPolicy rules |
| Secrets | Registry Secret and pull Secret order; proxy and trust-store `secretKeyRef`s; `JDK_JAVA_OPTIONS` after its password variable |
| Validation | One failing case per rule V1–V13, asserting the message with `helm.RenderTemplateE` |
| Isolation | With the Autopilot MCP enabled, its Deployment, Service and PDB render byte-for-byte the same with the new chart enabled and disabled; names and selectors do not overlap |

The existing CI checks also run: `helm lint --with-subcharts --strict` (Helm 3 and 4), `yamllint` and `remark`.

### 9.2 Cluster checks before release

| Check | Expected |
|---|---|
| Anonymous `POST /mcp` | `401` with `resource_metadata` |
| Valid token, host not in `allowedHosts` | `403` |
| VS Code: discovery, Pega sign-in, `tools/list`, read-only tool call | Succeeds |
| Pega token issued to a client not in the audiences | `401` |
| Both MCPs in one namespace | Autopilot tool calls still succeed |
| `readOnlyRootFilesystem: true` with the real image | Pods become ready and serve requests |
| NetworkPolicy on an enforcing CNI | Only the listed ingress and egress work |
| Private-CA Pega with `trustStore` | Succeeds; fails without it |

## 10. Documentation

The chart README covers: purpose and difference from the Autopilot MCP; prerequisites; a values table; an example
values file and install command; client configuration (MCP URL, `X-Pega-Host`, Pega client ID); ingress controller
guidance (read timeout of at least 300 seconds, no automatic retries of `POST /mcp`, request-size limits, rate
limiting); OpenShift note on `runAsUser`; troubleshooting.

## 11. Security

| Threat | Control |
|---|---|
| Unauthenticated use | Bearer on every request; only health probes and OAuth metadata are exempt; no switch to disable it |
| Credential relay or SSRF through `X-Pega-Host` | Required allowlist (V3) |
| Tokens minted for unrelated clients | Only `auth.audiences` and MCP's built-in public client are accepted; Autopilot's client is not |
| TLS interception | TLS always verified; trust-all and insecure-HTTP settings blocked (V9) |
| Plain-text tokens on the network | Service is `ClusterIP` only; exposure only through a TLS-terminating Ingress or gateway |
| Health endpoints exposed | `/actuator` never routed; `MANAGEMENT*` variables blocked |
| Secrets in values | Proxy credentials and trust-store password come from Secret references |
| Lateral movement | Optional NetworkPolicy; no API token mounted |
| Capacity exhaustion | Replicas, optional HPA, PDB, ingress rate limiting (documented) |
| Duplicate writes from gateway retries | README requires no automatic retries of `POST /mcp` |

## 12. Decisions

| Decision | Outcome |
|---|---|
| Callers | External clients only; Autopilot keeps its built-in MCP |
| Token mode | Passthrough only |
| Naming | Fixed `deployment.name`, default `infinity-rules-mcp`, as in SRS, Constellation and Autopilot. Revised from release-prefixed names: a distinct fixed name with separate selector labels already avoids the Autopilot MCP, and gives a predictable in-cluster URL. |
| Ports | 80 and 8090, both configurable; container port named `http` |
| Minimum MCP version | 0.7.17; exact published tag to confirm with the MCP team before release |
| CODEOWNERS | `@pegasystems/genai-engineering` |
| Default replicas | 2 |

## 13. Future work

- Exchange token mode; `helm test` hook; Vault; topology spread constraints; JVM options value.
- Gateway API `HTTPRoute` and public URLs with a path prefix.
- Letting Autopilot use this deployment once Autopilot sends bearer tokens.
