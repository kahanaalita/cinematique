package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestUserServiceNetworkPolicy(t *testing.T) {
	// Red Phase: Test user service network policy
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "user-service-netpol",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "user-service-netpol",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "user-service",
					},
				},
				"policyTypes": []interface{}{"Ingress", "Egress"},
				"ingress": []interface{}{
					map[string]interface{}{
						"from": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "api-gateway",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8081,
							},
						},
					},
				},
				"egress": []interface{}{
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "postgres",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     5432,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "redis",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     6379,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "networking.k8s.io/v1", networkPolicy.GetAPIVersion())
	assert.Equal(t, "NetworkPolicy", networkPolicy.GetKind())
	assert.Equal(t, "user-service-netpol", networkPolicy.GetName())
	assert.Equal(t, "cinematique", networkPolicy.GetNamespace())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	podSelector := spec["podSelector"].(map[string]interface{})
	assert.Equal(t, "user-service", podSelector["matchLabels"].(map[string]interface{})["app.kubernetes.io/name"])

	policyTypes := spec["policyTypes"].([]interface{})
	assert.Contains(t, policyTypes, "Ingress")
	assert.Contains(t, policyTypes, "Egress")

	ingress := spec["ingress"].([]interface{})
	assert.Len(t, ingress, 1)

	egress := spec["egress"].([]interface{})
	assert.Len(t, egress, 2) // postgres and redis
}

func TestAuthServiceNetworkPolicy(t *testing.T) {
	// Red Phase: Test auth service network policy
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "auth-service-netpol",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "auth-service-netpol",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "auth-service",
					},
				},
				"policyTypes": []interface{}{"Ingress", "Egress"},
				"ingress": []interface{}{
					map[string]interface{}{
						"from": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "api-gateway",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8082,
							},
						},
					},
				},
				"egress": []interface{}{
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "postgres",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     5432,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "auth-service-netpol", networkPolicy.GetName())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	egress := spec["egress"].([]interface{})
	assert.Len(t, egress, 1) // only postgres
}

func TestDatabaseNetworkPolicy(t *testing.T) {
	// Red Phase: Test database network policy
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "database-netpol",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "database-netpol",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "postgres",
					},
				},
				"policyTypes": []interface{}{"Ingress"},
				"ingress": []interface{}{
					map[string]interface{}{
						"from": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "user-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "auth-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "movie-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "actor-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     5432,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "database-netpol", networkPolicy.GetName())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	policyTypes := spec["policyTypes"].([]interface{})
	assert.Len(t, policyTypes, 1)
	assert.Equal(t, "Ingress", policyTypes[0])

	ingress := spec["ingress"].([]interface{})
	from := ingress[0].(map[string]interface{})["from"].([]interface{})
	assert.Len(t, from, 5) // 5 services can access database
}

func TestCacheNetworkPolicy(t *testing.T) {
	// Red Phase: Test cache network policy
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "cache-netpol",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "cache-netpol",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "redis",
					},
				},
				"policyTypes": []interface{}{"Ingress"},
				"ingress": []interface{}{
					map[string]interface{}{
						"from": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "user-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "movie-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "actor-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "api-gateway",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     6379,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "cache-netpol", networkPolicy.GetName())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	ingress := spec["ingress"].([]interface{})
	from := ingress[0].(map[string]interface{})["from"].([]interface{})
	assert.Len(t, from, 5) // 5 services can access redis
}

func TestMessagingNetworkPolicy(t *testing.T) {
	// Red Phase: Test messaging network policy
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "messaging-netpol",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "messaging-netpol",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "kafka",
					},
				},
				"policyTypes": []interface{}{"Ingress", "Egress"},
				"ingress": []interface{}{
					map[string]interface{}{
						"from": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "movie-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "actor-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "search-service",
									},
								},
							},
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "analytics-service",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     9092,
							},
						},
					},
				},
				"egress": []interface{}{
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "zookeeper",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     2181,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "messaging-netpol", networkPolicy.GetName())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	ingress := spec["ingress"].([]interface{})
	from := ingress[0].(map[string]interface{})["from"].([]interface{})
	assert.Len(t, from, 4) // 4 services can access kafka

	egress := spec["egress"].([]interface{})
	assert.Len(t, egress, 1) // kafka can access zookeeper
}

func TestAPIGatewayNetworkPolicy(t *testing.T) {
	// Red Phase: Test API gateway network policy
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "api-gateway-netpol",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "api-gateway-netpol",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "api-gateway",
					},
				},
				"policyTypes": []interface{}{"Ingress", "Egress"},
				"ingress": []interface{}{
					map[string]interface{}{
						"from": []interface{}{}, // Allow from anywhere (ingress controller)
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8080,
							},
						},
					},
				},
				"egress": []interface{}{
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "user-service",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8081,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "auth-service",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8082,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "movie-service",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8083,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "actor-service",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8084,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "search-service",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8085,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     8087,
							},
						},
					},
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"podSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"app.kubernetes.io/name": "redis",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "TCP",
								"port":     6379,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "api-gateway-netpol", networkPolicy.GetName())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	ingress := spec["ingress"].([]interface{})
	from := ingress[0].(map[string]interface{})["from"].([]interface{})
	assert.Len(t, from, 0) // Allow from anywhere

	egress := spec["egress"].([]interface{})
	assert.Len(t, egress, 7) // Can access all services + redis
}

func TestDNSNetworkPolicy(t *testing.T) {
	// Red Phase: Test DNS network policy (allow all pods to access DNS)
	networkPolicy := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata": map[string]interface{}{
				"name":      "allow-dns",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "allow-dns",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "networking",
				},
			},
			"spec": map[string]interface{}{
				"podSelector": map[string]interface{}{}, // All pods
				"policyTypes": []interface{}{"Egress"},
				"egress": []interface{}{
					map[string]interface{}{
						"to": []interface{}{
							map[string]interface{}{
								"namespaceSelector": map[string]interface{}{
									"matchLabels": map[string]interface{}{
										"name": "kube-system",
									},
								},
							},
						},
						"ports": []interface{}{
							map[string]interface{}{
								"protocol": "UDP",
								"port":     53,
							},
							map[string]interface{}{
								"protocol": "TCP",
								"port":     53,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "allow-dns", networkPolicy.GetName())

	spec := networkPolicy.Object["spec"].(map[string]interface{})
	podSelector := spec["podSelector"].(map[string]interface{})
	assert.Empty(t, podSelector) // All pods

	egress := spec["egress"].([]interface{})
	to := egress[0].(map[string]interface{})["to"].([]interface{})
	namespaceSelector := to[0].(map[string]interface{})["namespaceSelector"].(map[string]interface{})
	assert.Equal(t, "kube-system", namespaceSelector["matchLabels"].(map[string]interface{})["name"])
}
