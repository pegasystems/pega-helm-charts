package backingservices

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const infinityRulesMcpName = "infinity-rules-mcp"

// Resource names of the Autopilot chart's built-in MCP, which the dedicated chart must not affect.
const autopilotMcpName = "infinity-rules-mcp-service"

func validInfinityRulesMcpOptions(overrides map[string]string) map[string]string {
	opts := map[string]string{
		"srs.enabled": "false",
		"srs.srsStorage.provisionInternalESCluster": "false",
		"infinity-rules-mcp.enabled":                "true",
		"infinity-rules-mcp.docker.image":           "registry.example.com/platformservices/infinity-rules-skills-mcp:0.7.17",
		"infinity-rules-mcp.auth.publicUrl":         "https://mcp.example.com",
		"infinity-rules-mcp.allowedHosts[0]":        "pega.example.com",
	}
	for k, v := range overrides {
		opts[k] = v
	}
	return opts
}

// renderInfinityRulesMcp renders the backingservices chart without calling t.Parallel, so a test can render more than once.
func renderInfinityRulesMcp(t *testing.T, release string, values map[string]string) (*HelmChartParser, error) {
	chartPath, err := filepath.Abs(helmChartRelativePath)
	require.NoError(t, err)
	output, err := helm.RenderTemplateE(t, &helm.Options{SetValues: values}, chartPath, release, nil)
	if err != nil {
		return nil, err
	}
	return &HelmChartParser{T: t, SlicedResource: strings.Split(output, "---")}, nil
}

func mustRenderInfinityRulesMcp(t *testing.T, values map[string]string) *HelmChartParser {
	parser, err := renderInfinityRulesMcp(t, srsHelmRelease, values)
	require.NoError(t, err)
	return parser
}

func findRawResource(t *testing.T, parser *HelmChartParser, kind string, name string) string {
	for _, slice := range parser.SlicedResource {
		var d DeploymentMetadata
		if err := helm.UnmarshalK8SYamlE(t, slice, &d); err != nil {
			continue
		}
		if d.Kind == kind && d.Name == name {
			// Document separators and trailing blank lines depend on which documents follow.
			return strings.TrimSpace(slice)
		}
	}
	t.Fatalf("resource %s/%s not found", kind, name)
	return ""
}

func envNames(envs []corev1.EnvVar) []string {
	names := make([]string, 0, len(envs))
	for _, env := range envs {
		names = append(names, env.Name)
	}
	return names
}

func envIndex(envs []corev1.EnvVar, name string) int {
	for i, env := range envs {
		if env.Name == name {
			return i
		}
	}
	return -1
}

var infinityRulesMcpResources = []SearchResourceOption{
	{Name: infinityRulesMcpName, Kind: "Deployment"},
	{Name: infinityRulesMcpName, Kind: "Service"},
	{Name: infinityRulesMcpName, Kind: "PodDisruptionBudget"},
	{Name: infinityRulesMcpName, Kind: "Ingress"},
	{Name: infinityRulesMcpName, Kind: "HorizontalPodAutoscaler"},
	{Name: infinityRulesMcpName, Kind: "NetworkPolicy"},
	{Name: infinityRulesMcpName, Kind: "ServiceAccount"},
	{Name: infinityRulesMcpName + "-registry-secret", Kind: "Secret"},
}

func Test_InfinityRulesMcpShouldNotRenderWhenDisabled(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, map[string]string{
			"infinity-rules-mcp.enabled": "false",
		}),
	)

	for _, resource := range infinityRulesMcpResources {
		require.False(t, helmChartParser.Contains(resource), "unexpected resource %s/%s", resource.Kind, resource.Name)
	}
}

