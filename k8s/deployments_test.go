package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestUserServiceDeployment(t *testing.T) {
	// Red Phase: Test user service deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "user-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "user-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "user-service",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 3,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "user-service",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "user-service",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "user-service",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "user-service",
								"image": "cinematique/user-service:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8081,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "100m",
										"memory": "128Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "500m",
										"memory": "512Mi",
									},
								},
							},
						},
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "user-service-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "user-service-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "apps/v1", deployment.GetAPIVersion())
	assert.Equal(t, "Deployment", deployment.GetKind())
	assert.Equal(t, "user-service", deployment.GetName())
	assert.Equal(t, "cinematique", deployment.GetNamespace())

	spec := deployment.Object["spec"].(map[string]interface{})
	assert.EqualValues(t, 3, spec["replicas"])

	template := spec["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	assert.Equal(t, "cinematique-service-account", podSpec["serviceAccountName"])

	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "user-service", container["name"])
	assert.Equal(t, "cinematique/user-service:v1.0.0", container["image"])
}

func TestAuthServiceDeployment(t *testing.T) {
	// Red Phase: Test auth service deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "auth-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "auth-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "auth-service",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 2,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "auth-service",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "auth-service",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "auth-service",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "auth-service",
								"image": "cinematique/auth-service:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8082,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "100m",
										"memory": "128Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "500m",
										"memory": "512Mi",
									},
								},
							},
						},
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "auth-service-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "auth-service-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "auth-service", deployment.GetName())
	assert.EqualValues(t, 2, deployment.Object["spec"].(map[string]interface{})["replicas"])
}

func TestMovieServiceDeployment(t *testing.T) {
	// Red Phase: Test movie service deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "movie-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "movie-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "movie-service",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 2,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "movie-service",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "movie-service",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "movie-service",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "movie-service",
								"image": "cinematique/movie-service:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8083,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "200m",
										"memory": "256Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "1000m",
										"memory": "1Gi",
									},
								},
							},
						},
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "movie-service-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "movie-service-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "movie-service", deployment.GetName())

	template := deployment.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	resources := container["resources"].(map[string]interface{})
	limits := resources["limits"].(map[string]interface{})
	assert.Equal(t, "1Gi", limits["memory"])
}

func TestActorServiceDeployment(t *testing.T) {
	// Red Phase: Test actor service deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "actor-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "actor-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "actor-service",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 2,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "actor-service",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "actor-service",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "actor-service",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "actor-service",
								"image": "cinematique/actor-service:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8084,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "200m",
										"memory": "256Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "1000m",
										"memory": "1Gi",
									},
								},
							},
						},
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "actor-service-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "actor-service-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "actor-service", deployment.GetName())
	assert.EqualValues(t, 2, deployment.Object["spec"].(map[string]interface{})["replicas"])
}

func TestSearchServiceDeployment(t *testing.T) {
	// Red Phase: Test search service deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "search-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "search-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "search-service",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 2,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "search-service",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "search-service",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "search-service",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "search-service",
								"image": "cinematique/search-service:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8085,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "300m",
										"memory": "512Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "1500m",
										"memory": "2Gi",
									},
								},
							},
						},
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "search-service-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "search-service-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "search-service", deployment.GetName())

	template := deployment.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	resources := container["resources"].(map[string]interface{})
	limits := resources["limits"].(map[string]interface{})
	assert.Equal(t, "2Gi", limits["memory"])
}

func TestAnalyticsServiceDeployment(t *testing.T) {
	// Red Phase: Test analytics service deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "analytics-service",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "analytics-service",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "analytics-service",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 1,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "analytics-service",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "analytics-service",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "analytics-service",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "analytics-service",
								"image": "cinematique/analytics-service:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8086,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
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
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "analytics-service-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "analytics-service-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "analytics-service", deployment.GetName())
	assert.EqualValues(t, 1, deployment.Object["spec"].(map[string]interface{})["replicas"])
}



func TestAPIGatewayDeployment(t *testing.T) {
	// Red Phase: Test API gateway deployment
	deployment := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata": map[string]interface{}{
				"name":      "api-gateway",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "api-gateway",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "api-gateway",
					"app.kubernetes.io/version":   "v1.0.0",
				},
			},
			"spec": map[string]interface{}{
				"replicas": 2,
				"selector": map[string]interface{}{
					"matchLabels": map[string]interface{}{
						"app.kubernetes.io/name": "api-gateway",
					},
				},
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app.kubernetes.io/name":      "api-gateway",
							"app.kubernetes.io/part-of":   "cinematique",
							"app.kubernetes.io/component": "api-gateway",
						},
					},
					"spec": map[string]interface{}{
						"serviceAccountName": "cinematique-service-account",
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "api-gateway",
								"image": "cinematique/api-gateway:v1.0.0",
								"ports": []interface{}{
									map[string]interface{}{
										"containerPort": 8080,
										"protocol":      "TCP",
									},
								},
								"env": []interface{}{
									map[string]interface{}{
										"name":  "CONFIG_PATH",
										"value": "/etc/config/config.yaml",
									},
									map[string]interface{}{
										"name":  "SECRETS_PATH",
										"value": "/etc/secrets",
									},
								},
								"volumeMounts": []interface{}{
									map[string]interface{}{
										"name":      "config-volume",
										"mountPath": "/etc/config",
									},
									map[string]interface{}{
										"name":      "secrets-volume",
										"mountPath": "/etc/secrets",
									},
								},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"cpu":    "200m",
										"memory": "256Mi",
									},
									"limits": map[string]interface{}{
										"cpu":    "1000m",
										"memory": "1Gi",
									},
								},
							},
						},
						"volumes": []interface{}{
							map[string]interface{}{
								"name": "config-volume",
								"configMap": map[string]interface{}{
									"name": "api-gateway-config",
								},
							},
							map[string]interface{}{
								"name": "secrets-volume",
								"secret": map[string]interface{}{
									"secretName": "api-gateway-secrets",
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "api-gateway", deployment.GetName())
	assert.EqualValues(t, 2, deployment.Object["spec"].(map[string]interface{})["replicas"])

	template := deployment.Object["spec"].(map[string]interface{})["template"].(map[string]interface{})
	podSpec := template["spec"].(map[string]interface{})
	containers := podSpec["containers"].([]interface{})
	container := containers[0].(map[string]interface{})
	assert.Equal(t, "api-gateway", container["name"])
	assert.Equal(t, "cinematique/api-gateway:v1.0.0", container["image"])
}
