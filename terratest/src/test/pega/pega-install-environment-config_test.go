package pega

import (
	"path/filepath"
	"testing"
    "strings"
	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/require"
	k8score "k8s.io/api/core/v1"
)

func TestPegaInstallEnvironmentConfig(t *testing.T) {

	var supportedVendors = []string{"k8s", "openshift", "eks", "gke", "aks", "pks"}
	var supportedOperations = []string{"install", "install-deploy"}

	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

	for _, vendor := range supportedVendors {
		for _, operation := range supportedOperations {
			var options = &helm.Options{
				SetValues: map[string]string{
					"global.provider":        vendor,
					"global.actions.execute": operation,
				},
			}

			yamlContent := RenderTemplate(t, options, helmChartPath, []string{"charts/installer/templates/pega-install-environment-config.yaml"})
			assertInstallerEnvironmentConfig(t, yamlContent, options)
			assertInstallerEnvironmentConfigDefaultInstallerHeap(t, yamlContent, options)
		}
	}
}

func TestPegaInstallEnvironmentConfigWithCustomJVMArgs(t *testing.T) {

	var supportedVendors = []string{"k8s", "openshift", "eks", "gke", "aks", "pks"}
	var supportedOperations = []string{"install", "install-deploy"}

	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

	for _, vendor := range supportedVendors {
		for _, operation := range supportedOperations {
			var options = &helm.Options{
				SetValues: map[string]string{
					"global.provider":        vendor,
					"global.actions.execute": operation,
					"installer.customJVMArgs": "-Da=1",
				},
			}

			yamlContent := RenderTemplate(t, options, helmChartPath, []string{"charts/installer/templates/pega-install-environment-config.yaml"})
			assertInstallerEnvironmentConfigWithCustomJVMArgs(t, yamlContent, options)
		}
	}
}

func assertInstallerEnvironmentConfigWithCustomJVMArgs(t *testing.T, configYaml string, options *helm.Options) {
    var installEnvConfigMap k8score.ConfigMap
    UnmarshalK8SYaml(t, configYaml, &installEnvConfigMap)
    installEnvConfigData := installEnvConfigMap.Data
    require.Equal(t, installEnvConfigData["CUSTOM_JVM_ARGS"], "-Da=1")
    require.Equal(t, "-Xmx2048m -Da=1", installEnvConfigData["PEGA_DEPLOY_JVM_OPTS"])
}

func TestPegaInstallEnvironmentConfigLauncherJVMArgsIncludeAllCustomJVMArgs(t *testing.T) {

	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

	var options = &helm.Options{
		SetValues: map[string]string{
			"global.provider":         "k8s",
			"global.actions.execute":  "install",
			"installer.customJVMArgs": "-Da=1 -Duser.timezone=America/New_York -Db=2",
		},
	}

	yamlContent := RenderTemplate(t, options, helmChartPath, []string{"charts/installer/templates/pega-install-environment-config.yaml"})
	var installEnvConfigMap k8score.ConfigMap
	UnmarshalK8SYaml(t, yamlContent, &installEnvConfigMap)
	require.Equal(t, "-Da=1 -Duser.timezone=America/New_York -Db=2", installEnvConfigMap.Data["CUSTOM_JVM_ARGS"])
	require.Equal(t, "-Xmx2048m -Da=1 -Duser.timezone=America/New_York -Db=2", installEnvConfigMap.Data["PEGA_DEPLOY_JVM_OPTS"])
}

func TestPegaInstallEnvironmentConfigCustomInstallerHeap(t *testing.T) {

	var supportedVendors = []string{"k8s", "openshift", "eks", "gke", "aks", "pks"}
	var supportedOperations = []string{"install", "install-deploy"}

	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

	for _, vendor := range supportedVendors {
		for _, operation := range supportedOperations {
			var options = &helm.Options{
				SetValues: map[string]string{
					"global.provider":        vendor,
					"global.actions.execute": operation,
					"installer.installerMaxHeap": "10g",
				},
			}

			yamlContent := RenderTemplate(t, options, helmChartPath, []string{"charts/installer/templates/pega-install-environment-config.yaml"})
			assertInstallerEnvironmentConfigCustomInstallerHeap(t, yamlContent, options)
		}
	}
}

