# Infinity Rules MCP Helm chart

The Infinity Rules MCP service gives AI assistants and Model Context Protocol (MCP) clients, such as Visual Studio Code, governed access to Pega Infinity rules. This chart deploys a dedicated Infinity Rules MCP service for **external MCP clients** as an opt-in backing service.

Every request must carry a Pega access token (`Authorization: Bearer`). The service validates the token against the target Pega host and calls Pega with the same token, so every action runs as the signed-in operator.

This chart is independent of the Infinity Rules MCP service that the [Autopilot chart](../autopilot/README.md#infinity-rules-mcp-service) can deploy for the Autopilot Service (`autopilot.infinityRulesMcp`). The two use different values, resource names and pod labels, so you can run both in the same namespace. Enabling this chart does not change the Autopilot deployment, and Autopilot continues to use its own MCP service.

## Prerequisites

- A Kubernetes cluster with Helm and namespace-level deployment permissions.
- The `infinity-rules-skills-mcp` Docker image containing **infinity-rules-mcp 0.7.17 or later**, pinned by tag or digest.
- An Ingress controller (or another gateway) that terminates TLS for the public MCP host name, if clients connect from outside the cluster.
- In each Pega Infinity environment that clients use:
  - an OAuth 2.0 client registration for MCP clients: public client, authorization code grant with PKCE, the redirect URIs of your MCP clients, and a least-privilege access group;
  - OAuth discovery, JWKS and token endpoints reachable from the MCP pods over HTTPS;
  - a TLS certificate trusted by a standard Java runtime, or a trust store Secret (see `trustStore`).

## How it works

1. The MCP client connects to `https://<mcp-host>/mcp` and sends the header `X-Pega-Host: https://<pega-host>`.
2. Without a token, the service responds with `401` and a link to its OAuth protected-resource metadata, which names the Pega host as the authorization server.
3. The user signs in to Pega, and the client obtains a Pega access token.
4. The client calls `/mcp` with the token. The service accepts the request only if the Pega host is in `allowedHosts` and the token is valid for that host and issued to an accepted OAuth client. It then calls Pega with the same token.

## Resources

All resources are named after `deployment.name`, which defaults to `infinity-rules-mcp`. Inside the cluster, the service is reachable at `http://infinity-rules-mcp.<namespace>.svc.cluster.local/mcp`. The Autopilot chart's built-in MCP uses a different name, `infinity-rules-mcp-service`.

| Resource | When |
|---|---|
| Deployment and `ClusterIP` Service (port `80` to container port `8090`) | Always |
| PodDisruptionBudget | `podDisruptionBudget.enabled` and at least two replicas (default) |
| Ingress for `/mcp` and `/.well-known/oauth-protected-resource` | `ingress.enabled` |
| HorizontalPodAutoscaler | `autoscaling.enabled` |
| NetworkPolicy | `networkPolicy.enabled` |
| ServiceAccount | `serviceAccount.create` |
| Image pull Secret | `docker.registry.*` set |

## Configuration settings

Place these settings under the `infinity-rules-mcp` key in your `backingservices` values file.

| Configuration | Usage |
|---|---|
| `enabled` | Set to `true` to deploy the service. Default: `false` |
| `deployment.name` | Name of the Deployment, Service and other resources. It must not be `infinity-rules-mcp-service`. To run two copies in one namespace, give each a different name. Default: `infinity-rules-mcp` |
| `docker.image` | Required. Infinity Rules MCP image with a release-pinned tag or digest. `latest` is rejected. |
| `docker.imagePullPolicy` | Image pull policy. Default: `IfNotPresent` |
| `docker.registry.url`, `docker.registry.username`, `docker.registry.password` | Optional registry credentials. When all three are set, the chart creates an image pull Secret. |
| `docker.imagePullSecretNames` | Existing image pull Secrets in the namespace. |
| `replicas` | Number of pods when autoscaling is disabled. Default: `2` |
| `auth.publicUrl` | Required. External HTTPS URL of the service, host only, for example `https://mcp.example.com`. Clients connect to `<publicUrl>/mcp`. |
| `auth.audiences` | Pega OAuth client IDs whose tokens are accepted, for example your MCP client registration. Quote each ID. The service's built-in public client is also accepted. |
| `allowedHosts` | Required. Pega host names that clients may target with `X-Pega-Host`: exact names or `*.domain`, without a scheme, port or path. |
| `infinityVersion` | Optional default skills version for requests without an `X-Pega-Infinity-Version` header, for example `26-1`. |
| `service.port` | Service port. Default: `80` |
| `service.targetPort` | Container port. Default: `8090` |
| `ingress.enabled` | Create an Ingress for the `auth.publicUrl` host. Default: `false` |
| `ingress.className` | IngressClass name. |
| `ingress.annotations` | Ingress annotations. |
| `ingress.tls.secretName` | TLS Secret for the `auth.publicUrl` host. Leave empty if TLS terminates before the Ingress. |
| `trustStore.secretName` | Secret containing a PKCS12 or JKS trust store for Pega hosts signed by a private certificate authority. It replaces the Java default trust store. |
| `trustStore.key` | Key of the trust store in the Secret. Default: `truststore.p12` |
| `trustStore.passwordKey` | Optional key of the trust store password in the same Secret. |
| `proxy.host`, `proxy.port` | Optional outbound HTTP proxy. |
| `proxy.noProxy` | Hosts that bypass the proxy, as a list. |
| `proxy.credentialsSecret.name` | Optional Secret with proxy credentials. |
| `proxy.credentialsSecret.usernameKey`, `proxy.credentialsSecret.passwordKey` | Keys in that Secret. Defaults: `username`, `password` |
| `autoscaling.enabled` | Create a HorizontalPodAutoscaler. Requires the Kubernetes Metrics Server. Default: `false` |
| `autoscaling.minReplicas`, `autoscaling.maxReplicas` | Replica range. Defaults: `2`, `6` |
| `autoscaling.targetCPUUtilizationPercentage` | Target CPU utilization. Default: `70` |
| `podDisruptionBudget.enabled` | Create a PodDisruptionBudget when at least two replicas run. Default: `true` |
| `podDisruptionBudget.minAvailable` | Minimum available pods. Default: `1` |
| `serviceAccount.create` | Create a ServiceAccount. Default: `false` |
| `serviceAccount.name` | ServiceAccount name. When `create` is `false`, uses an existing ServiceAccount. |
| `serviceAccount.annotations` | ServiceAccount annotations, for example for cloud workload identity. |
| `networkPolicy.enabled` | Create a NetworkPolicy that denies all traffic except the rules below. Requires a CNI that enforces NetworkPolicy. Default: `false` |
| `networkPolicy.ingressFrom` | Required when enabled. NetworkPolicy peers allowed to reach the service, for example the Ingress controller namespace. |
| `networkPolicy.egressTo` | Required when enabled. NetworkPolicy peers the service may call: Pega or your egress proxy. |
| `networkPolicy.egressPorts` | Ports allowed to `egressTo`. Default: TCP `443` |
| `networkPolicy.allowDNS` | Allow DNS on port `53`. Default: `true` |
| `resources` | CPU and memory requests and limits. |
| `podSecurityContext`, `securityContext` | Pod and container security contexts. Defaults follow the Kubernetes restricted profile, with a read-only root file system. |
| `startupProbe`, `readinessProbe`, `livenessProbe` | Probe timing (`periodSeconds`, `failureThreshold`, `timeoutSeconds`). |
| `terminationGracePeriodSeconds` | Pod termination grace period. Default: `90` |
| `podAnnotations`, `podLabels`, `nodeSelector`, `tolerations`, `affinity` | Pod metadata and scheduling. |
| `extraEnv` | Additional environment variables (`name` with `value` or `valueFrom`). Variables that the chart manages, and settings that weaken authentication or TLS, are rejected. |

## Example values file

```yaml
srs:
  enabled: false
  # Required even with SRS disabled: the backingservices chart always renders an SRS NetworkPolicy named after
  # this value, and the default placeholder is not a valid Kubernetes name.
  deploymentName: srs
  srsStorage:
    provisionInternalESCluster: false

infinity-rules-mcp:
  enabled: true
  docker:
    image: "registry.example.com/infinity-rules-skills-mcp:<version>"
    imagePullSecretNames:
      - pega-registry-secret
  auth:
    publicUrl: "https://mcp.example.com"
    audiences:
      - "<mcp-client-id>"
  allowedHosts:
    - pega.example.com
  ingress:
    enabled: true
    className: nginx
    tls:
      secretName: mcp-tls
    annotations:
      nginx.ingress.kubernetes.io/proxy-read-timeout: "300"
      nginx.ingress.kubernetes.io/proxy-send-timeout: "300"
      nginx.ingress.kubernetes.io/proxy-next-upstream: "off"
      nginx.ingress.kubernetes.io/proxy-body-size: "1m"
      nginx.ingress.kubernetes.io/limit-rps: "10"
```

Deploy the chart:

```bash
helm upgrade --install backingservices pega/backingservices \
  --namespace mcp \
  --values mcp-values.yaml \
  --wait --timeout 10m
```

If the release also deploys other backing services, add the `infinity-rules-mcp` block to your existing values file instead.

## Configuring MCP clients

Configure each client with the MCP URL and the Pega host. For example, in Visual Studio Code `mcp.json`:

```json
{
  "servers": {
    "infinity-rules": {
      "type": "http",
      "url": "https://mcp.example.com/mcp",
      "headers": {
        "X-Pega-Host": "https://pega.example.com",
        "X-Pega-App-Alias": "<application-alias>"
      }
    }
  }
}
```

When the client asks for an OAuth client ID, enter the Pega client registration ID that you listed in `auth.audiences`.

`X-Pega-Host` must be a bare HTTPS origin, such as `https://pega.example.com`, without a path such as `/prweb`.

## Ingress and gateway settings

- Terminate TLS for the public host. Never expose the Service directly as `NodePort` or `LoadBalancer`, because it serves plain HTTP.
- Set read and send timeouts of at least 300 seconds. Tool calls can take more than a minute.
- Disable automatic retries of `POST /mcp`, so that a write is not repeated.
- Limit request size and request rate.
- Route only `/mcp` and `/.well-known/oauth-protected-resource`. The chart's Ingress never routes the `/actuator` health endpoints.

## Security and operational notes

- **Authentication** is always on and cannot be disabled in this chart. The service accepts only Pega tokens issued to an accepted OAuth client and validated against an allowed Pega host.
- **Accepted clients:** only the clients in `auth.audiences` and the service's built-in public client. The Autopilot Service's OAuth client is not accepted, because Autopilot does not use this deployment.
- **Hardened pods:** non-root user `1001`, read-only root file system with writable `/tmp` and `/opt/mcp/logs` volumes, all capabilities dropped, `RuntimeDefault` seccomp, and no Kubernetes API token.
- **OpenShift:** set `podSecurityContext.runAsUser`, `runAsGroup` and `fsGroup` to `null` to use the namespace's assigned user range.
- **Secrets:** proxy credentials and the trust store password are read from Kubernetes Secrets. Restart the Deployment after changing a Secret.
- **Health probes** use `/actuator/health/liveness` and `/actuator/health/readiness`. They do not call Pega, so a successful rollout does not prove connectivity to Pega. Verify with an MCP client after installing.

## Troubleshooting

| Symptom | Cause |
|---|---|
| Helm fails with `infinity-rules-mcp: ...` | A required value is missing or invalid. The message names the setting. |
| Install fails with an invalid name `YOUR_SRS_DEPLOYMENT_NAME-networkpolicy` | Set `srs.deploymentName`, as in the example values file. |
| `401` after signing in | The token was issued to a client that is not in `auth.audiences`, or by a different Pega host than `X-Pega-Host`. The service checks the token before `X-Pega-Host`, so every request without a valid token returns `401`. |
| `400 missing_pega_host` | The request has a valid token but no `X-Pega-Host` header. |
| `403 pega_host_rejected` | The request has a valid token, but `X-Pega-Host` is not a bare HTTPS origin, for example it uses `http://` or includes a path such as `/prweb`, or its host is not in `allowedHosts`. |
| TLS or certificate errors in the logs | Pega uses a private certificate authority. Configure `trustStore`. |
| Pods never become ready | Check `kubectl logs`. The image must contain infinity-rules-mcp 0.7.17 or later for the health endpoints. |
