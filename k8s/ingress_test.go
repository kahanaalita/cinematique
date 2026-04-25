package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestAPIGatewayIngress(t *testing.T) {
	ingress := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "Ingress",
			"metadata": map[string]interface{}{
				"name":      "api-gateway-ingress",
				"namespace": "cinematique",
				"labels": map[string]interface{}{
					"app.kubernetes.io/name":      "api-gateway-ingress",
					"app.kubernetes.io/part-of":   "cinematique",
					"app.kubernetes.io/component": "api-gateway",
				},
				"annotations": map[string]interface{}{
					"nginx.ingress.kubernetes.io/ssl-redirect":      "true",
					"nginx.ingress.kubernetes.io/limit-rps":         "20",
					"nginx.ingress.kubernetes.io/enable-cors":       "true",
					"nginx.ingress.kubernetes.io/cors-allow-origin": "https://cinematique.local",
				},
			},
			"spec": map[string]interface{}{
				"ingressClassName": "nginx",
				"tls": []interface{}{
					map[string]interface{}{
						"hosts":      []interface{}{"api.cinematique.local"},
						"secretName": "cinematique-api-tls",
					},
				},
				"rules": []interface{}{
					map[string]interface{}{
						"host": "api.cinematique.local",
						"http": map[string]interface{}{
							"paths": []interface{}{
								map[string]interface{}{
									"path":     "/",
									"pathType": "Prefix",
									"backend": map[string]interface{}{
										"service": map[string]interface{}{
											"name": "api-gateway",
											"port": map[string]interface{}{
												"number": int64(8080),
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	assert.Equal(t, "networking.k8s.io/v1", ingress.GetAPIVersion())
	assert.Equal(t, "Ingress", ingress.GetKind())
	assert.Equal(t, "api-gateway-ingress", ingress.GetName())
	assert.Equal(t, "cinematique", ingress.GetNamespace())

	annotations := ingress.Object["metadata"].(map[string]interface{})["annotations"].(map[string]interface{})
	assert.Equal(t, "true", annotations["nginx.ingress.kubernetes.io/ssl-redirect"])
	assert.Equal(t, "20", annotations["nginx.ingress.kubernetes.io/limit-rps"])
	assert.Equal(t, "true", annotations["nginx.ingress.kubernetes.io/enable-cors"])

	spec := ingress.Object["spec"].(map[string]interface{})
	assert.Equal(t, "nginx", spec["ingressClassName"])

	tls := spec["tls"].([]interface{})
	assert.Len(t, tls, 1)
	assert.Equal(t, "cinematique-api-tls", tls[0].(map[string]interface{})["secretName"])

	rules := spec["rules"].([]interface{})
	assert.Len(t, rules, 1)
	rule := rules[0].(map[string]interface{})
	assert.Equal(t, "api.cinematique.local", rule["host"])

	paths := rule["http"].(map[string]interface{})["paths"].([]interface{})
	assert.Len(t, paths, 1)
	path := paths[0].(map[string]interface{})
	assert.Equal(t, "/", path["path"])
	assert.Equal(t, "Prefix", path["pathType"])

	service := path["backend"].(map[string]interface{})["service"].(map[string]interface{})
	assert.Equal(t, "api-gateway", service["name"])
	assert.EqualValues(t, 8080, service["port"].(map[string]interface{})["number"])
}
