package k8s

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	k8syaml "k8s.io/apimachinery/pkg/util/yaml"
)

type manifestResourceKey struct {
	namespace string
	kind      string
	name      string
}

type manifestReference struct {
	resource manifestResourceKey
	key      string
	file     string
}

func TestManifestReferencesResolve(t *testing.T) {
	files := collectManifestFiles(t)
	resources := make(map[manifestResourceKey]map[string]struct{})
	var references []manifestReference

	for _, file := range files {
		docs := decodeManifestFile(t, file)
		for _, doc := range docs {
			kind := nestedString(doc, "kind")
			name := nestedString(doc, "metadata", "name")
			if kind == "" || name == "" {
				continue
			}

			key := manifestResourceKey{
				namespace: nestedString(doc, "metadata", "namespace"),
				kind:      kind,
				name:      name,
			}

			switch kind {
			case "Secret", "ConfigMap":
				if _, exists := resources[key]; !exists {
					resources[key] = make(map[string]struct{})
				}
				for dataKey := range nestedMap(doc, "data") {
					resources[key][dataKey] = struct{}{}
				}
			}

			references = append(references, collectManifestReferences(doc, file, key.namespace)...)
		}
	}

	for _, ref := range references {
		dataKeys, exists := resources[ref.resource]
		if !exists {
			t.Errorf("%s references missing %s %s/%s", ref.file, ref.resource.kind, ref.resource.namespace, ref.resource.name)
			continue
		}
		if ref.key == "" {
			continue
		}
		if _, exists := dataKeys[ref.key]; !exists {
			t.Errorf("%s references missing key %q in %s %s/%s", ref.file, ref.key, ref.resource.kind, ref.resource.namespace, ref.resource.name)
		}
	}
}

func TestManifestResourcesDoNotOverlapAcrossRootAndServiceSets(t *testing.T) {
	files := collectManifestFiles(t)
	resourceFiles := make(map[manifestResourceKey][]string)

	for _, file := range files {
		docs := decodeManifestFile(t, file)
		for _, doc := range docs {
			kind := nestedString(doc, "kind")
			name := nestedString(doc, "metadata", "name")
			if kind == "" || name == "" {
				continue
			}

			key := manifestResourceKey{
				namespace: nestedString(doc, "metadata", "namespace"),
				kind:      kind,
				name:      name,
			}
			resourceFiles[key] = append(resourceFiles[key], file)
		}
	}

	for key, files := range resourceFiles {
		if len(files) < 2 {
			continue
		}

		hasRoot := false
		hasService := false
		for _, file := range files {
			if strings.HasPrefix(file, "../services/") {
				hasService = true
				continue
			}
			hasRoot = true
		}

		if hasRoot && hasService {
			t.Errorf("resource %s %s/%s is duplicated between root and service manifests: %v", key.kind, key.namespace, key.name, files)
		}
	}
}

func collectManifestFiles(t *testing.T) []string {
	t.Helper()

	patterns := []string{
		"*.yaml",
		"*.yml",
		"../services/*/k8s/*.yaml",
		"../services/*/k8s/*.yml",
	}

	var files []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatalf("failed to glob %s: %v", pattern, err)
		}
		files = append(files, matches...)
	}

	return files
}

func decodeManifestFile(t *testing.T, file string) []map[string]interface{} {
	t.Helper()

	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("failed to read %s: %v", file, err)
	}

	decoder := k8syaml.NewYAMLOrJSONDecoder(bytes.NewReader(content), 4096)
	var docs []map[string]interface{}
	for {
		var doc map[string]interface{}
		if err := decoder.Decode(&doc); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("failed to decode %s: %v", file, err)
		}
		if len(doc) == 0 {
			continue
		}
		docs = append(docs, doc)
	}

	return docs
}

func collectManifestReferences(node interface{}, file, namespace string) []manifestReference {
	switch value := node.(type) {
	case map[string]interface{}:
		var refs []manifestReference
		if secretRef, ok := value["secretKeyRef"].(map[string]interface{}); ok {
			refs = append(refs, manifestReference{
				resource: manifestResourceKey{
					namespace: namespace,
					kind:      "Secret",
					name:      stringValue(secretRef["name"]),
				},
				key:  stringValue(secretRef["key"]),
				file: file,
			})
		}
		if configMapRef, ok := value["configMapKeyRef"].(map[string]interface{}); ok {
			refs = append(refs, manifestReference{
				resource: manifestResourceKey{
					namespace: namespace,
					kind:      "ConfigMap",
					name:      stringValue(configMapRef["name"]),
				},
				key:  stringValue(configMapRef["key"]),
				file: file,
			})
		}
		if secretVolume, ok := value["secret"].(map[string]interface{}); ok {
			refs = append(refs, manifestReference{
				resource: manifestResourceKey{
					namespace: namespace,
					kind:      "Secret",
					name:      stringValue(secretVolume["secretName"]),
				},
				file: file,
			})
		}
		if configMapVolume, ok := value["configMap"].(map[string]interface{}); ok {
			refs = append(refs, manifestReference{
				resource: manifestResourceKey{
					namespace: namespace,
					kind:      "ConfigMap",
					name:      stringValue(configMapVolume["name"]),
				},
				file: file,
			})
		}

		for _, nested := range value {
			refs = append(refs, collectManifestReferences(nested, file, namespace)...)
		}
		return refs
	case []interface{}:
		var refs []manifestReference
		for _, nested := range value {
			refs = append(refs, collectManifestReferences(nested, file, namespace)...)
		}
		return refs
	default:
		return nil
	}
}

func nestedString(data map[string]interface{}, path ...string) string {
	current := interface{}(data)
	for _, key := range path {
		next, ok := current.(map[string]interface{})
		if !ok {
			return ""
		}
		current, ok = next[key]
		if !ok {
			return ""
		}
	}
	return stringValue(current)
}

func nestedMap(data map[string]interface{}, path ...string) map[string]interface{} {
	current := interface{}(data)
	for _, key := range path {
		next, ok := current.(map[string]interface{})
		if !ok {
			return map[string]interface{}{}
		}
		current, ok = next[key]
		if !ok {
			return map[string]interface{}{}
		}
	}
	result, ok := current.(map[string]interface{})
	if !ok {
		return map[string]interface{}{}
	}
	return result
}

func stringValue(value interface{}) string {
	str, _ := value.(string)
	return str
}
