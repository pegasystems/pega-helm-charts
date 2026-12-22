package backingservices

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const infinityRulesMcpName = "infinity-rules-mcp"

func validInfinityRulesMcpOptions(overrides map[string]string) map[string]string {
	opts := map[string]string{
		"srs.enabled": "false",
		"srs.srsStorage.provisionInternalESCluster": "false",
		"infinity-rules-mcp.enabled":                "true",
		"infinity-rules-mcp.docker.image":           "registry.example.com/platformservices/infinity-rules-skills-mcp:0.7.17",
		"infinity-rules-mcp.auth.publicUrl":         "https://mcp.example.com/",
		"infinity-rules-mcp.allowedHosts[0]":        "pega.example.com",
	}
	for k, v := range overrides {
		opts[k] = v
	}
	return opts
}

// renderInfinityRulesMcp renders without calling t.Parallel, so one test can render more than once.
func renderInfinityRulesMcp(t *testing.T, values map[string]string) (*HelmChartParser, error) {
	chartPath, err := filepath.Abs(helmChartRelativePath)
	require.NoError(t, err)
	output, err := helm.RenderTemplateE(t, &helm.Options{SetValues: values}, chartPath, srsHelmRelease, nil)
	return &HelmChartParser{T: t, SlicedResource: strings.Split(output, "---")}, err
}

var infinityRulesMcpOptionalResources = []SearchResourceOption{
	{Name: infinityRulesMcpName, Kind: "Ingress"},
	{Name: infinityRulesMcpName, Kind: "HorizontalPodAutoscaler"},
	{Name: infinityRulesMcpName, Kind: "NetworkPolicy"},
	{Name: infinityRulesMcpName, Kind: "ServiceAccount"},
	{Name: infinityRulesMcpName + "-registry-secret", Kind: "Secret"},
}

func Test_InfinityRulesMcpShouldNotRenderWhenDisabled(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, map[string]string{"infinity-rules-mcp.enabled": "false"}),
	)

	for _, kind := range []string{"Deployment", "Service", "PodDisruptionBudget"} {
		require.False(t, helmChartParser.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: kind}))
	}
	for _, resource := range infinityRulesMcpOptionalResources {
		require.False(t, helmChartParser.Contains(resource))
	}
}

func Test_InfinityRulesMcpShouldRenderBearerOnlyDeployment(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validInfinityRulesMcpOptions(nil)),
	)

	for _, kind := range []string{"Service", "PodDisruptionBudget"} {
		require.True(t, helmChartParser.Contains(SearchResourceOption{Name: infinityRulesMcpName, Kind: kind}))
	}
	for _, resource := range infinityRulesMcpOptionalResources {
		require.False(t, helmChartParser.Contains(resource))
	}

	var deployment appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &deployment)
	pod := deployment.Spec.Template.Spec
	require.False(t, *pod.AutomountServiceAccountToken)
	require.True(t, *pod.Containers[0].SecurityContext.ReadOnlyRootFilesystem)
	require.Equal(t, "/actuator/health/readiness", pod.Containers[0].ReadinessProbe.HTTPGet.Path)
	require.Equal(t, intstr.FromString("http"), pod.Containers[0].ReadinessProbe.HTTPGet.Port)

	envs := pod.Containers[0].Env
	for name, value := range map[string]string{
		"PEGA_INBOUND_AUTH":  "bearer",
		"PEGA_TOKEN_MODE":    "passthrough",
		"MCP_PUBLIC_URL":     "https://mcp.example.com",
		"PEGA_ALLOWED_HOSTS": "pega.example.com",
	} {
		env, ok := findEnvVar(envs, name)
		require.True(t, ok, "missing env %s", name)
		require.Equal(t, value, env.Value)
	}
	for _, name := range []string{"PEGA_WRITE_ENABLED", "PEGA_ALLOW_INSECURE_HTTP", "PEGA_HTTP_TRUST_ALL_TLS"} {
		_, ok := findEnvVar(envs, name)
		require.False(t, ok, "unexpected env %s", name)
	}
}