func Test_InfinityRulesMcpMinimalInstall(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validInfinityRulesMcpOptions(nil)),
	)

	for _, kind := range []string{"Deployment", "Service", "PodDisruptionBudget"} {
		require.True(t, helmChartParser.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: kind}), "expected %s", kind)
	}
	for _, kind := range []string{"Ingress", "HorizontalPodAutoscaler", "NetworkPolicy", "ServiceAccount"} {
		require.False(t, helmChartParser.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: kind}), "unexpected %s", kind)
	}
	require.False(t, helmChartParser.Contains(SearchResourceOption{Name: infinityRulesMcpName + "-registry-secret", Kind: "Secret"}))

	selector := map[string]string{
		"app.kubernetes.io/name":     "infinity-rules-mcp",
		"app.kubernetes.io/instance": "srs",
	}

	var deployment appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &deployment)
	require.Equal(t, int32(2), *deployment.Spec.Replicas)
	require.Equal(t, selector, deployment.Spec.Selector.MatchLabels)
	require.Equal(t, "mcp", deployment.Spec.Template.Labels["app.kubernetes.io/component"])
	require.Equal(t, appsv1.RollingUpdateDeploymentStrategyType, deployment.Spec.Strategy.Type)
	require.Equal(t, intstr.FromInt32(0), *deployment.Spec.Strategy.RollingUpdate.MaxUnavailable)

	pod := deployment.Spec.Template.Spec
	require.False(t, *pod.AutomountServiceAccountToken)
	require.Empty(t, pod.ServiceAccountName)
	require.Empty(t, pod.ImagePullSecrets)
	require.Equal(t, int64(90), *pod.TerminationGracePeriodSeconds)
	require.True(t, *pod.SecurityContext.RunAsNonRoot)
	require.Equal(t, int64(1001), *pod.SecurityContext.RunAsUser)
	require.Equal(t, corev1.SeccompProfileTypeRuntimeDefault, pod.SecurityContext.SeccompProfile.Type)

	require.Len(t, pod.Containers, 1)
	container := pod.Containers[0]
	require.Equal(t, "registry.example.com/platformservices/infinity-rules-skills-mcp:0.7.17", container.Image)
	require.True(t, *container.SecurityContext.ReadOnlyRootFilesystem)
	require.False(t, *container.SecurityContext.AllowPrivilegeEscalation)
	require.Equal(t, []corev1.Capability{"ALL"}, container.SecurityContext.Capabilities.Drop)
	require.Equal(t, []corev1.ContainerPort{{Name: "http", ContainerPort: 8090, Protocol: corev1.ProtocolTCP}}, container.Ports)

	for probe, path := range map[*corev1.Probe]string{
		container.StartupProbe:   "/actuator/health/liveness",
		container.ReadinessProbe: "/actuator/health/readiness",
		container.LivenessProbe:  "/actuator/health/liveness",
	} {
		require.NotNil(t, probe.HTTPGet)
		require.Equal(t, path, probe.HTTPGet.Path)
		require.Equal(t, intstr.FromString("http"), probe.HTTPGet.Port)
	}

	require.Equal(t, []corev1.VolumeMount{
		{Name: "tmp", MountPath: "/tmp"},
		{Name: "logs", MountPath: "/opt/mcp/logs"},
	}, container.VolumeMounts)
	require.Len(t, pod.Volumes, 2)
	require.NotNil(t, pod.Volumes[0].EmptyDir)
	require.NotNil(t, pod.Volumes[1].EmptyDir)

	var service corev1.Service
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Service"}, &service)
	require.Equal(t, corev1.ServiceTypeClusterIP, service.Spec.Type)
	require.Equal(t, selector, service.Spec.Selector)
	require.Len(t, service.Spec.Ports, 1)
	require.Equal(t, int32(80), service.Spec.Ports[0].Port)
	require.Equal(t, intstr.FromString("http"), service.Spec.Ports[0].TargetPort)

	var pdb policyv1.PodDisruptionBudget
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "PodDisruptionBudget"}, &pdb)
	require.Equal(t, intstr.FromInt32(1), *pdb.Spec.MinAvailable)
	require.Equal(t, selector, pdb.Spec.Selector.MatchLabels)
}

