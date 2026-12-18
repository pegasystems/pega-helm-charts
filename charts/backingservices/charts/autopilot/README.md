# Autopilot Service Helm chart

The Pega `Autopilot Service` backing service provides GenAI capabilities for Pega Platform in client-managed cloud and on-premises deployments. This chart deploys the service as an external backing service that connects directly to supported LLM providers without requiring the Pega GenAI Hub gateway. The chart also supports optional OAuth authentication between Pega Platform and the Autopilot Service, a deployment-scoped model list through a bundled or external ConfigMap, and custom OpenAI-compatible providers.

## Configuring a backing service with your Pega environment

You can deploy the Autopilot Service in the `pega` namespace or in a separate namespace. After deployment, configure the service endpoint in Pega Platform so that the platform can route Autopilot requests to the backing service.

## Pega GenAI feature support matrix

| Pega Platform version | GenAI Connect | GenAI Coach | GenAI Agent | AI Assistant
|---|:---:|:---:|:---:|:---:|
| 24.2 | Yes | No | No | No |
| 24.2.4 | Yes | Yes | No | No |
| 25.1.1 (`HFIX-C4307` required) | Yes | Yes | Yes | No |
| 25.1.2 + | Yes | Yes | Yes | No |
| 26+ | Yes | Yes | Yes | Yes |

## Autopilot Service Docker image

