package backingservices

import (
	"path/filepath"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
)

func validVectorStoreOptions(overrides map[string]string) map[string]string {
	opts := map[string]string{
		"srs.enabled":                                      "false",
		"srs.srsStorage.provisionInternalESCluster":        "false",
		"vector-store.enabled":                             "true",
		"vector-store.docker.service.image":                "pega-docker.downloads.pega.com/cloudservices/genai-vector-store:0.30.0",
		"vector-store.docker.background.image":             "pega-docker.downloads.pega.com/cloudservices/genai-vector-store-background:0.30.0",
		"vector-store.docker.ingester.image":               "pega-docker.downloads.pega.com/cloudservices/genai-vector-store-ingester:0.30.0",
		"vector-store.docker.imagePullSecretNames[0]":      "pega-registry-secret",
		"vector-store.isolation.id":                        "customer-infinity-01",
		"vector-store.database.host":                       "postgres.example.internal",
		"vector-store.database.name":                       "vectors",
		"vector-store.database.credentialsSecret":          "db-secret",
		"vector-store.auth.enabled":                        "true",
		"vector-store.auth.issuer":                         "https://idp.example.internal",
		"vector-store.auth.audience":                       "vector-store",
		"vector-store.auth.jwksEndpoint":                   "https://idp.example.internal/jwks",
		"vector-store.awsRegion":                           "us-east-1",
		"vector-store.providerCredentialsSecret":           "aws-secret",
	}
	for k, v := range overrides {
		opts[k] = v
	}
	return opts
}

func findEnvVar(envs []corev1.EnvVar, name string) (corev1.EnvVar, bool) {
	for _, env := range envs {
		if env.Name == name {
			return env, true
		}
	}
	return corev1.EnvVar{}, false
}

func Test_VectorStoreShouldNotRenderResourcesWhenDisabled(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, map[string]string{
			"vector-store.enabled": "false",
		}),
	)

	for _, resource := range vectorStoreResources {
		require.False(t, helmChartParser.Contains(resource))
	}
}

func Test_VectorStoreShouldRenderCoreResourcesWithExternalProviderSecret(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validVectorStoreOptions(nil)),
	)

	for _, resource := range vectorStoreCoreResources {
		require.True(t, helmChartParser.Contains(resource), "expected resource %s/%s", resource.Kind, resource.Name)
	}
	require.False(t, helmChartParser.Contains(SearchResourceOption{
		Name: "srs-vector-store",
		Kind: "Ingress",
	}))
	require.False(t, helmChartParser.Contains(SearchResourceOption{
		Name: "srs-vector-store-provider",
		Kind: "Secret",
	}))
	require.False(t, helmChartParser.Contains(SearchResourceOption{
		Name: "srs-vector-store-registry-secret",
		Kind: "Secret",
	}))

	var serviceDeploy appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: "srs-vector-store-service", Kind: "Deployment"}, &serviceDeploy)
	require.Equal(t, appsv1.RecreateDeploymentStrategyType, serviceDeploy.Spec.Strategy.Type)
	require.NotNil(t, serviceDeploy.Spec.Template.Spec.AutomountServiceAccountToken)
	require.False(t, *serviceDeploy.Spec.Template.Spec.AutomountServiceAccountToken)
	require.NotNil(t, serviceDeploy.Spec.Template.Spec.SecurityContext.RunAsNonRoot)
	require.True(t, *serviceDeploy.Spec.Template.Spec.SecurityContext.RunAsNonRoot)
	require.Nil(t, serviceDeploy.Spec.Template.Spec.SecurityContext.RunAsUser)
	require.Nil(t, serviceDeploy.Spec.Template.Spec.SecurityContext.RunAsGroup)
	require.True(t, *serviceDeploy.Spec.Template.Spec.Containers[0].SecurityContext.ReadOnlyRootFilesystem)

	envMap := serviceDeploy.Spec.Template.Spec.Containers[0].Env
	for expectedKey, expectedVal := range map[string]string{
		"DEPLOYMENT_PROFILE":        "onprem",
		"STRICT_SECURITY_MODE":      "true",
		"PGSSLMODE":                 "verify-full",
		"ONPREM_ISOLATION_ID":       "customer-infinity-01",
		"ONPREM_AUTH_ENABLED":       "true",
		"ONPREM_AUTH_JWKS_ENDPOINT": "https://idp.example.internal/jwks",
	} {
		ev, ok := findEnvVar(envMap, expectedKey)
		require.True(t, ok, "missing env %s", expectedKey)
		require.Equal(t, expectedVal, ev.Value)
	}

	var ingesterDeploy appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: "srs-vector-store-ingester", Kind: "Deployment"}, &ingesterDeploy)
	require.NotNil(t, ingesterDeploy.Spec.Template.Spec.TerminationGracePeriodSeconds)
	require.Equal(t, int64(3811), *ingesterDeploy.Spec.Template.Spec.TerminationGracePeriodSeconds)
	_, hasAuth := findEnvVar(ingesterDeploy.Spec.Template.Spec.Containers[0].Env, "ONPREM_AUTH_ENABLED")
	require.False(t, hasAuth, "ingester must not receive ONPREM_AUTH_ENABLED")
}