func Test_InfinityRulesMcpEnvironment(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validInfinityRulesMcpOptions(map[string]string{
			"infinity-rules-mcp.auth.publicUrl":    "https://mcp.example.com/",
			"infinity-rules-mcp.auth.audiences[0]": "12345678901234567890",
			"infinity-rules-mcp.auth.audiences[1]": "ai-client",
			"infinity-rules-mcp.allowedHosts[1]":   "*.pega.example.net",
			"infinity-rules-mcp.infinityVersion":   "26-1",
			"infinity-rules-mcp.extraEnv[0].name":  "PEGA_KNOWLEDGE_ENABLED",
			"infinity-rules-mcp.extraEnv[0].value": "false",
		})),
	)

	var deployment appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &deployment)
	envs := deployment.Spec.Template.Spec.Containers[0].Env

	require.Equal(t, []string{
		"SERVER_PORT",
		"PEGA_SKILLS_PATH",
		"PEGA_INBOUND_AUTH",
		"PEGA_TOKEN_MODE",
		"MCP_PUBLIC_URL",
		"PEGA_ALLOWED_HOSTS",
		"PEGA_TOKEN_AUDIENCES",
		"PEGA_INFINITY_VERSION",
		"SERVER_MAX_HTTP_REQUEST_HEADER_SIZE",
		"POD_NAMESPACE",
		"POD_NAME",
		"PEGA_KNOWLEDGE_ENABLED",
	}, envNames(envs))

	for name, value := range map[string]string{
		"SERVER_PORT":                         "8090",
		"PEGA_SKILLS_PATH":                    "/opt/infinity-skills",
		"PEGA_INBOUND_AUTH":                   "bearer",
		"PEGA_TOKEN_MODE":                     "passthrough",
		"MCP_PUBLIC_URL":                      "https://mcp.example.com",
		"PEGA_ALLOWED_HOSTS":                  "pega.example.com,*.pega.example.net",
		"PEGA_TOKEN_AUDIENCES":                "12345678901234567890,ai-client",
		"PEGA_INFINITY_VERSION":               "26-1",
		"SERVER_MAX_HTTP_REQUEST_HEADER_SIZE": "16KB",
		"PEGA_KNOWLEDGE_ENABLED":              "false",
	} {
		env, ok := findEnvVar(envs, name)
		require.True(t, ok, "missing env %s", name)
		require.Equal(t, value, env.Value, "env %s", name)
	}
	podName, _ := findEnvVar(envs, "POD_NAME")
	require.Equal(t, "metadata.name", podName.ValueFrom.FieldRef.FieldPath)

	for _, name := range []string{"PEGA_WRITE_ENABLED", "PEGA_ALLOW_INSECURE_HTTP", "PEGA_HTTP_TRUST_ALL_TLS", "JDK_JAVA_OPTIONS", "HTTP_PROXY_HOST"} {
		_, ok := findEnvVar(envs, name)
		require.False(t, ok, "unexpected env %s", name)
	}
}

func Test_InfinityRulesMcpIngress(t *testing.T) {
	t.Parallel()

	withTLS := mustRenderInfinityRulesMcp(t, validInfinityRulesMcpOptions(map[string]string{
		"infinity-rules-mcp.auth.publicUrl":          "https://MCP.Example.com:8443",
		"infinity-rules-mcp.ingress.enabled":         "true",
		"infinity-rules-mcp.ingress.className":       "nginx",
		"infinity-rules-mcp.ingress.tls.secretName":  "mcp-tls",
		"infinity-rules-mcp.ingress.annotations.foo": "bar",
	}))

	var ingress networkingv1.Ingress
	withTLS.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Ingress"}, &ingress)
	require.Equal(t, "nginx", *ingress.Spec.IngressClassName)
	require.Equal(t, "bar", ingress.Annotations["foo"])
	require.Equal(t, []networkingv1.IngressTLS{{Hosts: []string{"mcp.example.com"}, SecretName: "mcp-tls"}}, ingress.Spec.TLS)
	require.Len(t, ingress.Spec.Rules, 1)
	require.Equal(t, "mcp.example.com", ingress.Spec.Rules[0].Host)

	paths := ingress.Spec.Rules[0].HTTP.Paths
	require.Len(t, paths, 2)
	require.Equal(t, "/mcp", paths[0].Path)
	require.Equal(t, networkingv1.PathTypeExact, *paths[0].PathType)
	require.Equal(t, "/.well-known/oauth-protected-resource", paths[1].Path)
	require.Equal(t, networkingv1.PathTypePrefix, *paths[1].PathType)
	for _, path := range paths {
		require.Equal(t, infinityRulesMcpName, path.Backend.Service.Name)
		require.Equal(t, "http", path.Backend.Service.Port.Name)
	}

	withoutTLS := mustRenderInfinityRulesMcp(t, validInfinityRulesMcpOptions(map[string]string{
		"infinity-rules-mcp.ingress.enabled": "true",
	}))
	var plain networkingv1.Ingress
	withoutTLS.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Ingress"}, &plain)
	require.Empty(t, plain.Spec.TLS)
	require.Nil(t, plain.Spec.IngressClassName)
}