Use Docker image version `2.49.0` for both the Autopilot Service and the Infinity Rules MCP Service, which supports the AI Assistant feature. For instructions on downloading Pega Docker images, see [Downloading Docker images](https://docs.pega.com/bundle/platform/page/platform/deployment/client-managed-cloud/downloading-docker-images.html#con-downloading-docker-images).

## Supported LLM providers

| Provider | Authentication Methods |
|---|---|
| Azure OpenAI | API Key, Existing Secret |
| AWS Bedrock | Access Key/Secret, Existing Secret |
| Google Vertex AI | Service Account JSON (base64-encoded), Existing Secret |
| Custom OpenAI-compatible | API Key (inline or existing Secret) |

## Autopilot Service configuration

The `values.yaml` file defines the deployment, networking, authentication, provider credentials, and model-list settings for the Autopilot Service.

### Configuration settings

| Configuration | Usage |
|---|---|
| `enabled` | Set this parameter to `true` to deploy the Autopilot Service as a backing service. |
| `deployment.name` | Specify the deployment name. The chart prefixes Autopilot resources with this value. Default: `autopilot` |
| `docker.registry.url` | Specify the image registry URL. |
| `docker.registry.username` | Specify the image registry username. |
| `docker.registry.password` | Specify the image registry password. |
| `docker.imagePullSecretNames` | Specify an array of existing image pull Secrets to use when pulling images. |
| `docker.autopilot.image` | Specify the Autopilot Service image and tag. |
| `docker.autopilot.imagePullPolicy` | Specify the Autopilot Service image pull policy. Default: `IfNotPresent` |
| `docker.infinityRulesMcp.image` | Specify the Infinity Rules MCP Service image and tag. Required when `infinityRulesMcp.enabled` is `true`. |
| `docker.infinityRulesMcp.imagePullPolicy` | Specify the Infinity Rules MCP Service image pull policy. Default: `IfNotPresent` |
| `replicas` | Specify the number of Autopilot pods. Default: `2` |
| `resources` | Define CPU and memory requests and limits for the Autopilot container. |
| `service.port` | Specify the Kubernetes Service port. Default: `80` |
| `service.targetPort` | Specify the container port exposed by the service. Default: `8080` |
| `service.serviceType` | Specify the Kubernetes Service type. Default: `ClusterIP` |
| `enableGenaiHub` | Leave this parameter as `false` for client-managed cloud or on-premises deployments that connect directly to providers. Set it to `true` only when requests must be routed through the Pega GenAI Hub gateway. |
| `authEnabled` | Set this parameter to `true` to require OAuth bearer tokens from Pega Platform. Default: `false` |
| `oauthPublicKeyURL` | Specify the identity provider public key endpoint used to validate incoming bearer tokens. This value is required when `authEnabled` is `true`. |
| `isInternalDeployment` | Leave this parameter as `false` for client-managed cloud or on-premises deployments. |
| `modelProviders` | Specify a comma-separated list of providers to expose, such as `"Azure,Vertex,Bedrock"`. If this value is empty, the service relies on the configured credentials and model list. For FedRAMP or PCFG environments, set `"Bedrock"` as the provider. |
| `awsRegion` | Specify the AWS region used by Bedrock. Default: `us-east-1` |
| `vcs.gatewayDefaultModel` | Default model used by the AI Assistant. |
| `vcs.githubCopilotBaseUrl` | GitHub Copilot models base URL used by the AI Assistant. |
| `vcs.openaiBaseUrl` | OpenAI base URL used by the AI Assistant. |
| `vcs.anthropicBaseUrl` | Anthropic base URL used by the AI Assistant. |
| `vcs.infinityRulesMcpUrl` | Infinity Rules MCP URL used by the AI Assistant. |
| `infinityRulesMcp.enabled` | Set this parameter to `true` to deploy the optional Infinity Rules MCP Service in the same namespace as Autopilot. Default: `false` |
| `infinityRulesMcp.replicas` | Specify the number of Infinity Rules MCP Service pods. Default: `2` |
| `infinityRulesMcp.service.port` | Specify the Infinity Rules MCP Kubernetes Service port. Default: `80` |
| `infinityRulesMcp.service.targetPort` | Specify the Infinity Rules MCP container port. Default: `8090` |
| `infinityRulesMcp.service.serviceType` | Specify the Infinity Rules MCP Kubernetes Service type. Default: `ClusterIP` |
| `infinityRulesMcp.resources` | Define CPU and memory requests and limits for the Infinity Rules MCP container. |
| `autopilot.proxy.httpProxy` | Optional `HTTP_PROXY` value for the Autopilot container. |
| `autopilot.proxy.httpsProxy` | Optional `HTTPS_PROXY` value for the Autopilot container. |
| `autopilot.proxy.noProxy` | Optional comma-separated `NO_PROXY` value for the Autopilot container. |
| `infinityRulesMcp.proxy.httpProxyHost` | Optional `HTTP_PROXY_HOST` value for the Infinity Rules MCP container. |
| `infinityRulesMcp.proxy.httpProxyPort` | Optional `HTTP_PROXY_PORT` value for the Infinity Rules MCP container. |
| `infinityRulesMcp.proxy.httpProxyUsername` | Optional `HTTP_PROXY_USERNAME` value for the Infinity Rules MCP container. |
| `infinityRulesMcp.proxy.httpProxyPassword` | Optional `HTTP_PROXY_PASSWORD` value for the Infinity Rules MCP container. |
| `infinityRulesMcp.proxy.noProxy` | Optional pipe-separated `NO_PROXY` value for the Infinity Rules MCP container. |
| `affinity` | Define pod affinity rules. |
| `tolerations` | Define pod tolerations. |

### AI Assistant settings

The `vcs` settings configure the AI Assistant environment variables in the
Autopilot container. The values keys use Helm-friendly names, while the
rendered environment variable names remain unchanged.

```yaml
vcs:
  gatewayDefaultModel: "bedrock/anthropic/claude-sonnet-4-6/v1"
  githubCopilotBaseUrl: "https://api.githubcopilot.com"
  openaiBaseUrl: "https://api.openai.com/v1"
  anthropicBaseUrl: "https://api.anthropic.com/v1"
  infinityRulesMcpUrl: "http://infinity-rules-mcp-service/mcp"
```

These values render as `VCS_GATEWAY_DEFAULT_MODEL`,
`VCS_GITHUB_MODELS_BASE_URL`, `VCS_OPENAI_BASE_URL`,
`VCS_ANTHROPIC_BASE_URL`, and `VCS_INFINITY_RULES_MCP_URL`.

### Proxy configuration

Proxy environment variables are optional and are configured independently for
the Autopilot and Infinity Rules MCP containers. Supply proxy credentials through
your deployment-specific values file rather than the chart defaults.

```yaml
autopilot:
  proxy:
    httpProxy: "http://<username>:<password>@<proxy-host>:<proxy-port>"
    httpsProxy: "http://<username>:<password>@<proxy-host>:<proxy-port>"
    noProxy: "localhost,127.0.0.1,::1,.svc,.cluster.local"

infinityRulesMcp:
  proxy:
    httpProxyHost: "<proxy-host>"
    httpProxyPort: "<proxy-port>"
    httpProxyUsername: "<username>"
    httpProxyPassword: "<password>"
    noProxy: "localhost|127.0.0.1|::1|.svc|.cluster.local"
```

The Autopilot service requires comma-separated `NO_PROXY` entries, while the
Infinity Rules MCP service requires pipe-separated entries.

Both service containers are configured to run without root privileges by
default. The Autopilot container uses the non-root user defined by its image,
while the Infinity Rules MCP container uses UID/GID `1001`, matching its
Dockerfile. Both containers also drop Linux capabilities and disable privilege
escalation. The root filesystem remains writable by default because Autopilot
uses `/tmp/autopilot/models-cache` and `/lean/prometheus/metrics` at runtime.

The security settings can be overridden independently when required:

```yaml
securityContext:
  runAsNonRoot: true
  allowPrivilegeEscalation: false
  capabilities:
    drop:
      - ALL
  seccompProfile:
    type: RuntimeDefault

infinityRulesMcp:
  securityContext:
    runAsNonRoot: true
    runAsUser: 1001
    runAsGroup: 1001
    allowPrivilegeEscalation: false
    capabilities:
      drop:
        - ALL
    seccompProfile:
      type: RuntimeDefault
```

For Autopilot, proxy credentials are embedded in the `httpProxy` and
`httpsProxy` URLs when authentication is required. For example:

```yaml
autopilot:
  proxy:
    httpProxy: "http://<username>:<password>@<proxy-host>:<proxy-port>"
    httpsProxy: "http://<username>:<password>@<proxy-host>:<proxy-port>"
```

## Infinity Rules MCP Service

The chart can optionally deploy the Infinity Rules MCP Service in the same namespace as the Autopilot Service. When the service is enabled, Autopilot communicates with it through the internal Kubernetes service endpoint `http://infinity-rules-mcp-service/mcp`.

The Autopilot pod is always configured with `VCS_INFINITY_RULES_MCP_URL=http://infinity-rules-mcp-service/mcp`. If `infinityRulesMcp.enabled` is `false`, the MCP Deployment, Service, and PodDisruptionBudget are not rendered. If you enable the MCP service later, the existing Autopilot URL configuration already points to the service name.

```yaml
autopilot:
  enabled: true

  docker:
    infinityRulesMcp:
      image: "YOUR_REGISTRY_URL/infinity-rules-mcp:YOUR_TAG"
      imagePullPolicy: IfNotPresent

  infinityRulesMcp:
    enabled: true
```

## Provider credentials

The Autopilot Service supports two credential patterns for Azure OpenAI, AWS Bedrock, and Google Vertex AI.

### Option 1: Inline credentials

Specify provider credentials directly in your values file. When you use inline credentials, the chart automatically creates a Kubernetes Secret named `<deployment.name>-provider-credentials`.

| Configuration | Usage |
|---|---|
| `azure.endpoint` | Azure OpenAI endpoint URL, for example `https://YOUR_AZURE_RESOURCE.openai.azure.com/`. |
| `azure.apiKey` | Azure OpenAI API key. |
| `azure.apiVersion` | Azure OpenAI API version. Default: `2024-10-21` |
| `aws.accessKeyId` | AWS access key ID for Bedrock. |
| `aws.secretAccessKey` | AWS secret access key for Bedrock. |
| `aws.sessionToken` | Optional AWS session token for temporary credentials. |
| `vertex.credentials` | Base64-encoded Google service account JSON. The `project_id` is automatically extracted from the JSON. |
| `vertex.location` | Vertex AI location. Default: `us-central1` |

```yaml
autopilot:
  enabled: true
  azure:
    endpoint: "https://YOUR_AZURE_RESOURCE.openai.azure.com/"
    apiKey: "YOUR_AZURE_OPENAI_API_KEY"
  aws:
    accessKeyId: "YOUR_AWS_ACCESS_KEY_ID"
    secretAccessKey: "YOUR_AWS_SECRET_ACCESS_KEY"
    sessionToken: ""
  vertex:
    credentials: "YOUR_BASE64_ENCODED_VERTEX_SERVICE_ACCOUNT_JSON"
    location: "us-central1"
```

#### Updating inline credentials after deployment

When credentials change, run `helm upgrade` with the updated values file. The chart automatically re-encodes and replaces the Kubernetes Secret:

```bash
helm upgrade <RELEASE-NAME> <CHART-PATH> \
  --namespace <NAMESPACE> \
  -f <VALUES-FILE> \
  --wait --timeout 5m
```

> **Do not manually patch the Secret when using inline credentials.** The chart uses `b64enc` to encode values into the Secret. Patching the Secret directly can cause double base64 encoding and result in invalid credentials.

### Option 2: Existing Kubernetes Secret

Use a Secret that you create and manage outside of this chart. Set `providerCredentialsSecret` to the name of your Secret. The Secret should contain keys that match the environment variable names used by the service.

| Configuration | Usage |
|---|---|
| `providerCredentialsSecret` | Name of an existing Kubernetes Secret that contains provider credentials. When set, inline credentials are ignored. |

The Secret can contain credentials for all providers in a single Secret. Only the keys that are relevant to the providers you are using need to be present. All keys are mounted as `optional: true`, so missing keys are silently ignored.

| Key | Provider | Description |
|---|---|---|
| `AZURE_ENDPOINT` | Azure OpenAI | Azure OpenAI endpoint URL |
| `AZURE_OPENAI_KEY` | Azure OpenAI | Azure OpenAI API key |
| `AWS_ACCESS_KEY_ID` | AWS Bedrock | AWS access key ID |
| `AWS_SECRET_ACCESS_KEY` | AWS Bedrock | AWS secret access key |
| `AWS_SESSION_TOKEN` | AWS Bedrock | Optional AWS session token |
| `VERTEX_AUTH` | Google Vertex AI | Base64-encoded Google service account JSON. The Autopilot Service base64-decodes this value itself, so the Secret must contain the base64 string rather than the raw JSON. |

```yaml
autopilot:
  enabled: true
  providerCredentialsSecret: "autopilot-provider-credentials"
```

Create the Secret with credentials for all providers that you intend to use. For `VERTEX_AUTH`, pass the base64-encoded JSON so the pod receives the encoded string the service expects:

```bash
kubectl create secret generic autopilot-provider-credentials \
  --namespace <NAMESPACE> \
  --from-literal=AZURE_ENDPOINT="https://YOUR_AZURE_RESOURCE.openai.azure.com/" \
  --from-literal=AZURE_OPENAI_KEY="YOUR_AZURE_OPENAI_API_KEY" \
  --from-literal=AWS_ACCESS_KEY_ID="YOUR_AWS_ACCESS_KEY_ID" \
  --from-literal=AWS_SECRET_ACCESS_KEY="YOUR_AWS_SECRET_ACCESS_KEY" \
  --from-literal=AWS_SESSION_TOKEN="YOUR_AWS_SESSION_TOKEN" \
  --from-literal=VERTEX_AUTH="$(base64 -w0 /path/to/gcp-service-account.json)"
```

You can also create the Secret from a YAML manifest to manage it in source control. For `VERTEX_AUTH`, put the base64-encoded JSON string directly in `stringData`:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: autopilot-provider-credentials
  namespace: <NAMESPACE>
type: Opaque
stringData:
  AZURE_ENDPOINT: "https://YOUR_AZURE_RESOURCE.openai.azure.com/"
  AZURE_OPENAI_KEY: "YOUR_AZURE_OPENAI_API_KEY"
  AWS_ACCESS_KEY_ID: "YOUR_AWS_ACCESS_KEY_ID"
  AWS_SECRET_ACCESS_KEY: "YOUR_AWS_SECRET_ACCESS_KEY"
  AWS_SESSION_TOKEN: "YOUR_AWS_SESSION_TOKEN"   # omit if not using temporary credentials
  VERTEX_AUTH: "YOUR_BASE64_ENCODED_VERTEX_SERVICE_ACCOUNT_JSON"  # base64 encode the JSON file: base64 -w0 gcp-service-account.json
```

#### Updating a credentials Secret after deployment

When credentials change, patch the existing Secret directly and restart the pod to pick up the new values:

```bash
# Replace the Secret with updated values
kubectl create secret generic autopilot-provider-credentials \
  --namespace <NAMESPACE> \
  --from-literal=AZURE_ENDPOINT="https://YOUR_AZURE_RESOURCE.openai.azure.com/" \
  --from-literal=AZURE_OPENAI_KEY="YOUR_AZURE_OPENAI_API_KEY" \
  --from-literal=AWS_ACCESS_KEY_ID="YOUR_AWS_ACCESS_KEY_ID" \
  --from-literal=AWS_SECRET_ACCESS_KEY="YOUR_AWS_SECRET_ACCESS_KEY" \
  --from-literal=AWS_SESSION_TOKEN="YOUR_AWS_SESSION_TOKEN" \
  --from-literal=VERTEX_AUTH="$(base64 -w0 /path/to/gcp-service-account.json)" \
  --dry-run=client -o yaml | kubectl apply -f -

# Restart the pod to pick up the updated Secret
kubectl rollout restart deployment/<DEPLOYMENT-NAME> -n <NAMESPACE>
kubectl rollout status deployment/<DEPLOYMENT-NAME> -n <NAMESPACE> --timeout=120s
```

## Model list configuration

The Autopilot Service uses a model list to determine which models are available and how requests are routed to each provider. When a model list is mounted by the chart, the container receives it through the `LOCAL_MODELS_FILE` environment variable at `/config/models.json`. The `model_id` field format differs by provider.

### Building model list

#### For Azure OpenAI and Vertex AI

- **`name`** must match the deployment name as it appears in the LLM provider console (for example, the Azure OpenAI Studio deployment name or the Vertex AI model ID shown in Model Garden). This value is used as the display name and routing key.
- **`model_path`** must be provided as an array of API endpoint paths relative to the provider base URL. For Azure OpenAI, the path embeds the Azure portal deployment name (for example, `["/openai/deployments/gpt-5/chat/completions"]`). For Vertex AI, it embeds the model identifier (for example, `["/google/deployments/gemini-2.5-pro/chat/completions"]`).

#### For AWS Bedrock

- **`model_id`** must be the exact model ID as shown in the AWS Bedrock console, including the cross-region inference prefix and version suffix (for example, `us.anthropic.claude-3-7-sonnet-20250219-v1:0`, `us.amazon.nova-pro-v1:0`, `amazon.titan-embed-text-v2:0`).

### Option 1: Bundled models file (recommended)

By default, the chart creates a ConfigMap from `files/default-models.json` during `helm install` or `helm upgrade`.

| Configuration | Usage |
|---|---|
| `deployModelsConfigMap` | Set to `true` to create a ConfigMap from the bundled `files/default-models.json` file. Default: `true` |

```yaml
autopilot:
  enabled: true
  deployModelsConfigMap: true
```

To customize the default model list before deployment, edit `files/default-models.json` in the chart directory.

#### Updating the bundled model list after deployment

After you edit `files/default-models.json`, apply the changes to the running deployment without a full `helm upgrade`:

```bash
# Update the ConfigMap from the bundled file
kubectl create configmap autopilot-models \
  --namespace <NAMESPACE> \
  --from-file=models.json=./files/default-models.json \
  --dry-run=client -o yaml | kubectl apply -f -

# Restart the pod to pick up the new ConfigMap
kubectl rollout restart deployment/<DEPLOYMENT-NAME> -n <NAMESPACE>
kubectl rollout status deployment/<DEPLOYMENT-NAME> -n <NAMESPACE> --timeout=120s
```

### Option 2: Existing ConfigMap

Use a ConfigMap that you create and manage outside of this chart. The ConfigMap must include a `models.json` key.

| Configuration | Usage |
|---|---|
| `customModels.existingConfigMap` | Name of an existing ConfigMap that contains `models.json`. |

```yaml
autopilot:
  enabled: true
  deployModelsConfigMap: false
  customModels:
    existingConfigMap: "autopilot-models"
```

Create the ConfigMap:

```bash
kubectl create configmap autopilot-models \
  --namespace <NAMESPACE> \
  --from-file=models.json=./my-models.json
```

#### Updating a model list ConfigMap after deployment

When the contents of your external ConfigMap change, re-apply it and restart the pod:

```bash
# Re-apply the updated ConfigMap
kubectl create configmap autopilot-models \
  --namespace <NAMESPACE> \
  --from-file=models.json=./my-models.json \
  --dry-run=client -o yaml | kubectl apply -f -

# Restart the pod to pick up the updated ConfigMap
kubectl rollout restart deployment/<DEPLOYMENT-NAME> -n <NAMESPACE>
kubectl rollout status deployment/<DEPLOYMENT-NAME> -n <NAMESPACE> --timeout=120s
```

### Option 3: Inline model list

Specify the JSON content directly in `values.yaml`. The chart creates a ConfigMap from the inline content.

| Configuration | Usage |
|---|---|
| `customModels.inline` | JSON string containing the model list. |

```yaml
autopilot:
  enabled: true
  deployModelsConfigMap: false
  customModels:
    inline: |
      [
        {
          "provider": "azure",
          "creator": "openai",
          "model_name": "GPT-5",
          "model_mapping_id": "gpt-5-2025-08-07",
          "name": "gpt-5-2025-08-07",
          "model_id": "gpt-5-2025-08-07",
          "input_tokens": 400000,
          "output_tokens": 128000,
          "type": "chat_completion",
          "version": "2025-08-07",
          "model_path": ["/openai/deployments/gpt-5-2025-08-07/chat/completions"],
          "supported_capabilities": {
            "streaming": true,
            "functions": true,
            "json_mode": true
          }
        }
      ]
```

If you set `deployModelsConfigMap: false` and do not provide `customModels.existingConfigMap` or `customModels.inline`, the service uses its built-in model list.

### Model JSON format

| Field | Required | Description |
|---|---|---|
| `provider` | Yes | Provider name: `azure`, `bedrock`, `vertex`, or `custom`. |
| `creator` | Yes | Model creator, for example `openai`, `anthropic`, `google`, or `amazon`. |
| `model_name` | Yes | Display name for the model. |
| `name` | Yes | Routing name used by the Autopilot Service. For Azure OpenAI and Vertex AI, this value must match the deployment name shown in the provider console. |
| `model_id` | Yes | Provider-native model identifier. For Azure OpenAI and Vertex AI, use the deployment name as shown in the provider console. For AWS Bedrock, use the exact model ID from the AWS Bedrock console, including any cross-region prefix or version suffix. |
| `model_mapping_id` | Yes | Deployment or provider-specific identifier used to build `model_path` entries. |
| `model_path` | Yes | Array of API endpoint paths used by the service to reach the provider API. For Azure OpenAI, use `["/openai/deployments/<model_mapping_id>/chat/completions"]`. For Vertex AI, use `["/google/deployments/<model_mapping_id>/chat/completions"]`. For Bedrock, use `["/anthropic/deployments/<model_mapping_id>/converse", "/anthropic/deployments/<model_mapping_id>/converse-stream"]` (adjust the creator prefix to match the model creator). |
| `type` | Yes | Model type, for example `chat_completion`, `embedding`, or `image`. |
| `version` | Yes | Model version string. |
| `input_tokens` | No | Maximum supported input tokens. |
| `output_tokens` | No | Maximum supported output tokens. |
| `supported_capabilities` | No | Object that describes supported capabilities such as streaming, function calling, or multimodal support. |
| `parameters` | No | Object that describes tunable model parameters, such as `temperature`, `top_p`, or `max_tokens`. |

## Default fast and smart models

The `fast` and `smart` default models are defined explicitly in a dedicated `default_models` section at the top level of the models JSON file.

The `default_models` section contains two keys — `fast` and `smart` — each holding the full model object of the intended default:

```json
{
  "models": [
    {
      "provider": "azure",
      "creator": "openai",
      "model_name": "GPT-4.1",
      "name": "gpt-4.1-2025-04-14",
      "model_id": "gpt-4.1-2025-04-14",
      "version": "2025-04-14",
      "type": "chat_completion",
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {"streaming": true}
    }
  ],
  "default_models": {
    "fast": {
      "provider": "azure",
      "creator": "openai",
      "model_name": "GPT-4.1",
      "name": "gpt-4.1-2025-04-14",
      "model_id": "gpt-4.1-2025-04-14",
      "version": "2025-04-14",
      "type": "chat_completion",
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {"streaming": true}
    },
    "smart": {
      "provider": "azure",
      "creator": "openai",
      "model_name": "GPT-4.1",
      "name": "gpt-4.1-2025-04-14",
      "model_id": "gpt-4.1-2025-04-14",
      "version": "2025-04-14",
      "type": "chat_completion",
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {"streaming": true}
    }
  }
}
```

To change which models serve as defaults, update the `default_models.fast` and `default_models.smart` entries in your models JSON file to the desired model objects. The model referenced must also be present in the `models` array.

## Liveness and readiness probes

The Autopilot Service uses liveness and readiness probes on the `/v1/health` endpoint. Configure probes as part of a `livenessProbe` or `readinessProbe` configuration.

| Parameter | Description | Default `livenessProbe` | Default `readinessProbe` |
|---|---|---|---|
| `initialDelaySeconds` | Number of seconds to wait before starting probes. | `10` | `10` |
| `timeoutSeconds` | Probe timeout in seconds. | `10` | `10` |
| `periodSeconds` | Probe interval in seconds. | `10` | `10` |
| `successThreshold` | Minimum consecutive successes required after a failure. | `1` | `1` |
| `failureThreshold` | Number of failures before Kubernetes marks the probe as failed. | `3` | `3` |

Example:

```yaml
livenessProbe:
  initialDelaySeconds: 10
  timeoutSeconds: 10
  periodSeconds: 10
  successThreshold: 1
  failureThreshold: 3
readinessProbe:
  initialDelaySeconds: 10
  timeoutSeconds: 10
  periodSeconds: 10
  successThreshold: 1
  failureThreshold: 3
```

## Ingress

To expose the Autopilot Service outside the cluster, enable ingress.

| Configuration | Usage |
|---|---|
| `ingress.enabled` | Leave as `false` unless you need to expose the Autopilot Service outside the cluster. |
| `ingress.domain` | Specify the ingress host name. |
| `ingress.ingressClassName` | Specify the ingress class name. |
| `ingress.tls.enabled` | Set to `true` to enable TLS termination at the ingress. |
| `ingress.tls.secretName` | Specify the Kubernetes Secret that stores the TLS certificate. |
| `ingress.annotations` | Specify additional annotations for the ingress. |

```yaml
ingress:
  enabled: true
  domain: "autopilot.example.com"
  ingressClassName: "nginx"
  tls:
    enabled: true
    secretName: "autopilot-tls-secret"
  annotations:
    nginx.ingress.kubernetes.io/proxy-body-size: "10m"
```

## Connecting Pega Platform to the Autopilot Service

After you deploy the Autopilot Service, configure Pega Platform to use the service URL using Dynamic System Setting (DSS) or `prconfig.xml`.

> If both methods are configured, `prconfig.xml` takes precedence over the DSS.

### Option 1: Dynamic System Setting (DSS)

1. Log in to Pega Platform as an administrator.
2. Navigate to **Records > SysAdmin > Dynamic System Settings** and create a new DSS with the following values:

| Field | Value |
|---|---|
| Owning Ruleset | `Pega-Engine` |
| Setting Purpose | `prconfig/services/genai/autopilot/servicebaseurl/default` |
| Value | `http://<service-name>.<namespace>.svc.cluster.local:<service-port>/` |

3. Replace `<service-name>` with the Autopilot Service name (default: `autopilot`) and `<namespace>` with the Kubernetes namespace where the service is deployed.
4. Save the DSS.

**Example:** If the Autopilot Service is deployed with the default name `autopilot` in the `autopilot` namespace:

```text
http://autopilot.autopilot.svc.cluster.local/
```

5. Restart Pega Platform nodes for the DSS change to take effect.

### Option 2: `prconfig.xml`

Add the Autopilot Service URL directly to `charts/pega/config/deploy/prconfig.xml` in the Pega Helm charts repository:

```xml
<env name="services/genai/autopilot/servicebaseurl" value="http://<service-name>.<namespace>.svc.cluster.local:<service-port>/"/>
```

Example:

```xml
<env name="services/genai/autopilot/servicebaseurl" value="http://autopilot.autopilot.svc.cluster.local/"/>
```

After you edit `prconfig.xml`, apply the change with a `helm upgrade` followed by a rollout restart:

```bash
helm upgrade pega <PEGA-CHART-PATH> -f my-values.yaml -n <PEGA-NAMESPACE>
kubectl rollout restart statefulset/<PEGA-DEPLOYMENT-NAME> -n <PEGA-NAMESPACE>
```

A restart of Pega Platform is required whenever the `prconfig.xml` entry is added or changed.

## OAuth authentication between Pega Platform and the Autopilot Service

You can enable OAuth authentication to secure requests between Pega Platform and the Autopilot Service using an Identity Provider (IdP). The Autopilot Service only supports the `private_key_jwt` authentication type.

### How it works

- Pega Platform obtains a bearer token from your IdP using an OAuth 2.0 `client_credentials` grant.
- The token is attached as an `Authorization: Bearer <token>` header on every request to the Autopilot Service.
- The Autopilot Service validates incoming tokens against the IdP public key endpoint (`oauthPublicKeyURL`).

### Scopes

The Autopilot Service does not require any OAuth scopes. Leave `autopilot.autopilotAuth.scopes` empty (or omit it entirely) when configuring the Pega chart.

### Autopilot Service configuration in the backingservices chart

Enable auth on the Autopilot Service and set the IdP public key URL so it can validate incoming tokens:

| Parameter | Description | Default |
|---|---|---|
| `authEnabled` | Enables token validation on incoming requests to the Autopilot Service. | `false` |
| `oauthPublicKeyURL` | URL of the IdP public key endpoint used to verify bearer tokens. Required when `authEnabled` is `true`. | `""` |

```yaml
autopilot:
  enabled: true
  authEnabled: true
  oauthPublicKeyURL: "https://YOUR_IDP_HOST/oauth2/v1/keys"
```

### Pega Platform configuration in the `pega` chart

Configure the Pega chart to mint tokens and attach them to Autopilot requests. The Autopilot Service URL itself is configured via a DSS or `prconfig.xml` (see [Connecting Pega Platform to the Autopilot Service](#connecting-pega-platform-to-the-autopilot-service)) — no URL parameter is needed in the `pega` chart.

| Parameter | Description | Default |
|---|---|---|
| `autopilot.autopilotAuth.enabled` | Enables OAuth token minting on the Pega Platform side. | `false` |
| `autopilot.autopilotAuth.url` | URL of the OAuth service endpoint to obtain a token. | `""` |
| `autopilot.autopilotAuth.clientId` | OAuth client ID. | `""` |
| `autopilot.autopilotAuth.authType` | Authentication type. Only `private_key_jwt` is supported. | `"private_key_jwt"` |
| `autopilot.autopilotAuth.privateKey` | Base64-encoded PKCS8 private key. | `""` |
| `autopilot.autopilotAuth.privateKeyAlgorithm` | Algorithm for the private key. Allowed values: `RS256`, `RS384`, `RS512`, `ES256`, `ES384`, `ES512`. Default: `RS256` | `""` |
| `autopilot.autopilotAuth.scopes` | OAuth scopes to request. The Autopilot Service does not require any scopes — leave this empty. | `""` |
| `autopilot.autopilotAuth.external_secret_name` | Name of an existing Kubernetes Secret containing the key (key: `AUTOPILOT_OAUTH_PRIVATE_KEY`). When set, `privateKey` is ignored and no Secret is created by the chart. | `""` |

```yaml
autopilot:
  autopilotAuth:
    enabled: true
    url: "https://YOUR_IDP_HOST/oauth2/v1/token"
    clientId: "YOUR_CLIENT_ID"
    authType: "private_key_jwt"
    privateKey: "YOUR_BASE64_ENCODED_PKCS8_PRIVATE_KEY"
    privateKeyAlgorithm: "RS256"
    scopes: ""   # no scopes required for Autopilot
```

### Using an existing Secret for the private key

To avoid placing the private key directly in `values.yaml`, create a Kubernetes Secret beforehand and reference it:

```bash
kubectl create secret generic autopilot-auth-secret \
  --namespace <PEGA-NAMESPACE> \
  --from-literal=AUTOPILOT_OAUTH_PRIVATE_KEY="YOUR_BASE64_ENCODED_PKCS8_PRIVATE_KEY"
```

Then reference the Secret in the `pega` chart:

```yaml
autopilot:
  autopilotAuth:
    enabled: true
    external_secret_name: "autopilot-auth-secret"
```

### Shared credentials with SRS and token-minting precedence

Pega Platform uses a single set of `SERV_AUTH_*` environment variables to mint bearer tokens for backing services. When both SRS auth (`pegasearch.srsAuth`) and Autopilot auth (`autopilot.autopilotAuth`) are enabled at the same time, **the SRS credentials take precedence** and are used to mint tokens sent to both SRS and the Autopilot Service.

This means:

- Both SRS and Autopilot can share the same IdP client application and credentials.
- You do not need separate client registrations for each backing service if both are pointed at the same IdP authorization server.
- If only `autopilot.autopilotAuth` is enabled (SRS auth is disabled), the Autopilot credentials are used to mint tokens.
- If both are enabled and the credentials differ, the SRS credentials win — the Autopilot-specific credentials are not used for token minting.

In practice, configure both backing services to trust the same IdP public key endpoint and issue tokens from the same client application. The recommended setup when both services are deployed together:

```yaml
pegasearch:
  srsAuth:
    enabled: true
    url: "https://YOUR_IDP_HOST/oauth2/v1/token"
    clientId: "YOUR_SHARED_CLIENT_ID"
    authType: "private_key_jwt"
    privateKey: "YOUR_BASE64_ENCODED_PKCS8_PRIVATE_KEY"
autopilot:
  autopilotAuth:
    enabled: true
    url: "https://YOUR_IDP_HOST/oauth2/v1/token"
    clientId: "YOUR_SHARED_CLIENT_ID"
    privateKey: "YOUR_BASE64_ENCODED_PKCS8_PRIVATE_KEY"
    scopes: ""   # Autopilot requires no scopes
```

Because SRS takes precedence, the token sent to Autopilot is minted using the SRS credentials above. Both services must therefore trust tokens issued for the same client.

## Custom OpenAI-compatible providers

The Autopilot Service supports OpenAI-compatible providers (such as OpenRouter, private LLM servers, or other hosted endpoints) through the `customOpenAI` section. Each provider is identified by a `creator` value that maps to environment variables and to the `creator` field in the model JSON.

### Choose the authentication method

There are three supported configuration patterns. Choose one based on how the
upstream endpoint authenticates Autopilot:

- **Provider API key** — Autopilot sends a static API key directly to the
  OpenAI-compatible endpoint. This is the existing `customOpenAI.providers`
  configuration and remains suitable for providers that issue API keys.
- **OAuth 2.0 client credentials** — Autopilot authenticates to the
  authorization server using `private_key_jwt`, `client_secret_basic`, or
  `client_secret_post`, obtains an access token, and sends it to the API as a
  bearer token.
- **OAuth 2.0 password grant** — when an authorization server requires a
  service-user credential flow, Autopilot can submit the configured client ID,
  client secret, username, and password to obtain an access token. Use this only
  when the authorization server explicitly supports and approves this grant.

For OAuth client authentication, the chart and Autopilot support:

- `private_key_jwt` — signs a short-lived JWT client assertion with an RSA
  private key registered with the authorization server.
- `client_secret_basic` — sends the client ID and secret using HTTP Basic
  authentication to the token endpoint. Prefer this over sending the secret in
  the request body when the authorization server supports both.
- `client_secret_post` — sends the client ID and secret as token-request form
  fields. Use it when required by the authorization server.
- `none` — no client authentication; only use when the authorization server
  explicitly permits a public client for the selected grant.

These settings control **how Autopilot authenticates to the token endpoint**.
They do not determine the access-token format. The authorization server returns
an `access_token` (not necessarily a JWT and not an ID token). If the target API
validates tokens locally with JWKS, configure the authorization
server to issue a JWT access token with the expected issuer, audience, and
scopes. Opaque access tokens generally require token introspection at the API
instead.

### Shared OAuth behavior

When Autopilot calls an OpenAI-compatible endpoint protected by OAuth, configure
the endpoint as a custom provider and attach an OAuth profile. The profile is
used for calls from Autopilot to that provider; it is separate from optional
authentication on requests coming into Autopilot.

The request flow is:

1. A Pega request selects a model whose `creator` matches a configured custom
   provider.
2. Before the provider call, Autopilot obtains an access token from the
   configured OAuth token endpoint if no valid cached token is available.
3. Autopilot sends the OpenAI-compatible request with
   `Authorization: Bearer <access_token>`.
4. The gateway validates the token and forwards/transforms the request as
   configured by that gateway.
5. Autopilot reuses the cached token while valid and requests another token
   before its expiry, using the configured refresh buffer. Autopilot does not
   rely on an OAuth refresh token for these profiles; it obtains a new access
   token using the configured grant and credentials.

Choose the client-authentication method and grant type supported by your
authorization server. For `client_secret_basic`, `client_secret_post`, and
`private_key_jwt`, the token response has the same OAuth shape; the selected
client-authentication method does not determine whether the access token itself
is a JWT. If the API validates tokens locally with JWKS, the authorization
server must issue a JWT access token with the expected issuer, audience, and
scopes. Opaque access tokens generally require token introspection at the API.

OAuth profiles can request an audience and scopes when the authorization server
supports those parameters. Client IDs, token URLs, audiences, scopes, provider
base URLs, and refresh buffers are configuration values. Store client secrets,
service-user passwords, private keys, and static tokens in Kubernetes Secrets or
an approved external secret manager; do not put secret values in committed Helm
values files.

For all three options, the provider `creator` must match the `creator` in the
model entry. The provider's `baseUrl` is combined with the model's `model_path`
to form the API request URL. `authProfile` selects the OAuth configuration for
that provider; `model_id` selects the model and `name` is sent in the request
body as the provider's model identifier. See [Add the custom model to
`files/default-models.json`](#add-the-custom-model-to-filesdefault-modelsjson)
for the model-list format.

Do not configure the same provider with both an `apiKey` and an `authProfile`.
If the API's operator requires a credential for a separate downstream service,
that credential is managed by the operator of that API. It is separate from
Autopilot's credential for the OAuth token endpoint.

### Option 1: Provider API key (existing configuration)

Use this when the upstream endpoint accepts a static API key directly.

- `creator` is the provider alias. It must match `creator` in the model JSON.
- `baseUrl` is the OpenAI-compatible API base URL.
- `apiKey` can be supplied inline for short-lived tests. For production, prefer
  an existing Kubernetes Secret or an approved external secret-management flow.
- The existing Secret key is named
  `CUSTOM_OPENAI_<CREATOR>_API_KEY`; creator names are uppercased and hyphens or
  dots become underscores.
- Do not set `authProfile` on the same provider when using this API-key option.

Recommended existing-Secret configuration:

```bash
kubectl create secret generic custom-openai-credentials \
  --namespace <NAMESPACE> \
  --from-literal=CUSTOM_OPENAI_OPENROUTER_API_KEY='<provider-api-key>'
```

```yaml
autopilot:
  customOpenAI:
    existingSecret: custom-openai-credentials
    providers:
      - creator: openrouter
        baseUrl: "https://openrouter.ai/api/v1"
```

The chart injects `CUSTOM_OPENAI_PROVIDERS`,
`CUSTOM_OPENAI_<CREATOR>_BASE_URL`, and
`CUSTOM_OPENAI_<CREATOR>_API_KEY` into the Autopilot container. The API key is
sent directly to that endpoint using the provider's expected authentication
header.

This is the existing API-key path. It does not call an OAuth token endpoint and
does not use `customOpenAI.authProfiles`.

### Option 2: OAuth 2.0 client credentials

Use this when Autopilot must obtain an OAuth access token before calling an
OAuth-protected API. For client authentication, use `private_key_jwt`,
`client_secret_basic`, or `client_secret_post` according to the authorization
server's requirements. The API-key option remains available for endpoints that
accept a static key.

#### Prerequisites

- The authorization server supports the OAuth 2.0 client-credentials grant and
  one of the supported client-authentication methods.
- This example uses `private_key_jwt`; `client_secret_basic` and
  `client_secret_post` examples are included below.
- Register the client's public RSA key with the authorization server.
- Obtain the client ID, token endpoint URL, and scopes authorized for the API.
- Confirm the API endpoint accepts the resulting bearer access token.
- Store the matching private RSA PEM key in a Kubernetes Secret. Never place
  private keys, client secrets, or API tokens in chart values committed to
  source control.

#### Client-credentials token flow

```mermaid
flowchart LR
    R[Chat request: model_id<br/>custom/oauth-api/Chat-Free/1]
    M[Model catalog entry<br/>provider=custom<br/>creator=oauth-api<br/>name=provider-model-id]
    P[customOpenAI.providers entry<br/>creator=oauth-api<br/>baseUrl=https://api.example.com/v1<br/>authProfile=llm-client]
    A[customOpenAI.authProfiles.llm-client<br/>tokenUrl + clientId + privateKeyKey]
    I[OAuth 2.0 authorization server<br/>validates signed client assertion<br/>issues access token]
    E[Protected API<br/>baseUrl/chat/completions<br/>Authorization: Bearer access-token<br/>body model=provider-model-id]

    R -->|model_id lookup| M
    M -->|creator selects provider| P
    P -->|authProfile selects| A
    A -->|private_key_jwt token request| I
    I -->|JWT access token| P
    P -->|baseUrl + model_path| E
    M -->|name becomes request model| E
```

#### Store the private key in a Secret

Autopilot expects the Secret value referenced by `privateKeyKey` to be a
base64-encoded PEM string. Encode the raw PEM file exactly once before creating
the Secret. Kubernetes applies its own storage encoding; do not pre-encode the
value a second time.

```bash
umask 077
base64 -w0 /secure/path/outbound-client-private.pem > /tmp/outbound-client-private-key-b64
kubectl create secret generic autopilot-outbound-auth \
  --namespace <NAMESPACE> \
  --from-file=OUTBOUND_CLIENT_PRIVATE_KEY_B64=/tmp/outbound-client-private-key-b64
rm -f /tmp/outbound-client-private-key-b64
```

The file passed to `--from-file` contains base64-encoded PEM text. Kubernetes
encodes that file for Secret storage; the environment variable mounted into
Autopilot contains the encoded PEM text that the application decodes once.

To update an existing Secret without replacing its other keys, use
`kubectl create secret ... --dry-run=client -o yaml | kubectl apply -f -` and
include all required entries, or patch the single data key using a secure file
workflow. Restart the Autopilot deployment after changing a Secret-backed
environment variable so the pods load the new value.

#### Configure the provider and OAuth profile

Merge these values with the release's normal values. Replace the example URLs,
client ID, scopes, Secret name, creator alias, and upstream model with values
from your environment.

```yaml
autopilot:
  customOpenAI:
    authExistingSecret: autopilot-outbound-auth
    authProfiles:
      llm-client:
        type: oauth2
        grantType: client_credentials
        tokenUrl: "https://identity.example.com/oauth2/token"
        clientId: "autopilot-client"
        clientAuth: private_key_jwt
        privateKeyKey: OUTBOUND_CLIENT_PRIVATE_KEY_B64
        privateKeyAlgorithm: RS256
        scopes:
          - "api://resource-api/invoke"
        refreshBufferSeconds: 60
    providers:
      - creator: oauth-api
        baseUrl: "https://api.example.com/v1"
        authProfile: llm-client
```

The chart renders the non-secret auth profile into a ConfigMap and reads the
private key from the existing Secret. The profile name is normalized for its
environment variable suffix by uppercasing it and replacing hyphens, dots, and
spaces with underscores. Autopilot caches access tokens in worker memory and
refreshes them before expiry; tokens are not written into the model ConfigMap.

For `client_secret_basic` or `client_secret_post`, put the OAuth client secret
in the existing `authExistingSecret`, and set `clientSecretKey` to that Secret
key. The chart exposes the secret to the Autopilot process; it is not included
in the generated profile ConfigMap. For example, with a Secret key named
`OUTBOUND_CLIENT_SECRET`:

```yaml
autopilot:
  customOpenAI:
    authExistingSecret: autopilot-outbound-auth
    authProfiles:
      llm-client:
        type: oauth2
        grantType: client_credentials
        tokenUrl: "https://identity.example.com/oauth2/token"
        clientId: "autopilot-client"
        clientAuth: client_secret_basic # or client_secret_post
        clientSecretKey: OUTBOUND_CLIENT_SECRET
        scopes:
          - "api://model-gateway/invoke"
```

Create the Secret with the literal client-secret value (Kubernetes handles
Secret storage encoding):

```bash
read -rsp 'OAuth client secret: ' OUTBOUND_CLIENT_SECRET
printf '\n'
umask 077
printf '%s' "$OUTBOUND_CLIENT_SECRET" > /tmp/outbound-client-secret
unset OUTBOUND_CLIENT_SECRET
kubectl create secret generic autopilot-outbound-auth \
  --namespace <NAMESPACE> \
  --from-file=OUTBOUND_CLIENT_SECRET=/tmp/outbound-client-secret \
  --dry-run=client -o yaml | kubectl apply -f -
rm -f /tmp/outbound-client-secret
```

### Option 3: OAuth 2.0 password grant

Use this only when the authorization server explicitly supports and approves
the Resource Owner Password Credentials grant for the service-user use case.
The grant sends the service username and password to the token endpoint. Prefer
a workload identity or another non-password grant when available.

The profile requires `clientId`, a token URL, and service-user username and
password. If the authorization server requires client authentication, configure
`clientAuth` as `client_secret_basic` or `client_secret_post` and provide its
client secret. The example below uses `client_secret_post`; use the method
required by your authorization server.

Create or reference a Kubernetes Secret containing the client secret and
service-user credentials:

```bash
kubectl create secret generic model-gateway-password-grant \
  --namespace <NAMESPACE> \
  --from-literal=GATEWAY_CLIENT_SECRET='<client-secret>' \
  --from-literal=GATEWAY_SERVICE_USERNAME='<service-username>' \
  --from-literal=GATEWAY_SERVICE_PASSWORD='<service-password>'
```

Configure the OAuth profile and associate it with the custom provider. Replace
the endpoint, client ID, audience, scopes, Secret keys, and provider URL with
values for your environment:

```yaml
autopilot:
  customOpenAI:
    authExistingSecret: model-gateway-password-grant
    authProfiles:
      model-gateway-password:
        type: oauth2
        grantType: password
        tokenUrl: "https://identity.example.com/oauth/token"
        clientId: "autopilot-service-client"
        clientAuth: client_secret_post
        clientSecretKey: GATEWAY_CLIENT_SECRET
        usernameKey: GATEWAY_SERVICE_USERNAME
        passwordKey: GATEWAY_SERVICE_PASSWORD
        audience: "https://model-gateway.example.com"
        scopes:
          - "models:invoke"
        refreshBufferSeconds: 60
    providers:
      - creator: enterprise-gateway
        baseUrl: "https://model-gateway.example.com/v1"
        authProfile: model-gateway-password
```

The username, password, and optional client secret are sourced from the
referenced Kubernetes Secret and are not written into the generated OAuth
profile ConfigMap. Audience and scope are sent as token-request parameters only
when configured; confirm that the authorization server supports them.

### Add the custom model to `files/default-models.json`

Use a model entry whose `creator` exactly matches `customOpenAI.providers[].creator`.
Keep slashes out of `model_name`; put provider-specific IDs such as
`vendor/chat-free` in `name`. `model_id` is the public Autopilot identifier.

The following is a complete, minimal `models` plus `default_models` example.
The fast and smart defaults are full model records, not references by ID:

The bundled `files/default-models.json` also includes a non-default example
model, `custom/oauth-gateway/Chat-Model/1`. To use it, configure a custom
provider with `creator: oauth-gateway` and set that provider's `authProfile` to
the name of an entry under `customOpenAI.authProfiles`. The model record selects
the provider by `creator`; the provider configuration links that creator to the
OAuth profile. The bundled example is not selected as a fast or smart default.

```json
{
  "models": [
    {
      "provider": "custom",
      "creator": "oauth-api",
      "model_name": "Chat-Free",
      "model_label": "Chat Free",
      "name": "vendor/chat-free",
      "model_mapping_id": "vendor/chat-free",
      "model_id": "custom/oauth-api/Chat-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    }
  ],
  "default_models": {
    "fast": {
      "provider": "custom",
      "creator": "oauth-api",
      "model_name": "Chat-Free",
      "model_label": "Chat Free",
      "name": "vendor/chat-free",
      "model_mapping_id": "vendor/chat-free",
      "model_id": "custom/oauth-api/Chat-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    },
    "smart": {
      "provider": "custom",
      "creator": "oauth-api",
      "model_name": "Chat-Free",
      "model_label": "Chat Free",
      "name": "vendor/chat-free",
      "model_mapping_id": "vendor/chat-free",
      "model_id": "custom/oauth-api/Chat-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    }
  }
}
```

- `model_path` is appended to `baseUrl`; for an OpenAI-compatible chat endpoint,
  use `"/chat/completions"` when the base URL already ends in `/v1`.
- `deprecation_info` must be an object, for example
  `{"is_deprecated": false}`.
- Set capability flags to what the upstream model actually supports. For a
  router that can select different underlying models, enable tool calling or
  JSON mode only when the selected models support them consistently.
- Set `deployModelsConfigMap: true` to use the bundled `files/default-models.json`,
  or put the JSON in `customModels.inline` / an existing ConfigMap as described
  in [Model list configuration](#model-list-configuration).

### Example: API key for fast, OAuth for smart

Both authentication methods can be configured in one release by using a
different `creator` for each connection. In this example:

- `fast` uses direct API-key authentication from Autopilot to OpenRouter.
- `smart` uses OAuth 2.0 `private_key_jwt` from Autopilot to an OAuth-protected
  gateway. The gateway may use its own upstream credential to call a model
  provider; that credential is not sent by Autopilot.
- The two providers have separate model IDs, URLs, and credentials.

```mermaid
flowchart LR
    F[fast model_id<br/>custom/openrouter/OpenRouter-Free/1] --> FM[Model entry<br/>creator=openrouter<br/>name=openrouter/free]
    FM --> FP[Provider config<br/>baseUrl=https://openrouter.ai/api/v1<br/>API key from Secret]
    FP -->|API key| OR[OpenRouter]

    S[smart model_id<br/>custom/enterprise-gateway/Chat-Free/1] --> SM[Model entry<br/>creator=enterprise-gateway<br/>name=vendor/chat-free]
    SM --> SP[Provider config<br/>baseUrl=https://gateway.example.com/v1<br/>authProfile=llm-client]
    SP --> AP[OAuth profile<br/>tokenUrl + clientId + privateKeyKey]
    AP -->|private_key_jwt exchange| IDP[OAuth authorization server]
    IDP -->|bearer access token| GW[OAuth-protected gateway]
    GW -->|gateway-owned credential| UP[Upstream model provider]
```

Store the direct OpenRouter API key and OAuth private key in separate Secrets.
The API-key Secret key follows the creator alias, while `privateKeyKey` names
the key in the OAuth Secret:

```bash
kubectl create secret generic autopilot-provider-keys \
  --namespace <NAMESPACE> \
  --from-literal=CUSTOM_OPENAI_OPENROUTER_API_KEY='<openrouter-api-key>'

umask 077
base64 -w0 /secure/path/outbound-client-private.pem > /tmp/outbound-client-private-key-b64
kubectl create secret generic autopilot-outbound-auth \
  --namespace <NAMESPACE> \
  --from-file=OUTBOUND_CLIENT_PRIVATE_KEY_B64=/tmp/outbound-client-private-key-b64
rm -f /tmp/outbound-client-private-key-b64
```

Configure both provider entries and the OAuth profile. Merge these keys into
the chart's existing release values; keep the Secret contents out of values
files:

```yaml
autopilot:
  customOpenAI:
    existingSecret: autopilot-provider-keys
    authExistingSecret: autopilot-outbound-auth
    authProfiles:
      llm-client:
        type: oauth2
        grantType: client_credentials
        tokenUrl: "https://identity.example.com/oauth2/token"
        clientId: "autopilot-client"
        clientAuth: private_key_jwt
        privateKeyKey: OUTBOUND_CLIENT_PRIVATE_KEY_B64
        privateKeyAlgorithm: RS256
        scopes:
          - "api://model-gateway/invoke"
        refreshBufferSeconds: 60
    providers:
      - creator: openrouter
        baseUrl: "https://openrouter.ai/api/v1"
      - creator: enterprise-gateway
        baseUrl: "https://gateway.example.com/v1"
        authProfile: llm-client
```

Add both model entries to `files/default-models.json`. The two default entries
are full records and must stay consistent with the models in the `models` list:

```json
{
  "models": [
    {
      "provider": "custom",
      "creator": "openrouter",
      "model_name": "OpenRouter-Free",
      "model_label": "OpenRouter Free (API key)",
      "name": "openrouter/free",
      "model_mapping_id": "openrouter/free",
      "model_id": "custom/openrouter/OpenRouter-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    },
    {
      "provider": "custom",
      "creator": "enterprise-gateway",
      "model_name": "Chat-Free",
      "model_label": "Chat Free (OAuth gateway)",
      "name": "vendor/chat-free",
      "model_mapping_id": "vendor/chat-free",
      "model_id": "custom/enterprise-gateway/Chat-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    }
  ],
  "default_models": {
    "fast": {
      "provider": "custom",
      "creator": "openrouter",
      "model_name": "OpenRouter-Free",
      "model_label": "OpenRouter Free (API key)",
      "name": "openrouter/free",
      "model_mapping_id": "openrouter/free",
      "model_id": "custom/openrouter/OpenRouter-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    },
    "smart": {
      "provider": "custom",
      "creator": "enterprise-gateway",
      "model_name": "Chat-Free",
      "model_label": "Chat Free (OAuth gateway)",
      "name": "vendor/chat-free",
      "model_mapping_id": "vendor/chat-free",
      "model_id": "custom/enterprise-gateway/Chat-Free/1",
      "version": "1",
      "input_tokens": 32768,
      "output_tokens": 4096,
      "type": "chat_completion",
      "model_path": ["/chat/completions"],
      "deprecation_info": {"is_deprecated": false},
      "supported_capabilities": {
        "streaming": true,
        "multimodal": [],
        "functions": true,
        "parallel_function_calling": true,
        "json_mode": true,
        "is_multimodal": false
      },
      "parameters": {}
    }
  }
}
```

The `creator` in each model record must match exactly one configured provider.
The `fast` and `smart` default records select the corresponding models above.
The OpenRouter API-key Secret is used only by the direct OpenRouter provider.
The OAuth client credential is used only at the authorization server's token
endpoint; it is not the API key for the OAuth-protected API.

### Deploy and verify

- Store the client private key in the Secret referenced by `authExistingSecret`.
- Apply the Helm upgrade with the release's existing values and the updated
  custom provider/model values. Preserve existing release values and apply your
  custom values file last so it overrides only the intended settings:

  ```bash
  helm upgrade <RELEASE-NAME> <CHART-REFERENCE> \
    --namespace <NAMESPACE> \
    --reuse-values \
    -f <CUSTOM-VALUES.yaml>
  ```

  If you do not use `--reuse-values`, pass the release's complete existing
  values files before `-f <CUSTOM-VALUES.yaml>`.
- Wait for the Deployment rollout:

  ```bash
  kubectl rollout status deployment/<DEPLOYMENT-NAME> -n <NAMESPACE> --timeout=180s
  ```

- Confirm the model appears in `GET /v1/isolations/{isolationID}/models`.
- Send a chat request with `modelid` set to
  `custom/oauth-api/Chat-Free/1`. To test streaming, set `"stream": true`
  as a top-level boolean in the request body.

### Troubleshooting checklist

- **Unknown model:** confirm the model's `creator` matches the provider alias,
  the model ID follows `custom/<creator>/<model_name>/<version>`, and the pod
  has loaded the updated model ConfigMap. Restart pods after changing a mounted
  ConfigMap if the file is mounted using `subPath`.
- **Invalid client authentication:** for `private_key_jwt`, confirm
  `privateKeyKey` matches a key in `authExistingSecret` and that the registered
  public key matches the private key. The value must be base64-encoded PEM,
  encoded once; Kubernetes applies its own Secret storage encoding. For
  client-secret methods, confirm `clientSecretKey` matches the Secret key.
- **Token endpoint rejects the grant or credentials:** verify the client ID,
  token URL, grant type, client-authentication method, and configured scope or
  audience. For the password grant, also confirm the service username and
  password Secret keys are correct and that the authorization server permits
  the password grant for this client.
- **API returns 401/403:** verify the access token has not expired and that the
  API trusts its issuer and audience and permits its scopes.
- **Stale Secret value:** restart the Autopilot Deployment after changing a
  Secret referenced through an environment variable.

## Example deployment configuration

```yaml
autopilot:
  enabled: true
  deployment:
    name: "autopilot"

  docker:
    registry:
      url: "YOUR_REGISTRY_URL"
      username: "YOUR_REGISTRY_USERNAME"
      password: "YOUR_REGISTRY_PASSWORD"
    autopilot:
      image: "YOUR_REGISTRY_URL/autopilot-service:YOUR_TAG"
      imagePullPolicy: Always
    infinityRulesMcp:
      image: "YOUR_REGISTRY_URL/infinity-rules-mcp:YOUR_TAG"
      imagePullPolicy: IfNotPresent

  replicas: 2
  enableGenaiHub: false
  authEnabled: false
  isInternalDeployment: false
  modelProviders: "Azure,Vertex,Bedrock"
  deployModelsConfigMap: true

  infinityRulesMcp:
    enabled: false

  azure:
    endpoint: "https://YOUR_AZURE_RESOURCE.openai.azure.com/"
    apiKey: "YOUR_AZURE_OPENAI_API_KEY"

  aws:
    accessKeyId: "YOUR_AWS_ACCESS_KEY_ID"
    secretAccessKey: "YOUR_AWS_SECRET_ACCESS_KEY"

  vertex:
    credentials: "YOUR_BASE64_ENCODED_VERTEX_SERVICE_ACCOUNT_JSON"
    location: "us-central1"

  customOpenAI:
    providers:
      - creator: openrouter
        baseUrl: "https://openrouter.ai/api/v1"
        apiKey: "YOUR_OPENROUTER_API_KEY"

  resources:
    requests:
      cpu: 500m
      memory: "1Gi"
    limits:
      cpu: "1"
      memory: "2Gi"
```
