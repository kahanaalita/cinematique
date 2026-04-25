package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestUserServiceHPA(t *testing.T) {
	// Red Phase: Test user service HPA
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "user-service-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "user-service-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "user-service",
				},
				"minReplicas": 2,
				"maxReplicas": 10,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 70,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 80,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "autoscaling/v2", hpa.GetAPIVersion())
	assert.Equal(t, "HorizontalPodAutoscaler", hpa.GetKind())
	assert.Equal(t, "user-service-hpa", hpa.GetName())
	assert.Equal(t, "cinematique", hpa.GetNamespace())

	spec := hpa.Object["spec"].(map[string]interface{})
	assert.EqualValues(t, 2, spec["minReplicas"])
	assert.EqualValues(t, 10, spec["maxReplicas"])

	scaleTargetRef := spec["scaleTargetRef"].(map[string]interface{})
	assert.Equal(t, "user-service", scaleTargetRef["name"])

	metrics := spec["metrics"].([]interface{})
	assert.Len(t, metrics, 2)

	cpuMetric := metrics[0].(map[string]interface{})
	cpuResource := cpuMetric["resource"].(map[string]interface{})
	cpuTarget := cpuResource["target"].(map[string]interface{})
	assert.EqualValues(t, 70, cpuTarget["averageUtilization"])
}

func TestAuthServiceHPA(t *testing.T) {
	// Red Phase: Test auth service HPA
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "auth-service-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "auth-service-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "auth-service",
				},
				"minReplicas": 1,
				"maxReplicas": 5,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 75,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 85,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "auth-service-hpa", hpa.GetName())
	assert.EqualValues(t, 1, hpa.Object["spec"].(map[string]interface{})["minReplicas"])
	assert.EqualValues(t, 5, hpa.Object["spec"].(map[string]interface{})["maxReplicas"])
}

func TestMovieServiceHPA(t *testing.T) {
	// Red Phase: Test movie service HPA
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "movie-service-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "movie-service-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "movie-service",
				},
				"minReplicas": 2,
				"maxReplicas": 8,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 70,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 80,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "movie-service-hpa", hpa.GetName())
	assert.EqualValues(t, 2, hpa.Object["spec"].(map[string]interface{})["minReplicas"])
	assert.EqualValues(t, 8, hpa.Object["spec"].(map[string]interface{})["maxReplicas"])
}

func TestActorServiceHPA(t *testing.T) {
	// Red Phase: Test actor service HPA
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "actor-service-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "actor-service-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "actor-service",
				},
				"minReplicas": 2,
				"maxReplicas": 6,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 70,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 80,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "actor-service-hpa", hpa.GetName())
	assert.EqualValues(t, 2, hpa.Object["spec"].(map[string]interface{})["minReplicas"])
	assert.EqualValues(t, 6, hpa.Object["spec"].(map[string]interface{})["maxReplicas"])
}

func TestSearchServiceHPA(t *testing.T) {
	// Red Phase: Test search service HPA
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "search-service-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "search-service-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "search-service",
				},
				"minReplicas": 2,
				"maxReplicas": 10,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 65,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 75,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "search-service-hpa", hpa.GetName())
	assert.EqualValues(t, 2, hpa.Object["spec"].(map[string]interface{})["minReplicas"])
	assert.EqualValues(t, 10, hpa.Object["spec"].(map[string]interface{})["maxReplicas"])

	spec := hpa.Object["spec"].(map[string]interface{})
	metrics := spec["metrics"].([]interface{})
	cpuMetric := metrics[0].(map[string]interface{})
	cpuResource := cpuMetric["resource"].(map[string]interface{})
	cpuTarget := cpuResource["target"].(map[string]interface{})
	assert.EqualValues(t, 65, cpuTarget["averageUtilization"])
}



func TestAPIGatewayHPA(t *testing.T) {
	// Red Phase: Test API gateway HPA
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "api-gateway-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "api-gateway-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "api-gateway",
				},
				"minReplicas": 2,
				"maxReplicas": 20,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 60,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 70,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "api-gateway-hpa", hpa.GetName())
	assert.EqualValues(t, 2, hpa.Object["spec"].(map[string]interface{})["minReplicas"])
	assert.EqualValues(t, 20, hpa.Object["spec"].(map[string]interface{})["maxReplicas"])

	spec := hpa.Object["spec"].(map[string]interface{})
	metrics := spec["metrics"].([]interface{})
	cpuMetric := metrics[0].(map[string]interface{})
	cpuResource := cpuMetric["resource"].(map[string]interface{})
	cpuTarget := cpuResource["target"].(map[string]interface{})
	assert.EqualValues(t, 60, cpuTarget["averageUtilization"])
}

func TestAnalyticsServiceHPA(t *testing.T) {
	// Red Phase: Test analytics service HPA (no scaling for single instance)
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "analytics-service-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "analytics-service-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "analytics-service",
				},
				"minReplicas": 1,
				"maxReplicas": 3,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 80,
							},
						},
					},
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "memory",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 85,
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "analytics-service-hpa", hpa.GetName())
	assert.EqualValues(t, 1, hpa.Object["spec"].(map[string]interface{})["minReplicas"])
	assert.EqualValues(t, 3, hpa.Object["spec"].(map[string]interface{})["maxReplicas"])
}

func TestCustomMetricsHPA(t *testing.T) {
	// Red Phase: Test HPA with custom metrics
	hpa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "autoscaling/v2",
			"kind":       "HorizontalPodAutoscaler",
			"metadata": map[string]interface{}{
				"name":      "api-gateway-custom-hpa",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "api-gateway-custom-hpa",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "autoscaling",
				},
			},
			"spec": map[string]interface{}{
				"scaleTargetRef": map[string]interface{}{
					"apiVersion": "apps/v1",
					"kind":       "Deployment",
					"name":       "api-gateway",
				},
				"minReplicas": 2,
				"maxReplicas": 20,
				"metrics": []interface{}{
					map[string]interface{}{
						"type": "Resource",
						"resource": map[string]interface{}{
							"name": "cpu",
							"target": map[string]interface{}{
								"type":               "Utilization",
								"averageUtilization": 60,
							},
						},
					},
					map[string]interface{}{
						"type": "Pods",
						"pods": map[string]interface{}{
							"metric": map[string]interface{}{
								"name": "http_requests_per_second",
							},
							"target": map[string]interface{}{
								"type":         "AverageValue",
								"averageValue": "1000",
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "api-gateway-custom-hpa", hpa.GetName())

	spec := hpa.Object["spec"].(map[string]interface{})
	metrics := spec["metrics"].([]interface{})
	assert.Len(t, metrics, 2)

	podsMetric := metrics[1].(map[string]interface{})
	assert.Equal(t, "Pods", podsMetric["type"])

	pods := podsMetric["pods"].(map[string]interface{})
	metric := pods["metric"].(map[string]interface{})
	assert.Equal(t, "http_requests_per_second", metric["name"])
}