func Test_InfinityRulesMcpOptionalFeatures(t *testing.T) {
	t.Parallel()

	parser := mustRenderInfinityRulesMcp(t, validInfinityRulesMcpOptions(map[string]string{
		"infinity-rules-mcp.autoscaling.enabled":                                                "true",
		"infinity-rules-mcp.autoscaling.minReplicas":                                            "3",
		"infinity-rules-mcp.autoscaling.maxReplicas":                                            "8",
		"infinity-rules-mcp.serviceAccount.create":                                              "true",
		"infinity-rules-mcp.serviceAccount.annotations.role":                                    "mcp",
		"infinity-rules-mcp.networkPolicy.enabled":                                              "true",
		"infinity-rules-mcp.networkPolicy.ingressFrom[0].namespaceSelector.matchLabels.ingress": "nginx",
		"infinity-rules-mcp.networkPolicy.egressTo[0].ipBlock.cidr":                             "10.0.0.0/8",
		"infinity-rules-mcp.podDisruptionBudget.minAvailable":                                   "2",
	}))

	var deployment appsv1.Deployment
	parser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &deployment)
	require.Nil(t, deployment.Spec.Replicas)
	require.Equal(t, infinityRulesMcpName, deployment.Spec.Template.Spec.ServiceAccountName)
	require.False(t, *deployment.Spec.Template.Spec.AutomountServiceAccountToken)

	var hpa autoscalingv2.HorizontalPodAutoscaler
	parser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "HorizontalPodAutoscaler"}, &hpa)
	require.Equal(t, "Deployment", hpa.Spec.ScaleTargetRef.Kind)
	require.Equal(t, infinityRulesMcpName, hpa.Spec.ScaleTargetRef.Name)
	require.Equal(t, int32(3), *hpa.Spec.MinReplicas)
	require.Equal(t, int32(8), hpa.Spec.MaxReplicas)
	require.Equal(t, int32(70), *hpa.Spec.Metrics[0].Resource.Target.AverageUtilization)

	var pdb policyv1.PodDisruptionBudget
	parser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "PodDisruptionBudget"}, &pdb)
	require.Equal(t, intstr.FromInt32(2), *pdb.Spec.MinAvailable)

	var serviceAccount corev1.ServiceAccount
	parser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "ServiceAccount"}, &serviceAccount)
	require.Equal(t, "mcp", serviceAccount.Annotations["role"])
	require.False(t, *serviceAccount.AutomountServiceAccountToken)

	var policy networkingv1.NetworkPolicy
	parser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "NetworkPolicy"}, &policy)
	require.Equal(t, map[string]string{
		"app.kubernetes.io/name":     "infinity-rules-mcp",
		"app.kubernetes.io/instance": "srs",
	}, policy.Spec.PodSelector.MatchLabels)
	require.ElementsMatch(t, []networkingv1.PolicyType{networkingv1.PolicyTypeIngress, networkingv1.PolicyTypeEgress}, policy.Spec.PolicyTypes)
	require.Len(t, policy.Spec.Ingress, 1)
	require.Equal(t, "nginx", policy.Spec.Ingress[0].From[0].NamespaceSelector.MatchLabels["ingress"])
	require.Equal(t, intstr.FromInt32(8090), *policy.Spec.Ingress[0].Ports[0].Port)
	require.Len(t, policy.Spec.Egress, 2)
	require.Len(t, policy.Spec.Egress[0].Ports, 2)
	require.Equal(t, intstr.FromInt32(53), *policy.Spec.Egress[0].Ports[0].Port)
	require.Empty(t, policy.Spec.Egress[0].To)
	require.Equal(t, "10.0.0.0/8", policy.Spec.Egress[1].To[0].IPBlock.CIDR)
	require.Equal(t, intstr.FromInt32(443), *policy.Spec.Egress[1].Ports[0].Port)

	singleReplica := mustRenderInfinityRulesMcp(t, validInfinityRulesMcpOptions(map[string]string{
		"infinity-rules-mcp.replicas":            "1",
		"infinity-rules-mcp.serviceAccount.name": "existing-account",
	}))
	require.False(t, singleReplica.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: "PodDisruptionBudget"}))
	require.False(t, singleReplica.Contains(SearchResourceOption{Name: "existing-account", Kind: "ServiceAccount"}))
	var singleDeployment appsv1.Deployment
	singleReplica.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &singleDeployment)
	require.Equal(t, int32(1), *singleDeployment.Spec.Replicas)
	require.Equal(t, "existing-account", singleDeployment.Spec.Template.Spec.ServiceAccountName)
}

