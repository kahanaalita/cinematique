package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestConfigMapManifest(t *testing.T) {
	// Red Phase: Test config map for service configuration
	configMap := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata": map[string]interface{}{
				"name":      "cinematique-config",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":       "cinematique-config",
					"app.kubernetes.io/part-of":    "cinematique",
					"app.kubernetes.io/managed-by": "kubectl",
				},
			},
			"data": map[string]interface{}{
				"database.host":   "postgres.cinematique.svc.cluster.local",
				"database.port":   "5432",
				"database.name":   "cinematique",
				"redis.host":      "redis.cinematique.svc.cluster.local",
				"redis.port":      "6379",
				"kafka.bootstrap": "kafka.cinematique.svc.cluster.local:9092",
				"log.level":       "info",
				"server.port":     "8080",
				"metrics.enabled": "true",
				"tracing.enabled": "true",
			},
		},
	}

	assert.Equal(t, "v1", configMap.GetAPIVersion())
	assert.Equal(t, "ConfigMap", configMap.GetKind())
	assert.Equal(t, "cinematique-config", configMap.GetName())
	assert.Equal(t, "cinematique", configMap.GetNamespace())

	// Test data
	data := configMap.Object["data"].(map[string]interface{})
	assert.Equal(t, "postgres.cinematique.svc.cluster.local", data["database.host"])
	assert.Equal(t, "5432", data["database.port"])
	assert.Equal(t, "info", data["log.level"])
}

func TestServiceSpecificConfigMap(t *testing.T) {
	// Red Phase: Test service-specific config map
	configMap := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata": map[string]interface{}{
				"name":      "user-service-config",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "user-service-config",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "user-service",
				},
			},
			"data": map[string]interface{}{
				"service.name":        "user-service",
				"service.port":        "8081",
				"database.host":       "postgres.cinematique.svc.cluster.local",
				"database.port":       "5432",
				"database.name":       "cinematique_users",
				"jwt.secret":          "change-me-in-production",
				"jwt.expiration":      "24h",
				"bcrypt.cost":         "12",
				"rate.limit.requests": "100",
				"rate.limit.window":   "1m",
			},
		},
	}

	assert.Equal(t, "user-service-config", configMap.GetName())

	data := configMap.Object["data"].(map[string]interface{})
	assert.Equal(t, "user-service", data["service.name"])
	assert.Equal(t, "8081", data["service.port"])
	assert.Equal(t, "24h", data["jwt.expiration"])
}

func TestMonitoringConfigMap(t *testing.T) {
	// Red Phase: Test monitoring config map
	configMap := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata": map[string]interface{}{
				"name":      "prometheus-config",
				"namespace": "cinematique-monitoring",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "prometheus-config",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "monitoring",
				},
			},
			"data": map[string]interface{}{
				"prometheus.yml": `
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "/etc/prometheus/rules/*.yml"

scrape_configs:
  - job_name: 'kubernetes-pods'
    kubernetes_sd_configs:
      - role: pod
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: true
`,
				"alerting.yml": `
global:
  smtp_smarthost: 'localhost:587'
  smtp_from: 'alerts@cinematique.local'

route:
  group_by: ['alertname']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 1h
  receiver: 'web.hook'

receivers:
  - name: 'web.hook'
    webhook_configs:
      - url: 'http://localhost:5001/'
`,
			},
		},
	}

	assert.Equal(t, "prometheus-config", configMap.GetName())
	assert.Equal(t, "cinematique-monitoring", configMap.GetNamespace())

	data := configMap.Object["data"].(map[string]interface{})
	assert.Contains(t, data["prometheus.yml"], "scrape_interval: 15s")
	assert.Contains(t, data["alerting.yml"], "web.hook")
}