func assertInstallerEnvironmentConfigCustomInstallerHeap(t *testing.T, configYaml string, options *helm.Options) {
	var installEnvConfigMap k8score.ConfigMap
	UnmarshalK8SYaml(t, configYaml, &installEnvConfigMap)
	installEnvConfigData := installEnvConfigMap.Data

    require.Equal(t, installEnvConfigData["DEFAULT_MAX_HEAP_SIZE"], "-Xmx10g")
}

func assertInstallerEnvironmentConfigDefaultInstallerHeap(t *testing.T, configYaml string, options *helm.Options) {
	var installEnvConfigMap k8score.ConfigMap
	UnmarshalK8SYaml(t, configYaml, &installEnvConfigMap)
	installEnvConfigData := installEnvConfigMap.Data

    require.Equal(t, installEnvConfigData["DEFAULT_MAX_HEAP_SIZE"], "-Xmx8g")
}

func assertInstallerEnvironmentConfig(t *testing.T, configYaml string, options *helm.Options) {
	var installEnvConfigMap k8score.ConfigMap
	UnmarshalK8SYaml(t, configYaml, &installEnvConfigMap)
	installEnvConfigData := installEnvConfigMap.Data
	require.Equal(t, installEnvConfigData["DB_TYPE"], "YOUR_DATABASE_TYPE")
	require.Equal(t, installEnvConfigData["JDBC_URL"], "YOUR_JDBC_URL")
	require.Equal(t, installEnvConfigData["JDBC_CLASS"], "YOUR_JDBC_DRIVER_CLASS")
	require.Equal(t, installEnvConfigData["JDBC_DRIVER_URI"], "YOUR_JDBC_DRIVER_URI")
	require.Equal(t, installEnvConfigData["RULES_SCHEMA"], "YOUR_RULES_SCHEMA")
	require.Equal(t, installEnvConfigData["DATA_SCHEMA"], "YOUR_DATA_SCHEMA")
	require.Equal(t, installEnvConfigData["CUSTOMERDATA_SCHEMA"], "")
	require.Equal(t, installEnvConfigData["SYSTEM_NAME"], "pega")
	require.Equal(t, installEnvConfigData["PRODUCTION_LEVEL"], "2")
	require.Equal(t, installEnvConfigData["MT_SYSTEM"], "")
	require.Equal(t, "ADMIN_PASSWORD", installEnvConfigData["ADMIN_PASSWORD"])
	require.Equal(t, "", installEnvConfigData["STATIC_ASSEMBLER"])
	require.Equal(t, installEnvConfigData["BYPASS_UDF_GENERATION"], "true")
	require.NotContains(t, installEnvConfigData, "EXPOSE_NUM_OF_THREADS")
	require.Equal(t, installEnvConfigData["BYPASS_TRUNCATE_UPDATESCACHE"], "false")
	require.Equal(t, installEnvConfigData["JDBC_CUSTOM_CONNECTION"], "")
	require.Equal(t, installEnvConfigData["MAX_IDLE"], "5")
	require.Equal(t, installEnvConfigData["MAX_WAIT"], "-1")
	require.Equal(t, installEnvConfigData["MAX_ACTIVE"], "10")
	require.Equal(t, installEnvConfigData["ZOS_PROPERTIES"], "/opt/pega/config/DB2SiteDependent.properties")
	require.Equal(t, installEnvConfigData["DB2ZOS_UDF_WLM"], "")
	require.Equal(t, installEnvConfigData["DISTRIBUTION_KIT_URL"], "")
	require.Equal(t, "", installEnvConfigData["DISTRIBUTION_KIT_URL"])
    require.Equal(t, installEnvConfigData["ENABLE_CUSTOM_ARTIFACTORY_SSL_VERIFICATION"], "true")
    require.Equal(t, installEnvConfigData["CUSTOM_JVM_ARGS"], "")
    require.Equal(t, installEnvConfigData["PEGA_DEPLOY_JVM_OPTS"], "-Xmx2048m")

    assertNoDupesInConfigMap(t, configYaml, &installEnvConfigMap)
}

func assertNoDupesInConfigMap(t *testing.T, configYaml string, cm *k8score.ConfigMap) {
    for key := range cm.Data {
       require.Equal(t, 1, strings.Count(configYaml, " " + key + ": "))
    }
}