func Test_InfinityRulesMcpSecretsAndPullSecrets(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validInfinityRulesMcpOptions(map[string]string{
			"infinity-rules-mcp.docker.registry.url":            "registry.example.com",
			"infinity-rules-mcp.docker.registry.username":       "user",
			"infinity-rules-mcp.docker.registry.password":       "pass",
			"infinity-rules-mcp.docker.imagePullSecretNames[0]": "pega-registry-secret",
			"infinity-rules-mcp.proxy.host":                     "proxy.example.com",
			"infinity-rules-mcp.proxy.port":                     "3128",
			"infinity-rules-mcp.proxy.noProxy[0]":               "localhost",
			"infinity-rules-mcp.proxy.noProxy[1]":               "*.svc.cluster.local",
			"infinity-rules-mcp.proxy.credentialsSecret.name":   "proxy-credentials",
			"infinity-rules-mcp.trustStore.secretName":          "mcp-truststore",
			"infinity-rules-mcp.trustStore.key":                 "ca.jks",
			"infinity-rules-mcp.trustStore.passwordKey":         "password",
		})),
	)

	var secret corev1.Secret
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName + "-registry-secret", Kind: "Secret"}, &secret)
	require.Equal(t, corev1.SecretTypeDockerConfigJson, secret.Type)
	require.JSONEq(t, `{"auths":{"registry.example.com":{"auth":"dXNlcjpwYXNz"}}}`, string(secret.Data[".dockerconfigjson"]))

	var deployment appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &deployment)
	pod := deployment.Spec.Template.Spec
	require.Equal(t, []corev1.LocalObjectReference{
		{Name: infinityRulesMcpName + "-registry-secret"},
		{Name: "pega-registry-secret"},
	}, pod.ImagePullSecrets)

	envs := pod.Containers[0].Env
	for name, value := range map[string]string{
		"HTTP_PROXY_HOST":  "proxy.example.com",
		"HTTP_PROXY_PORT":  "3128",
		"NO_PROXY":         "localhost|*.svc.cluster.local",
		"JDK_JAVA_OPTIONS": "-Djavax.net.ssl.trustStore=/opt/mcp/truststore/ca.jks -Djavax.net.ssl.trustStorePassword=$(MCP_TRUSTSTORE_PASSWORD)",
	} {
		env, ok := findEnvVar(envs, name)
		require.True(t, ok, "missing env %s", name)
		require.Equal(t, value, env.Value, "env %s", name)
	}
	for name, ref := range map[string][2]string{
		"HTTP_PROXY_USERNAME":     {"proxy-credentials", "username"},
		"HTTP_PROXY_PASSWORD":     {"proxy-credentials", "password"},
		"MCP_TRUSTSTORE_PASSWORD": {"mcp-truststore", "password"},
	} {
		env, ok := findEnvVar(envs, name)
		require.True(t, ok, "missing env %s", name)
		require.Empty(t, env.Value)
		require.Equal(t, ref[0], env.ValueFrom.SecretKeyRef.Name, "env %s", name)
		require.Equal(t, ref[1], env.ValueFrom.SecretKeyRef.Key, "env %s", name)
	}
	require.Less(t, envIndex(envs, "MCP_TRUSTSTORE_PASSWORD"), envIndex(envs, "JDK_JAVA_OPTIONS"))

	require.Contains(t, pod.Containers[0].VolumeMounts, corev1.VolumeMount{Name: "truststore", MountPath: "/opt/mcp/truststore", ReadOnly: true})
	var truststore *corev1.Volume
	for i := range pod.Volumes {
		if pod.Volumes[i].Name == "truststore" {
			truststore = &pod.Volumes[i]
		}
	}
	require.NotNil(t, truststore)
	require.Equal(t, "mcp-truststore", truststore.Secret.SecretName)
	require.Equal(t, []corev1.KeyToPath{{Key: "ca.jks", Path: "ca.jks"}}, truststore.Secret.Items)
}

