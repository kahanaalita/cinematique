package k8s

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootDeploymentsExposeRuntimeEnv(t *testing.T) {
	deployments := loadRootDeployments(t)

	expectedEnv := map[string][]string{
		"user-service": {
			"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD",
			"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "KAFKA_BROKERS",
			"JWT_SECRET", "MONITORING_ENABLED",
		},
		"auth-service": {
			"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD",
			"KAFKA_BROKERS", "JWT_SECRET", "KEYCLOAK_URL", "KEYCLOAK_REALM",
			"KEYCLOAK_SECRET", "MONITORING_ENABLED",
		},
		"movie-service": {
			"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD",
			"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "KAFKA_BROKERS",
			"JWT_SECRET", "MONITORING_ENABLED", "LOG_LEVEL", "LOG_FORMAT", "ENVIRONMENT",
		},
		"actor-service": {
			"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD",
			"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "KAFKA_BROKERS",
			"JWT_SECRET", "MONITORING_ENABLED", "LOG_LEVEL", "LOG_FORMAT", "ENVIRONMENT",
		},
		"search-service": {
			"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD",
			"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "KAFKA_BROKERS",
			"JWT_SECRET", "MONITORING_ENABLED",
		},
		"analytics-service": {
			"HTTP_PORT", "CLICKHOUSE_HOST", "CLICKHOUSE_DATABASE", "CLICKHOUSE_USERNAME",
			"CLICKHOUSE_PASSWORD", "REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD",
			"KAFKA_BROKERS", "JWT_SECRET", "MONITORING_ENABLED",
		},
		"content-service": {
			"HTTP_PORT", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD",
			"KAFKA_BROKERS", "JWT_SECRET", "MONITORING_ENABLED",
		},
		"api-gateway": {
			"HTTP_PORT", "REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD",
			"KAFKA_BROKERS", "JWT_SECRET", "MONITORING_ENABLED", "ENVIRONMENT",
		},
	}

	for name, requiredEnv := range expectedEnv {
		deployment, ok := deployments[name]
		require.Truef(t, ok, "deployment %s not found", name)

		container := deploymentContainer(t, deployment)
		envNames := containerEnvNames(container)

		assert.NotContains(t, envNames, "CONFIG_PATH")
		assert.NotContains(t, envNames, "SECRETS_PATH")

		for _, envName := range requiredEnv {
			assert.Containsf(t, envNames, envName, "deployment %s must define %s", name, envName)
		}
	}
}

func TestRootDeploymentsDoNotMountUnusedConfigFiles(t *testing.T) {
	deployments := loadRootDeployments(t)

	for name, deployment := range deployments {
		container := deploymentContainer(t, deployment)
		assert.Emptyf(t, container["volumeMounts"], "deployment %s should not mount unused config volumes", name)

		spec := nestedMap(deployment, "spec", "template", "spec")
		assert.Emptyf(t, spec["volumes"], "deployment %s should not define unused config volumes", name)
	}
}

func TestRootHTTPContractMatchesServicesAndProbes(t *testing.T) {
	deployments := loadRootDeployments(t)
	services := loadRootServices(t)
	configMaps := loadConfigMaps(t)

	defaultProbe := struct {
		liveness  string
		readiness string
	}{
		liveness:  "/health",
		readiness: "/ready",
	}
	expectedProbes := map[string]struct {
		liveness  string
		readiness string
	}{
		"auth-service": {
			liveness:  "/api/v1/health",
			readiness: "/api/v1/ready",
		},
	}

	for name, deployment := range deployments {
		container := deploymentContainer(t, deployment)
		service, ok := services[name]
		require.Truef(t, ok, "service %s not found", name)

		httpPort, ok := containerEnvValue(container, configMaps, "HTTP_PORT")
		require.Truef(t, ok, "deployment %s must define HTTP_PORT", name)

		containerPort := firstContainerPort(t, container)
		servicePort, serviceTargetPort := firstServicePort(t, service)

		assert.Equalf(t, httpPort, containerPort, "deployment %s: HTTP_PORT must match containerPort", name)
		assert.Equalf(t, httpPort, servicePort, "service %s: port must match HTTP_PORT", name)
		assert.Equalf(t, httpPort, serviceTargetPort, "service %s: targetPort must match HTTP_PORT", name)

		expectedProbe, ok := expectedProbes[name]
		if !ok {
			expectedProbe = defaultProbe
		}
		assert.Equalf(t, expectedProbe.liveness, probePath(container, "livenessProbe"), "deployment %s has wrong liveness path", name)
		assert.Equalf(t, expectedProbe.readiness, probePath(container, "readinessProbe"), "deployment %s has wrong readiness path", name)
	}
}