func TestPegaInstallerEnvironmentConfigWithCustomExposeNumOfThreads(t *testing.T) {
	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

	for _, operation := range []string{"install", "install-deploy", "upgrade", "upgrade-deploy"} {
		t.Run(operation, func(t *testing.T) {
			options := &helm.Options{
				SetValues: map[string]string{
					"global.provider":               "k8s",
					"global.actions.execute":        operation,
					"installer.upgrade.upgradeType": "zero-downtime",
				},
			}
			if operation == "upgrade" {
				options.SetValues["installer.upgrade.upgradeType"] = "in-place"
			}
			template := "charts/installer/templates/pega-install-environment-config.yaml"
			if strings.HasPrefix(operation, "upgrade") {
				template = "charts/installer/templates/pega-upgrade-environment-config.yaml"
			}

			for _, threads := range []string{"unset", "", "4", "8"} {
				t.Run("threads="+threads, func(t *testing.T) {
					if threads != "unset" {
						options.SetValues["installer.exposeNumOfThreads"] = threads
					}
					yamlContent := RenderTemplate(t, options, helmChartPath, []string{template})
					var envConfigMap k8score.ConfigMap
					UnmarshalK8SYaml(t, yamlContent, &envConfigMap)
					if threads == "unset" || threads == "" {
						require.NotContains(t, envConfigMap.Data, "EXPOSE_NUM_OF_THREADS")
					} else {
						require.Equal(t, threads, envConfigMap.Data["EXPOSE_NUM_OF_THREADS"])
					}
				})
			}
		})
	}
}


func TestPegaInstallEnvironmentConfigNoICDownload(t *testing.T) {

	var supportedVendors = []string{"k8s", "openshift", "eks", "gke", "aks", "pks"}
	var supportedOperations = []string{"install", "install-deploy"}

	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

    testsPath,err := filepath.Abs(PegaHelmChartTestsPath)
    require.NoError(t, err)

	for _, vendor := range supportedVendors {
		for _, operation := range supportedOperations {
			var options = &helm.Options{
				SetValues: map[string]string{
					"global.provider":        vendor,
					"global.actions.execute": operation,
				},
			}

			yamlContent := RenderTemplate(t, options, helmChartPath, []string{"charts/installer/templates/pega-install-environment-config.yaml"}, "--values", testsPath + "/data/values_multidriver.yaml")
			assertInstallerEnvironmentConfigJdbcUri(t, yamlContent, options, "http://driverhost/drivers/driver1.jar,http://driverhost/drivers/driver2.jar")
		}
	}
}

func TestPegaInstallEnvironmentConfigWithICDownload(t *testing.T) {

	var supportedVendors = []string{"k8s", "openshift", "eks", "gke", "aks", "pks"}
	var supportedOperations = []string{"install", "install-deploy"}

	helmChartPath, err := filepath.Abs(PegaHelmChartPath)
	require.NoError(t, err)

    testsPath,err := filepath.Abs(PegaHelmChartTestsPath)
    require.NoError(t, err)

	for _, vendor := range supportedVendors {
		for _, operation := range supportedOperations {
			var options = &helm.Options{
				SetValues: map[string]string{
					"global.provider":        vendor,
					"global.actions.execute": operation,
					"global.downloadContainer.image": "IC_DOWNLOAD_CONTAINER:1.0",
				},
			}

			yamlContent := RenderTemplate(t, options, helmChartPath, []string{"charts/installer/templates/pega-install-environment-config.yaml"}, "--values", testsPath + "/data/values_multidriver.yaml")
			assertInstallerEnvironmentConfigJdbcUri(t, yamlContent, options, "")
		}
	}
}

func assertInstallerEnvironmentConfigJdbcUri(t *testing.T, configYaml string, options *helm.Options, expectedDriverUri string) {
	var installEnvConfigMap k8score.ConfigMap
	UnmarshalK8SYaml(t, configYaml, &installEnvConfigMap)
	installEnvConfigData := installEnvConfigMap.Data

	require.Equal(t, expectedDriverUri, installEnvConfigData["JDBC_DRIVER_URI"])
}