func Test_VectorStoreInlineSecretsIngressRegistryCaProxyAndMetrics(t *testing.T) {
	helmChartParser := NewHelmConfigParser(
		NewHelmTest(t, helmChartRelativePath, validVectorStoreOptions(map[string]string{
			"vector-store.providerCredentialsSecret": "",
			"vector-store.aws.accessKeyId":           "AKIAEXAMPLE",
			"vector-store.aws.secretAccessKey":       "secret-example",
			"vector-store.docker.registry.url":       "pega-docker.downloads.pega.com",
			"vector-store.docker.registry.username":  "registry-user",
			"vector-store.docker.registry.password":  "registry-pass",
			"vector-store.database.caSecretName":     "pg.ca.secret",
			"vector-store.proxy.credentialsSecret":   "proxy-secret",
			"vector-store.metrics.scrape.enabled":    "true",
			"vector-store.ingress.enabled":           "true",
			"vector-store.ingress.host":              "vector-store.example.internal",
			"vector-store.ingress.tlsSecretName":     "vs-tls",
		})),
	)

	require.True(t, helmChartParser.Contains(SearchResourceOption{
		Name: "srs-vector-store-provider",
		Kind: "Secret",
	}))
	require.True(t, helmChartParser.Contains(SearchResourceOption{
		Name: "srs-vector-store-registry-secret",
		Kind: "Secret",
	}))

	var ingress networkingv1.Ingress
	helmChartParser.Find(SearchResourceOption{Name: "srs-vector-store", Kind: "Ingress"}, &ingress)
	require.Len(t, ingress.Spec.Rules, 1)
	require.Len(t, ingress.Spec.Rules[0].HTTP.Paths, 2)
	require.Equal(t, "/v1", ingress.Spec.Rules[0].HTTP.Paths[0].Path)
	require.Equal(t, "/v2", ingress.Spec.Rules[0].HTTP.Paths[1].Path)

	var bgDeploy appsv1.Deployment
	helmChartParser.Find(SearchResourceOption{Name: "srs-vector-store-background", Kind: "Deployment"}, &bgDeploy)
	require.Equal(t, "true", bgDeploy.Spec.Template.Annotations["prometheus.io/scrape"])
	require.NotEmpty(t, bgDeploy.Spec.Template.Annotations["checksum/provider"])
	require.Len(t, bgDeploy.Spec.Template.Spec.ImagePullSecrets, 2)
	require.Equal(t, "srs-vector-store-registry-secret", bgDeploy.Spec.Template.Spec.ImagePullSecrets[0].Name)
	require.Equal(t, "pega-registry-secret", bgDeploy.Spec.Template.Spec.ImagePullSecrets[1].Name)

	caEnv, ok := findEnvVar(bgDeploy.Spec.Template.Spec.Containers[0].Env, "PGSSLROOTCERT")
	require.True(t, ok)
	require.Equal(t, "/var/run/vector-store/database-ca/ca.crt", caEnv.Value)

	proxyEnv, ok := findEnvVar(bgDeploy.Spec.Template.Spec.Containers[0].Env, "HTTPS_PROXY")
	require.True(t, ok)
	require.NotNil(t, proxyEnv.ValueFrom)
	require.Equal(t, "proxy-secret", proxyEnv.ValueFrom.SecretKeyRef.Name)
}

func Test_VectorStoreRejectsLatestTagMissingJwksAndPartialRegistry(t *testing.T) {
	t.Parallel()
	chartPath, err := filepath.Abs(helmChartRelativePath)
	require.NoError(t, err)

	_, err = helm.RenderTemplateE(t, &helm.Options{
		SetValues: validVectorStoreOptions(map[string]string{
			"vector-store.docker.service.image": "pega-docker.downloads.pega.com/cloudservices/genai-vector-store:latest",
		}),
	}, chartPath, srsHelmRelease, nil)
	require.ErrorContains(t, err, "Use release-pinned images, not latest")

	_, err = helm.RenderTemplateE(t, &helm.Options{
		SetValues: validVectorStoreOptions(map[string]string{
			"vector-store.auth.enabled":      "true",
			"vector-store.auth.jwksEndpoint": "",
		}),
	}, chartPath, srsHelmRelease, nil)
	require.ErrorContains(t, err, "jwksEndpoint")

	_, err = helm.RenderTemplateE(t, &helm.Options{
		SetValues: validVectorStoreOptions(map[string]string{
			"vector-store.docker.registry.url": "pega-docker.downloads.pega.com",
		}),
	}, chartPath, srsHelmRelease, nil)
	require.ErrorContains(t, err, "docker.registry.username is required")

	_, err = helm.RenderTemplateE(t, &helm.Options{
		SetValues: validVectorStoreOptions(map[string]string{
			"vector-store.auth.enabled":          "false",
			"vector-store.ingress.enabled":       "true",
			"vector-store.ingress.host":          "vector-store.example.internal",
			"vector-store.ingress.tlsSecretName": "vs-tls",
		}),
	}, chartPath, srsHelmRelease, nil)
	require.ErrorContains(t, err, "ingress.enabled requires auth.enabled to be true")
}

var vectorStoreCoreResources = []SearchResourceOption{
	{Name: "srs-vector-store-service", Kind: "Deployment"},
	{Name: "srs-vector-store-background", Kind: "Deployment"},
	{Name: "srs-vector-store-ingester", Kind: "Deployment"},
	{Name: "srs-vector-store-service", Kind: "Service"},
}

var vectorStoreResources = append(
	append([]SearchResourceOption{}, vectorStoreCoreResources...),
	SearchResourceOption{Name: "srs-vector-store", Kind: "Ingress"},
	SearchResourceOption{Name: "srs-vector-store-registry-secret", Kind: "Secret"},
)