func Test_InfinityRulesMcpNameDoesNotDependOnRelease(t *testing.T) {
	t.Parallel()

	for _, release := range []string{"backingservices", "mcp"} {
		parser, err := renderInfinityRulesMcp(t, release, validInfinityRulesMcpOptions(nil))
		require.NoError(t, err)
		var deployment appsv1.Deployment
		parser.Find(SearchResourceOption{Name: "infinity-rules-mcp", Kind: "Deployment"}, &deployment)
		require.Equal(t, release, deployment.Spec.Selector.MatchLabels["app.kubernetes.io/instance"])
	}

	custom := mustRenderInfinityRulesMcp(t, validInfinityRulesMcpOptions(map[string]string{
		"infinity-rules-mcp.deployment.name":          "rules-mcp-external",
		"infinity-rules-mcp.ingress.enabled":          "true",
		"infinity-rules-mcp.docker.registry.url":      "registry.example.com",
		"infinity-rules-mcp.docker.registry.username": "user",
		"infinity-rules-mcp.docker.registry.password": "pass",
	}))
	for _, kind := range []string{"Deployment", "Service", "PodDisruptionBudget", "Ingress"} {
		require.True(t, custom.Contains(SearchResourceOption{Name: "rules-mcp-external", Kind: kind}), "expected %s", kind)
	}
	require.True(t, custom.Contains(SearchResourceOption{Name: "rules-mcp-external-registry-secret", Kind: "Secret"}))
	var ingress networkingv1.Ingress
	custom.Find(SearchResourceOption{Name: "rules-mcp-external", Kind: "Ingress"}, &ingress)
	require.Equal(t, "rules-mcp-external", ingress.Spec.Rules[0].HTTP.Paths[0].Backend.Service.Name)
}

