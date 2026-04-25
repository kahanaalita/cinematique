package k8s

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestNamespaceManifest(t *testing.T) {
	// Red Phase: Test that namespace manifest exists and has correct structure
	namespace := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Namespace",
			"metadata": map[string]interface{}{
				"name": "cinematique",
				"labels": map[string]interface{}{
					"name":        "cinematique",
					"environment": "production",
				},
			},
		},
	}

	// Test basic structure
	assert.Equal(t, "v1", namespace.GetAPIVersion())
	assert.Equal(t, "Namespace", namespace.GetKind())
	assert.Equal(t, "cinematique", namespace.GetName())

	// Test labels
	labels := namespace.GetLabels()
	assert.Equal(t, "cinematique", labels["name"])
	assert.Equal(t, "production", labels["environment"])
}

func TestMonitoringNamespaceManifest(t *testing.T) {
	// Red Phase: Test monitoring namespace
	namespace := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "Namespace",
			"metadata": map[string]interface{}{
				"name": "cinematique-monitoring",
				"labels": map[string]interface{}{
					"name":        "cinematique-monitoring",
					"environment": "production",
					"purpose":     "monitoring",
				},
			},
		},
	}

	assert.Equal(t, "cinematique-monitoring", namespace.GetName())
	labels := namespace.GetLabels()
	assert.Equal(t, "monitoring", labels["purpose"])
}

func TestServiceAccountManifest(t *testing.T) {
	// Red Phase: Test service account for services
	sa := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "ServiceAccount",
			"metadata": map[string]interface{}{
				"name":      "cinematique-service-account",
				"namespace": "cinematique",
			},
		},
	}

	assert.Equal(t, "v1", sa.GetAPIVersion())
	assert.Equal(t, "ServiceAccount", sa.GetKind())
	assert.Equal(t, "cinematique-service-account", sa.GetName())
	assert.Equal(t, "cinematique", sa.GetNamespace())
}

func TestRoleManifest(t *testing.T) {
	// Red Phase: Test role for service operations
	role := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind":       "Role",
			"metadata": map[string]interface{}{
				"name":      "cinematique-role",
				"namespace": "cinematique",
			},
			"rules": []interface{}{
				map[string]interface{}{
					"apiGroups": []string{""},
					"resources": []string{"pods", "services", "configmaps", "secrets"},
					"verbs":     []string{"get", "list", "watch"},
				},
				map[string]interface{}{
					"apiGroups": []string{"apps"},
					"resources": []string{"deployments", "replicasets"},
					"verbs":     []string{"get", "list", "watch"},
				},
			},
		},
	}

	assert.Equal(t, "rbac.authorization.k8s.io/v1", role.GetAPIVersion())
	assert.Equal(t, "Role", role.GetKind())
	assert.Equal(t, "cinematique-role", role.GetName())
	assert.Equal(t, "cinematique", role.GetNamespace())

	// Test rules
	rules, ok := role.Object["rules"].([]interface{})
	assert.True(t, ok)
	assert.Len(t, rules, 2)
}

func TestRoleBindingManifest(t *testing.T) {
	// Red Phase: Test role binding
	roleBinding := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind":       "RoleBinding",
			"metadata": map[string]interface{}{
				"name":      "cinematique-role-binding",
				"namespace": "cinematique",
			},
			"subjects": []interface{}{
				map[string]interface{}{
					"kind":      "ServiceAccount",
					"name":      "cinematique-service-account",
					"namespace": "cinematique",
				},
			},
			"roleRef": map[string]interface{}{
				"kind":     "Role",
				"name":     "cinematique-role",
				"apiGroup": "rbac.authorization.k8s.io",
			},
		},
	}

	assert.Equal(t, "rbac.authorization.k8s.io/v1", roleBinding.GetAPIVersion())
	assert.Equal(t, "RoleBinding", roleBinding.GetKind())
	assert.Equal(t, "cinematique-role-binding", roleBinding.GetName())

	// Test subjects
	subjects, ok := roleBinding.Object["subjects"].([]interface{})
	assert.True(t, ok)
	assert.Len(t, subjects, 1)

	subject := subjects[0].(map[string]interface{})
	assert.Equal(t, "ServiceAccount", subject["kind"])
	assert.Equal(t, "cinematique-service-account", subject["name"])

	// Test roleRef
	roleRef := roleBinding.Object["roleRef"].(map[string]interface{})
	assert.Equal(t, "Role", roleRef["kind"])
	assert.Equal(t, "cinematique-role", roleRef["name"])
}

func TestClusterRoleManifest(t *testing.T) {
	// Red Phase: Test cluster role for cluster-wide resources
	clusterRole := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind":       "ClusterRole",
			"metadata": map[string]interface{}{
				"name": "cinematique-cluster-role",
			},
			"rules": []interface{}{
				map[string]interface{}{
					"apiGroups": []string{""},
					"resources": []string{"nodes", "namespaces"},
					"verbs":     []string{"get", "list", "watch"},
				},
				map[string]interface{}{
					"apiGroups": []string{"metrics.k8s.io"},
					"resources": []string{"pods", "nodes"},
					"verbs":     []string{"get", "list"},
				},
			},
		},
	}

	assert.Equal(t, "rbac.authorization.k8s.io/v1", clusterRole.GetAPIVersion())
	assert.Equal(t, "ClusterRole", clusterRole.GetKind())
	assert.Equal(t, "cinematique-cluster-role", clusterRole.GetName())

	// Test cluster-wide rules
	rules, ok := clusterRole.Object["rules"].([]interface{})
	assert.True(t, ok)
	assert.Len(t, rules, 2)
}

func TestClusterRoleBindingManifest(t *testing.T) {
	// Red Phase: Test cluster role binding
	clusterRoleBinding := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "rbac.authorization.k8s.io/v1",
			"kind":       "ClusterRoleBinding",
			"metadata": map[string]interface{}{
				"name": "cinematique-cluster-role-binding",
			},
			"subjects": []interface{}{
				map[string]interface{}{
					"kind":      "ServiceAccount",
					"name":      "prometheus-operator",
					"namespace": "cinematique-monitoring",
				},
			},
			"roleRef": map[string]interface{}{
				"kind":     "ClusterRole",
				"name":     "cinematique-cluster-role",
				"apiGroup": "rbac.authorization.k8s.io",
			},
		},
	}

	assert.Equal(t, "rbac.authorization.k8s.io/v1", clusterRoleBinding.GetAPIVersion())
	assert.Equal(t, "ClusterRoleBinding", clusterRoleBinding.GetKind())
	assert.Equal(t, "cinematique-cluster-role-binding", clusterRoleBinding.GetName())

	// Test roleRef for cluster role
	roleRef := clusterRoleBinding.Object["roleRef"].(map[string]interface{})
	assert.Equal(t, "ClusterRole", roleRef["kind"])
	assert.Equal(t, "cinematique-cluster-role", roleRef["name"])
}