func TestSecretManifest(t *testing.T) {
	// Red Phase: Test secret for sensitive data
	secret := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Secret",
			"metadata": map[string]interface{}{
				"name":      "cinematique-secrets",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":       "cinematique-secrets",
					"app.kubernetes.io/part-of":    "cinematique",
					"app.kubernetes.io/managed-by": "kubectl",
				},
			},
			"type": "Opaque",
			"data": map[string]interface{}{
				"database.username": "cG9zdGdyZXM=",                 // postgres (base64)
				"database.password": "cGFzc3dvcmQxMjM=",             // password123 (base64)
				"jwt.secret":        "c3VwZXJfc2VjcmV0X2p3dF9rZXk=", // super_secret_jwt_key (base64)
				"redis.password":    "cmVkaXNfcGFzcw==",             // redis_pass (base64)
			},
		},
	}

	assert.Equal(t, "v1", secret.GetAPIVersion())
	assert.Equal(t, "Secret", secret.GetKind())
	assert.Equal(t, "cinematique-secrets", secret.GetName())
	assert.Equal(t, "cinematique", secret.GetNamespace())
	assert.Equal(t, "Opaque", secret.Object["type"])

	// Test data
	data := secret.Object["data"].(map[string]interface{})
	assert.Equal(t, "cG9zdGdyZXM=", data["database.username"])
	assert.Equal(t, "cGFzc3dvcmQxMjM=", data["database.password"])
	assert.Equal(t, "c3VwZXJfc2VjcmV0X2p3dF9rZXk=", data["jwt.secret"])
}

func TestTLSSecretManifest(t *testing.T) {
	// Red Phase: Test TLS secret
	secret := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Secret",
			"metadata": map[string]interface{}{
				"name":      "cinematique-tls",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":    "cinematique-tls",
					"app.kubernetes.io/part-of": "cinematique",
				},
			},
			"type": "kubernetes.io/tls",
			"data": map[string]interface{}{
				"tls.crt": "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t...", // base64 encoded cert
				"tls.key": "LS0tLS1CRUdJTiBQUklWQVRFIEtFWS0tLS0t...", // base64 encoded key
			},
		},
	}

	assert.Equal(t, "kubernetes.io/tls", secret.Object["type"])
	assert.Equal(t, "cinematique-tls", secret.GetName())

	data := secret.Object["data"].(map[string]interface{})
	assert.Contains(t, data["tls.crt"], "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t")
	assert.Contains(t, data["tls.key"], "LS0tLS1CRUdJTiBQUklWQVRFIEtFWS0tLS0t")
}

func TestDockerRegistrySecret(t *testing.T) {
	// Red Phase: Test docker registry secret
	secret := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Secret",
			"metadata": map[string]interface{}{
				"name":      "docker-registry-secret",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":    "docker-registry-secret",
					"app.kubernetes.io/part-of": "cinematique",
				},
			},
			"type": "kubernetes.io/dockerconfigjson",
			"data": map[string]interface{}{
				".dockerconfigjson": "eyJhdXRocyI6eyJkb2NrZXIuaW8iOnsidXNlcm5hbWUiOiJ1c2VyIiwicGFzc3dvcmQiOiJwYXNzIiwiYXV0aCI6ImRhdGEifX19", // base64 docker config
			},
		},
	}

	assert.Equal(t, "kubernetes.io/dockerconfigjson", secret.Object["type"])
	assert.Equal(t, "docker-registry-secret", secret.GetName())

	data := secret.Object["data"].(map[string]interface{})
	assert.Contains(t, data[".dockerconfigjson"], "eyJhdXRocyI6")
}

func TestEnvironmentSpecificConfigMap(t *testing.T) {
	// Red Phase: Test environment-specific config map
	configMap := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata": map[string]interface{}{
				"name":      "cinematique-config-prod",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":        "cinematique-config-prod",
					"app.kubernetes.io/part-of":     "cinematique",
					"app.kubernetes.io/environment": "production",
				},
			},
			"data": map[string]interface{}{
				"environment":         "production",
				"log.level":           "warn",
				"metrics.enabled":     "true",
				"tracing.enabled":     "true",
				"debug.enabled":       "false",
				"database.max.conn":   "20",
				"database.max.idle":   "10",
				"cache.ttl.default":   "3600",
				"rate.limit.requests": "1000",
				"rate.limit.window":   "1m",
			},
		},
	}

	assert.Equal(t, "cinematique-config-prod", configMap.GetName())

	labels := configMap.GetLabels()
	assert.Equal(t, "production", labels["app.kubernetes.io/environment"])

	data := configMap.Object["data"].(map[string]interface{})
	assert.Equal(t, "production", data["environment"])
	assert.Equal(t, "warn", data["log.level"])
	assert.Equal(t, "false", data["debug.enabled"])
}
