package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestPostgreSQLStatefulSet(t *testing.T) {
	// Red Phase: Test PostgreSQL StatefulSet
	statefulSet := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "StatefulSet",
			"metadata": map[string]interface{}{
				"name":      "postgres",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "postgres",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "database",
				},
			},
			"spec": map[string]interface{}{
				"serviceName": "postgres-headless",
				"replicas":    1,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "postgres",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "postgres",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "database",
						},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "postgres",
								"image": "postgres:15",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 5432,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "POSTGRES_DB",
										"value": "cinematique",
									},
									map[string]interface{}{
										"name": "POSTGRES_USER",
										"valueFrom": map[string]interface{}{
											"secretKeyRef": map[string]interface{}{
												"name": "cinematique-secrets",
												"key":  "database.username",
											},
										},
									},
									map[string]interface{}{
										"name": "POSTGRES_PASSWORD",
										"valueFrom": map[string]interface{}{
											"secretKeyRef": map[string]interface{}{
												"name": "cinematique-secrets",
												"key":  "database.password",
											},
										},
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "postgres-storage",
										"mountPath": "/var/lib/postgresql/data",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "200m",
										"memory": "512Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "1000m",
										"memory": "2Gi",
									},
								},
							},
						},
					},
				},
				"volumeClaimTemplates": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name": "postgres-storage",
						},
						"spec": map[string]interface{}{
							"accessModes": []interface{}{"ReadWriteOnce"},
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"storage": "10Gi",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "apps/v1", statefulSet.GetAPIVersion())
	assert.Equal(t, "StatefulSet", statefulSet.GetKind())
	assert.Equal(t, "postgres", statefulSet.GetName())
	assert.Equal(t, "cinematique", statefulSet.GetNamespace())

	spec := statefulSet.Object["spec"].(map[string]interface{})
	assert.Equal(t, "postgres-headless", spec["serviceName"])
	assert.EqualValues(t, 1, spec["replicas"])

	template := spec["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "postgres", container["name"])
	assert.Equal(t, "postgres:15", container["image"])

	env := container["env"].([]interface{})
	assert.Len(t, env, 3)
	assert.Equal(t, "POSTGRES_DB", env[0].(map[string]interface{})["name"])
	assert.Equal(t, "cinematique", env[0].(map[string]interface{})["value"])
}

func TestRedisStatefulSet(t *testing.T) {
	// Red Phase: Test Redis StatefulSet
	statefulSet := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "StatefulSet",
			"metadata": map[string]interface{}{
				"name":      "redis",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "redis",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "cache",
				},
			},
			"spec": map[string]interface{}{
				"serviceName": "redis-headless",
				"replicas":    1,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "redis",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "redis",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "cache",
						},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "redis",
								"image": "redis:7-alpine",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 6379,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name": "REDIS_PASSWORD",
										"valueFrom": map[string]interface{}{
											"secretKeyRef": map[string]interface{}{
												"name": "cinematique-secrets",
												"key":  "redis.password",
											},
										},
									},
								},
								"command": []interface{}{
									"redis-server",
									"--requirepass",
									"$(REDIS_PASSWORD)",
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "redis-storage",
										"mountPath": "/data",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "100m",
										"memory": "256Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "500m",
										"memory": "512Mi",
									},
								},
							},
						},
					},
				},
				"volumeClaimTemplates": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name": "redis-storage",
						},
						"spec": map[string]interface{}{
							"accessModes": []interface{}{"ReadWriteOnce"},
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"storage": "5Gi",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "redis", statefulSet.GetName())
	assert.Equal(t, "redis-headless", statefulSet.Object["spec"].(map[string]interface{})["serviceName"])

	template := statefulSet.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	command := container["command"].([]interface{})
	assert.Equal(t, "redis-server", command[0])
	assert.Equal(t, "--requirepass", command[1])
}

func TestKafkaStatefulSet(t *testing.T) {
	// Red Phase: Test Kafka StatefulSet
	statefulSet := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "StatefulSet",
			"metadata": map[string]interface{}{
				"name":      "kafka",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "kafka",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "messaging",
				},
			},
			"spec": map[string]interface{}{
				"serviceName": "kafka-headless",
				"replicas":    3,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "kafka",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "kafka",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "messaging",
						},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "kafka",
								"image": "confluentinc/cp-kafka:7.4.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 9092,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name": "KAFKA_BROKER_ID",
										"valueFrom": map[string]interface{}{
											"fieldRef": map[string]interface{}{
												"fieldPath": "metadata.name",
											},
										},
									},
									map[string]interface{}{
										"name":  "KAFKA_ZOOKEEPER_CONNECT",
										"value": "zookeeper:2181",
									},
									map[string]interface{}{
										"name":  "KAFKA_ADVERTISED_LISTENERS",
										"value": "PLAINTEXT://$(POD_NAME).kafka-headless.cinematique.svc.cluster.local:9092",
									},
									map[string]interface{}{
										"name":  "KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR",
										"value": "3",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "kafka-storage",
										"mountPath": "/var/lib/kafka/data",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "500m",
										"memory": "1Gi",
									},
									"limits": map[string]interface{}{
										"cpu":    "2000m",
										"memory": "4Gi",
									},
								},
							},
						},
					},
				},
				"volumeClaimTemplates": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name": "kafka-storage",
						},
						"spec": map[string]interface{}{
							"accessModes": []interface{}{"ReadWriteOnce"},
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"storage": "20Gi",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "kafka", statefulSet.GetName())
	assert.EqualValues(t, 3, statefulSet.Object["spec"].(map[string]interface{})["replicas"])

	template := statefulSet.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "confluentinc/cp-kafka:7.4.0", container["image"])
}