func Test_InfinityRulesMcpShouldRenderOptionalResources(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validInfinityRulesMcpOptions(map[string]string{
			"infinity-rules-mcp.ingress.enabled":                                                    "true",
			"infinity-rules-mcp.ingress.tls.secretName":                                             "mcp-tls",
			"infinity-rules-mcp.autoscaling.enabled":                                                "true",
			"infinity-rules-mcp.serviceAccount.create":                                              "true",
			"infinity-rules-mcp.networkPolicy.enabled":                                              "true",
			"infinity-rules-mcp.networkPolicy.ingressFrom[0].namespaceSelector.matchLabels.ingress": "nginx",
			"infinity-rules-mcp.networkPolicy.egressTo[0].ipBlock.cidr":                             "10.0.0.0/8",
			"infinity-rules-mcp.docker.registry.url":                                                "registry.example.com",
			"infinity-rules-mcp.docker.registry.username":                                           "user",
			"infinity-rules-mcp.docker.registry.password":                                           "pass",
			"infinity-rules-mcp.trustStore.secretName":                                              "mcp-truststore",
			"infinity-rules-mcp.trustStore.passwordKey":                                             "password",
		})),
	)

	for _, resource := range infinityRulesMcpOptionalResources {
		require.True(t, helmChartParser.Contains(resource), "expected %s/%s", resource.Kind, resource.Name)
	}

	var ingress networkingv1.Ingress
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Ingress"}, &ingress)
	require.Equal(t, "mcp.example.com", ingress.Spec.Rules[0].Host)
	paths := ingress.Spec.Rules[0].HTTP.Paths
	require.Len(t, paths, 2)
	require.Equal(t, "/mcp", paths[0].Path)
	require.Equal(t, "/.well-known/oauth-protected-resource", paths[1].Path)

	var deployment appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &deployment)
	require.Nil(t, deployment.Spec.Replicas)
	require.Equal(t, infinityRulesMcpName+"-registry-secret", deployment.Spec.Template.Spec.ImagePullSecrets[0].Name)
	jdkOptions, ok := findEnvVar(deployment.Spec.Template.Spec.Containers[0].Env, "JDK_JAVA_OPTIONS")
	require.True(t, ok)
	require.Equal(t, "-Djavax.net.ssl.trustStore=/opt/mcp/truststore/truststore.p12 -Djavax.net.ssl.trustStorePassword=$(MCP_TRUSTSTORE_PASSWORD)", jdkOptions.Value)
}

func Test_InfinityRulesMcpShouldRejectInvalidValues(t *testing.T) {
	t.Parallel()

	for overrideKey, cases := range map[string]map[string]string{
		"infinity-rules-mcp.docker.image": {
			"":                                "docker.image is required",
			"registry.example.com/mcp:latest": "release-pinned tag or digest",
		},
		"infinity-rules-mcp.auth.publicUrl":   {"http://mcp.example.com": "auth.publicUrl must be an https URL"},
		"infinity-rules-mcp.allowedHosts[0]":  {"https://pega.example.com": "must be a host name or *.domain"},
		"infinity-rules-mcp.deployment.name":  {"infinity-rules-mcp-service": "used by the Autopilot chart"},
		"infinity-rules-mcp.extraEnv[0].name": {"pega.http.trust-all-tls": "is managed by the chart or not allowed"},
	} {
		for value, want := range cases {
			_, err := renderInfinityRulesMcp(t, validInfinityRulesMcpOptions(map[string]string{overrideKey: value}))
			require.ErrorContains(t, err, "infinity-rules-mcp: ", "%s=%q", overrideKey, value)
			require.ErrorContains(t, err, want, "%s=%q", overrideKey, value)
		}
	}
}

func Test_InfinityRulesMcpShouldNotAffectAutopilotMcp(t *testing.T) {
	t.Parallel()

	autopilotOnly := map[string]string{
		"srs.enabled": "false",
		"srs.srsStorage.provisionInternalESCluster": "false",
		"autopilot.enabled":                         "true",
		"autopilot.infinityRulesMcp.enabled":        "true",
	}
	withDedicatedMcp := validInfinityRulesMcpOptions(autopilotOnly)

	without, err := renderInfinityRulesMcp(t, autopilotOnly)
	require.NoError(t, err)
	with, err := renderInfinityRulesMcp(t, withDedicatedMcp)
	require.NoError(t, err)

	for _, kind := range []string{"Deployment", "Service", "PodDisruptionBudget"} {
		require.Equal(t, findRawResource(t, without, kind, "infinity-rules-mcp-service"), findRawResource(t, with, kind, "infinity-rules-mcp-service"),
			"Autopilot MCP %s changed when the dedicated chart is enabled", kind)
	}

	var autopilotMcp, dedicatedMcp appsv1.Deployment
	with.Find(SearchResourceOption{Name: "infinity-rules-mcp-service", Kind: "Deployment"}, &autopilotMcp)
	with.Find(SearchResourceOption{Name: infinityRulesMcpName, Kind: "Deployment"}, &dedicatedMcp)
	require.NotContains(t, autopilotMcp.Spec.Template.Labels, "app.kubernetes.io/name", "dedicated selectors must not match Autopilot MCP pods")
	require.NotContains(t, dedicatedMcp.Spec.Template.Labels, "app", "Autopilot MCP selector must not match dedicated pods")
}

func findRawResource(t *testing.T, parser *HelmChartParser, kind string, name string) string {
	for _, slice := range parser.SlicedResource {
		var d DeploymentMetadata
		if helm.UnmarshalK8SYamlE(t, slice, &d) == nil && d.Kind == kind && d.Name == name {
			// Trailing blank lines depend on which documents follow.
			return strings.TrimSpace(slice)
		}
	}
	t.Fatalf("resource %s/%s not found", kind, name)
	return ""
}