func loadRootDeployments(t *testing.T) map[string]map[string]interface{} {
	t.Helper()

	docs := decodeManifestFile(t, "deployments.yaml")
	deployments := make(map[string]map[string]interface{}, len(docs))
	for _, doc := range docs {
		if nestedString(doc, "kind") != "Deployment" {
			continue
		}
		deployments[nestedString(doc, "metadata", "name")] = doc
	}

	return deployments
}

func loadRootServices(t *testing.T) map[string]map[string]interface{} {
	t.Helper()

	docs := decodeManifestFile(t, "services.yaml")
	services := make(map[string]map[string]interface{}, len(docs))
	for _, doc := range docs {
		if nestedString(doc, "kind") != "Service" {
			continue
		}
		services[nestedString(doc, "metadata", "name")] = doc
	}

	return services
}

func deploymentContainer(t *testing.T, deployment map[string]interface{}) map[string]interface{} {
	t.Helper()

	containers, ok := nestedMap(deployment, "spec", "template", "spec")["containers"].([]interface{})
	require.True(t, ok)
	require.NotEmpty(t, containers)

	container, ok := containers[0].(map[string]interface{})
	require.True(t, ok)

	return container
}

func containerEnvNames(container map[string]interface{}) []string {
	envItems, _ := container["env"].([]interface{})
	names := make([]string, 0, len(envItems))

	for _, item := range envItems {
		envItem, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		name := stringValue(envItem["name"])
		if name != "" {
			names = append(names, name)
		}
	}

	return names
}

func loadConfigMaps(t *testing.T) map[string]map[string]interface{} {
	t.Helper()

	docs := decodeManifestFile(t, "configmaps.yaml")
	configMaps := make(map[string]map[string]interface{}, len(docs))
	for _, doc := range docs {
		if nestedString(doc, "kind") != "ConfigMap" {
			continue
		}
		configMaps[nestedString(doc, "metadata", "name")] = doc
	}

	return configMaps
}

func containerEnvValue(container map[string]interface{}, configMaps map[string]map[string]interface{}, name string) (string, bool) {
	envItems, _ := container["env"].([]interface{})
	for _, item := range envItems {
		envItem, ok := item.(map[string]interface{})
		if !ok || stringValue(envItem["name"]) != name {
			continue
		}
		valueFrom, ok := envItem["valueFrom"].(map[string]interface{})
		if !ok {
			return stringValue(envItem["value"]), true
		}
		if configMapRef, ok := valueFrom["configMapKeyRef"].(map[string]interface{}); ok {
			return findConfigValueByReference(configMaps, configMapRef), true
		}
		return "", false
	}

	return "", false
}

func findConfigValueByReference(configMaps map[string]map[string]interface{}, ref map[string]interface{}) string {
	configMap, ok := configMaps[stringValue(ref["name"])]
	if !ok {
		return ""
	}

	return stringValue(nestedMap(configMap, "data")[stringValue(ref["key"])])
}

func firstContainerPort(t *testing.T, container map[string]interface{}) string {
	t.Helper()

	ports, ok := container["ports"].([]interface{})
	require.True(t, ok)
	require.NotEmpty(t, ports)

	port, ok := ports[0].(map[string]interface{})
	require.True(t, ok)

	return intString(port["containerPort"])
}

func firstServicePort(t *testing.T, service map[string]interface{}) (string, string) {
	t.Helper()

	ports, ok := nestedMap(service, "spec")["ports"].([]interface{})
	require.True(t, ok)
	require.NotEmpty(t, ports)

	port, ok := ports[0].(map[string]interface{})
	require.True(t, ok)

	return intString(port["port"]), intString(port["targetPort"])
}

func probePath(container map[string]interface{}, probeKey string) string {
	probe := nestedMap(container, probeKey, "httpGet")
	return stringValue(probe["path"])
}

func intString(value interface{}) string {
	switch typed := value.(type) {
	case int:
		return fmt.Sprintf("%d", typed)
	case int64:
		return fmt.Sprintf("%d", typed)
	case float64:
		return fmt.Sprintf("%d", int(typed))
	case string:
		return typed
	default:
		return ""
	}
}