func TestElasticsearchStatefulSet(t *testing.T) {
	// Red Phase: Test Elasticsearch StatefulSet
	statefulSet := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "StatefulSet",
			"metadata": map[string]interface{}{
				"name":      "elasticsearch",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "elasticsearch",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "search",
				},
			},
			"spec": map[string]interface{}{
				"serviceName": "elasticsearch-headless",
				"replicas":    3,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "elasticsearch",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "elasticsearch",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "search",
						},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "elasticsearch",
								"image": "docker.elastic.co/elasticsearch/elasticsearch:8.8.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 9200,
										"protocol":      "TCP",
									},
									map[string]interface{}{
										"containerPort": 9300,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "discovery.type",
										"value": "single-node",
									},
									map[string]interface{}{
										"name":  "ES_JAVA_OPTS",
										"value": "-Xms1g -Xmx1g",
									},
									map[string]interface{}{
										"name":  "xpack.security.enabled",
										"value": "false",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "elasticsearch-storage",
										"mountPath": "/usr/share/elasticsearch/data",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "500m",
										"memory": "2Gi",
									},
									"limits": map[string]interface{}{
										"cpu":    "2000m",
										"memory": "4Gi",
									},
								},
							},
						},
					},
				},
				"volumeClaimTemplates": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name": "elasticsearch-storage",
						},
						"spec": map[string]interface{}{
							"accessModes": []interface{}{"ReadWriteOnce"},
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"storage": "30Gi",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "elasticsearch", statefulSet.GetName())
	assert.EqualValues(t, 3, statefulSet.Object["spec"].(map[string]interface{})["replicas"])

	template := statefulSet.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "docker.elastic.co/elasticsearch/elasticsearch:8.8.0", container["image"])

	ports := container["ports"].([]interface{})
	assert.Len(t, ports, 2)
	assert.EqualValues(t, 9200, ports[0].(map[string]interface{})["containerPort"])
	assert.EqualValues(t, 9300, ports[1].(map[string]interface{})["containerPort"])
}

func TestClickHouseStatefulSet(t *testing.T) {
	// Red Phase: Test ClickHouse StatefulSet
	statefulSet := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "StatefulSet",
			"metadata": map[string]interface{}{
				"name":      "clickhouse",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "clickhouse",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "analytics",
				},
			},
			"spec": map[string]interface{}{
				"serviceName": "clickhouse-headless",
				"replicas":    1,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "clickhouse",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "clickhouse",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "analytics",
						},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "clickhouse",
								"image": "clickhouse/clickhouse-server:23.8",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8123,
										"protocol":      "TCP",
									},
									map[string]interface{}{
										"containerPort": 9000,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CLICKHOUSE_DB",
										"value": "cinematique_analytics",
									},
									map[string]interface{}{
										"name":  "CLICKHOUSE_USER",
										"value": "default",
									},
									map[string]interface{}{
										"name": "CLICKHOUSE_PASSWORD",
										"valueFrom": map[string]interface{}{
											"secretKeyRef": map[string]interface{}{
												"name": "cinematique-secrets",
												"key":  "clickhouse.password",
											},
										},
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "clickhouse-storage",
										"mountPath": "/var/lib/clickhouse",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "500m",
										"memory": "1Gi",
									},
									"limits": map[string]interface{}{
										"cpu":    "2000m",
										"memory": "8Gi",
									},
								},
							},
						},
					},
				},
				"volumeClaimTemplates": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name": "clickhouse-storage",
						},
						"spec": map[string]interface{}{
							"accessModes": []interface{}{"ReadWriteOnce"},
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"storage": "50Gi",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "clickhouse", statefulSet.GetName())
	assert.EqualValues(t, 1, statefulSet.Object["spec"].(map[string]interface{})["replicas"])

	template := statefulSet.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "clickhouse/clickhouse-server:23.8", container["image"])

	env := container["env"].([]interface{})
	assert.Equal(t, "CLICKHOUSE_DB", env[0].(map[string]interface{})["name"])
	assert.Equal(t, "cinematique_analytics", env[0].(map[string]interface{})["value"])
}

func TestZookeeperStatefulSet(t *testing.T) {
	// Red Phase: Test Zookeeper StatefulSet (for Kafka)
	statefulSet := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "StatefulSet",
			"metadata": map[string]interface{}{
				"name":      "zookeeper",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "zookeeper",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "messaging",
				},
			},
			"spec": map[string]interface{}{
				"serviceName": "zookeeper-headless",
				"replicas":    1,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "zookeeper",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "zookeeper",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "messaging",
						},
					},
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "zookeeper",
								"image": "confluentinc/cp-zookeeper:7.4.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 2181,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "ZOOKEEPER_CLIENT_PORT",
										"value": "2181",
									},
									map[string]interface{}{
										"name":  "ZOOKEEPER_TICK_TIME",
										"value": "2000",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "zookeeper-storage",
										"mountPath": "/var/lib/zookeeper/data",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "100m",
										"memory": "256Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "500m",
										"memory": "512Mi",
									},
								},
							},
						},
					},
				},
				"volumeClaimTemplates": []interface{}{
					map[string]interface{}{
						"metadata": map[string]interface{}{
							"name": "zookeeper-storage",
						},
						"spec": map[string]interface{}{
							"accessModes": []interface{}{"ReadWriteOnce"},
							"resources": map[string]interface{}{
								"requests": map[string]interface{}{
									"storage": "5Gi",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "zookeeper", statefulSet.GetName())
	assert.Equal(t, "zookeeper-headless", statefulSet.Object["spec"].(map[string]interface{})["serviceName"])

	template := statefulSet.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "confluentinc/cp-zookeeper:7.4.0", container["image"])
}
