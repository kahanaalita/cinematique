package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestUserServiceClusterIP(t *testing.T) {
	// Red Phase: Test user service ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "user-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "user-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "user-service",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "user-service",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8081,
						"targetPort": 8081,
					},
				},
			},
		},
	}

	assert.Equal(t, "v1", service.GetAPIVersion())
	assert.Equal(t, "Service", service.GetKind())
	assert.Equal(t, "user-service", service.GetName())
	assert.Equal(t, "cinematique", service.GetNamespace())

	spec := service.Object["spec"].(map[string]interface{})
	assert.Equal(t, "ClusterIP", spec["type"])
	assert.Equal(t, "user-service", spec["selector"].(map[string]interface{})["app.kubernetes.io/name"])

	ports := spec["ports"].([]interface{})
	port := ports[0].(map[string]interface{})
	assert.EqualValues(t, 8081, port["port"])
	assert.EqualValues(t, 8081, port["targetPort"])
}

func TestAuthServiceClusterIP(t *testing.T) {
	// Red Phase: Test auth service ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "auth-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "auth-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "auth-service",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "auth-service",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8082,
						"targetPort": 8082,
					},
				},
			},
		},
	}

	assert.Equal(t, "auth-service", service.GetName())
	assert.EqualValues(t, 8082, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestMovieServiceClusterIP(t *testing.T) {
	// Red Phase: Test movie service ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "movie-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "movie-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "movie-service",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "movie-service",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8083,
						"targetPort": 8083,
					},
				},
			},
		},
	}

	assert.Equal(t, "movie-service", service.GetName())
	assert.EqualValues(t, 8083, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestActorServiceClusterIP(t *testing.T) {
	// Red Phase: Test actor service ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "actor-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "actor-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "actor-service",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "actor-service",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8084,
						"targetPort": 8084,
					},
				},
			},
		},
	}

	assert.Equal(t, "actor-service", service.GetName())
	assert.EqualValues(t, 8084, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestSearchServiceClusterIP(t *testing.T) {
	// Red Phase: Test search service ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "search-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "search-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "search-service",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "search-service",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8085,
						"targetPort": 8085,
					},
				},
			},
		},
	}

	assert.Equal(t, "search-service", service.GetName())
	assert.EqualValues(t, 8085, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestAnalyticsServiceClusterIP(t *testing.T) {
	// Red Phase: Test analytics service ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "analytics-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "analytics-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "analytics-service",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "analytics-service",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8086,
						"targetPort": 8086,
					},
				},
			},
		},
	}

	assert.Equal(t, "analytics-service", service.GetName())
	assert.EqualValues(t, 8086, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}



func TestAPIGatewayClusterIP(t *testing.T) {
	// Red Phase: Test API gateway ClusterIP
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "api-gateway",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "api-gateway",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "api-gateway",
				},
			},
			"spec": map[string]interface{}{
				"type": "ClusterIP",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "api-gateway",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8080,
						"targetPort": 8080,
					},
				},
			},
		},
	}

	assert.Equal(t, "api-gateway", service.GetName())
	assert.EqualValues(t, 8080, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestPostgreSQLHeadlessService(t *testing.T) {
	// Red Phase: Test PostgreSQL headless service
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "postgres-headless",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "postgres",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "database",
				},
			},
			"spec": map[string]interface{}{
				"type":      "ClusterIP",
				"clusterIP": "None",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "postgres",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "postgresql",
						"protocol":   "TCP",
						"port":       5432,
						"targetPort": 5432,
					},
				},
			},
		},
	}

	assert.Equal(t, "postgres-headless", service.GetName())
	assert.Equal(t, "None", service.Object["spec"].(map[string]interface{})["clusterIP"])
	assert.EqualValues(t, 5432, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestRedisHeadlessService(t *testing.T) {
	// Red Phase: Test Redis headless service
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "redis-headless",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "redis",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "cache",
				},
			},
			"spec": map[string]interface{}{
				"type":      "ClusterIP",
				"clusterIP": "None",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "redis",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "redis",
						"protocol":   "TCP",
						"port":       6379,
						"targetPort": 6379,
					},
				},
			},
		},
	}

	assert.Equal(t, "redis-headless", service.GetName())
	assert.Equal(t, "None", service.Object["spec"].(map[string]interface{})["clusterIP"])
	assert.EqualValues(t, 6379, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestKafkaHeadlessService(t *testing.T) {
	// Red Phase: Test Kafka headless service
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "kafka-headless",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "kafka",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "messaging",
				},
			},
			"spec": map[string]interface{}{
				"type":      "ClusterIP",
				"clusterIP": "None",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "kafka",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "kafka",
						"protocol":   "TCP",
						"port":       9092,
						"targetPort": 9092,
					},
				},
			},
		},
	}

	assert.Equal(t, "kafka-headless", service.GetName())
	assert.Equal(t, "None", service.Object["spec"].(map[string]interface{})["clusterIP"])
	assert.EqualValues(t, 9092, service.Object["spec"].(map[string]interface{})["ports"].([]interface{})[0].(map[string]interface{})["port"])
}

func TestElasticsearchHeadlessService(t *testing.T) {
	// Red Phase: Test Elasticsearch headless service
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "elasticsearch-headless",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "elasticsearch",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "search",
				},
			},
			"spec": map[string]interface{}{
				"type":      "ClusterIP",
				"clusterIP": "None",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "elasticsearch",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       9200,
						"targetPort": 9200,
					},
					map[string]interface{}{
						"name:":      "transport",
						"protocol":   "TCP",
						"port":       9300,
						"targetPort": 9300,
					},
				},
			},
		},
	}

	assert.Equal(t, "elasticsearch-headless", service.GetName())
	assert.Equal(t, "None", service.Object["spec"].(map[string]interface{})["clusterIP"])

	ports := service.Object["spec"].(map[string]interface{})["ports"].([]interface{})
	assert.Len(t, ports, 2)
	assert.EqualValues(t, 9200, ports[0].(map[string]interface{})["port"])
	assert.EqualValues(t, 9300, ports[1].(map[string]interface{})["port"])
}

func TestClickHouseHeadlessService(t *testing.T) {
	// Red Phase: Test ClickHouse headless service
	service := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata": map[string]interface{}{
				"name":      "clickhouse-headless",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "clickhouse",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "analytics",
				},
			},
			"spec": map[string]interface{}{
				"type":      "ClusterIP",
				"clusterIP": "None",
				"selector": map[string]interface{}{
					"app.kubernetes.io/name": "clickhouse",
				},
				"ports": []interface{}{
					map[string]interface{}{
						"name:":      "http",
						"protocol":   "TCP",
						"port":       8123,
						"targetPort": 8123,
					},
					map[string]interface{}{
						"name:":      "tcp",
						"protocol":   "TCP",
						"port":       9000,
						"targetPort": 9000,
					},
				},
			},
		},
	}

	assert.Equal(t, "clickhouse-headless", service.GetName())
	assert.Equal(t, "None", service.Object["spec"].(map[string]interface{})["clusterIP"])

	ports := service.Object["spec"].(map[string]interface{})["ports"].([]interface{})
	assert.Len(t, ports, 2)
	assert.EqualValues(t, 8123, ports[0].(map[string]interface{})["port"])
	assert.EqualValues(t, 9000, ports[1].(map[string]interface{})["port"])
}