func Test_InfinityRulesMcpValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		overrides map[string]string
		remove    []string
		want      string
	}{
		{name: "V1 missing image", remove: []string{"infinity-rules-mcp.docker.image"}, want: "docker.image is required"},
		{name: "V1 placeholder image", overrides: map[string]string{"infinity-rules-mcp.docker.image": "YOUR_INFINITY_RULES_MCP_IMAGE:TAG"}, want: "docker.image is required"},
		{name: "V1 latest tag", overrides: map[string]string{"infinity-rules-mcp.docker.image": "registry.example.com/mcp:latest"}, want: "release-pinned tag or digest"},
		{name: "V1 untagged image", overrides: map[string]string{"infinity-rules-mcp.docker.image": "registry.example.com:5000/mcp"}, want: "release-pinned tag or digest"},
		{name: "V2 missing publicUrl", remove: []string{"infinity-rules-mcp.auth.publicUrl"}, want: "auth.publicUrl must be an https URL"},
		{name: "V2 http publicUrl", overrides: map[string]string{"infinity-rules-mcp.auth.publicUrl": "http://mcp.example.com"}, want: "auth.publicUrl must be an https URL"},
		{name: "V2 publicUrl with path", overrides: map[string]string{"infinity-rules-mcp.auth.publicUrl": "https://mcp.example.com/mcp"}, want: "auth.publicUrl must be an https URL"},
		{name: "V3 missing allowedHosts", remove: []string{"infinity-rules-mcp.allowedHosts[0]"}, want: "allowedHosts must list"},
		{name: "V3 allowedHosts with scheme", overrides: map[string]string{"infinity-rules-mcp.allowedHosts[0]": "https://pega.example.com"}, want: "must be a host name or *.domain"},
		{name: "V4 numeric audience", overrides: map[string]string{"infinity-rules-mcp.auth.audiences[0]": "12345"}, want: "auth.audiences entries must be quoted strings"},
		{name: "V4 audience with comma", overrides: map[string]string{"infinity-rules-mcp.auth.audiences[0]": "a\\,b"}, want: "must not be empty or contain commas"},
		{name: "V5 IP host with ingress", overrides: map[string]string{"infinity-rules-mcp.auth.publicUrl": "https://10.0.0.1", "infinity-rules-mcp.ingress.enabled": "true"}, want: "must use a DNS name"},
		{name: "V6 trust store password without secret", overrides: map[string]string{"infinity-rules-mcp.trustStore.passwordKey": "password"}, want: "trustStore.passwordKey requires trustStore.secretName"},
		{name: "V7 proxy without port", overrides: map[string]string{"infinity-rules-mcp.proxy.host": "proxy.example.com"}, want: "proxy.port must be between 1 and 65535"},
		{name: "V7 proxy credentials without host", overrides: map[string]string{"infinity-rules-mcp.proxy.credentialsSecret.name": "proxy-credentials"}, want: "proxy.credentialsSecret requires proxy.host"},
		{name: "V8 partial registry", overrides: map[string]string{"infinity-rules-mcp.docker.registry.url": "registry.example.com"}, want: "docker.registry requires url, username and password together"},
		{name: "V9 managed variable", overrides: map[string]string{"infinity-rules-mcp.extraEnv[0].name": "PEGA_ALLOWED_HOSTS", "infinity-rules-mcp.extraEnv[0].value": "*"}, want: "extraEnv PEGA_ALLOWED_HOSTS is managed by the chart"},
		{name: "V9 trust-all TLS", overrides: map[string]string{"infinity-rules-mcp.extraEnv[0].name": "PEGA_HTTP_TRUST_ALL_TLS", "infinity-rules-mcp.extraEnv[0].value": "true"}, want: "extraEnv PEGA_HTTP_TRUST_ALL_TLS is managed by the chart"},
		{name: "V9 relaxed binding spelling", overrides: map[string]string{"infinity-rules-mcp.extraEnv[0].name": "pega.http.trust-all-tls", "infinity-rules-mcp.extraEnv[0].value": "true"}, want: "extraEnv pega.http.trust-all-tls is managed by the chart"},
		{name: "V9 property path prefix", overrides: map[string]string{"infinity-rules-mcp.extraEnv[0].name": "PEGA_RESOURCESERVER_ALLOWINSECUREHTTP", "infinity-rules-mcp.extraEnv[0].value": "true"}, want: "is managed by the chart"},
		{name: "V9 management prefix", overrides: map[string]string{"infinity-rules-mcp.extraEnv[0].name": "MANAGEMENT_ENDPOINTS_WEB_EXPOSURE_INCLUDE", "infinity-rules-mcp.extraEnv[0].value": "*"}, want: "is managed by the chart"},
		{name: "V9 entry without name", overrides: map[string]string{"infinity-rules-mcp.extraEnv[0].value": "x"}, want: "extraEnv entries must have a name"},
		{name: "V10 network policy without peers", overrides: map[string]string{"infinity-rules-mcp.networkPolicy.enabled": "true"}, want: "networkPolicy.ingressFrom and networkPolicy.egressTo must not be empty"},
		{name: "V11 autoscaling min above max", overrides: map[string]string{"infinity-rules-mcp.autoscaling.enabled": "true", "infinity-rules-mcp.autoscaling.minReplicas": "5", "infinity-rules-mcp.autoscaling.maxReplicas": "3"}, want: "autoscaling requires 1 <= minReplicas <= maxReplicas"},
		{name: "V12 Autopilot MCP name", overrides: map[string]string{"infinity-rules-mcp.deployment.name": "infinity-rules-mcp-service"}, want: "infinity-rules-mcp-service is used by the Autopilot chart"},
		{name: "V13 selector label override", overrides: map[string]string{"infinity-rules-mcp.podLabels.app\\.kubernetes\\.io/instance": "other"}, want: "podLabels must not set app.kubernetes.io/instance"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			values := validInfinityRulesMcpOptions(tc.overrides)
			for _, key := range tc.remove {
				delete(values, key)
			}
			_, err := renderInfinityRulesMcp(t, srsHelmRelease, values)
			require.Error(t, err)
			require.ErrorContains(t, err, "infinity-rules-mcp: ")
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func Test_InfinityRulesMcpDoesNotAffectAutopilotMcp(t *testing.T) {
	t.Parallel()

	autopilotOptions := map[string]string{
		"srs.enabled": "false",
		"srs.srsStorage.provisionInternalESCluster": "false",
		"autopilot.enabled":                         "true",
		"autopilot.infinityRulesMcp.enabled":        "true",
	}
	dedicatedOptions := validInfinityRulesMcpOptions(map[string]string{
		"infinity-rules-mcp.ingress.enabled":                                                    "true",
		"infinity-rules-mcp.autoscaling.enabled":                                                "true",
		"infinity-rules-mcp.serviceAccount.create":                                              "true",
		"infinity-rules-mcp.networkPolicy.enabled":                                              "true",
		"infinity-rules-mcp.networkPolicy.ingressFrom[0].namespaceSelector.matchLabels.ingress": "nginx",
		"infinity-rules-mcp.networkPolicy.egressTo[0].ipBlock.cidr":                             "10.0.0.0/8",
	})
	for k, v := range autopilotOptions {
		dedicatedOptions[k] = v
	}

	without := mustRenderInfinityRulesMcp(t, autopilotOptions)
	with := mustRenderInfinityRulesMcp(t, dedicatedOptions)

	for _, kind := range []string{"Deployment", "Service", "PodDisruptionBudget"} {
		require.Equal(t,
			findRawResource(t, without, kind, autopilotMcpName),
			findRawResource(t, with, kind, autopilotMcpName),
			"Autopilot MCP %s changed when the dedicated chart is enabled", kind)
		require.False(t, without.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: kind}))
		require.True(t, with.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: kind}))
	}

	var autopilotMcp, dedicatedMcp appsv1.Deployment
	with.Find(SearchResourceOption{Name: autopilotMcpName, Kind: "Deployment"}, &autopilotMcp)
	with.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &dedicatedMcp)
	require.False(t, selectorMatches(dedicatedMcp.Spec.Selector.MatchLabels, autopilotMcp.Spec.Template.Labels),
		"dedicated MCP selector must not select Autopilot MCP pods")
	require.False(t, selectorMatches(autopilotMcp.Spec.Selector.MatchLabels, dedicatedMcp.Spec.Template.Labels),
		"Autopilot MCP selector must not select dedicated MCP pods")

	var policy networkingv1.NetworkPolicy
	with.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "NetworkPolicy"}, &policy)
	require.False(t, selectorMatches(policy.Spec.PodSelector.MatchLabels, autopilotMcp.Spec.Template.Labels),
		"dedicated NetworkPolicy must not select Autopilot MCP pods")
}

func selectorMatches(selector map[string]string, labels map[string]string) bool {
	for key, value := range selector {
		if labels[key] != value {
			return false
		}
	}
	return true
}
