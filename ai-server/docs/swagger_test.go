package docs

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestSwaggerYAML 验证提交的接口文档是可解析的OpenAPI YAML。
func TestSwaggerYAML(t *testing.T) {
	body, err := os.ReadFile("swagger.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(body, &document); err != nil {
		t.Fatal(err)
	}
	if document["openapi"] != "3.0.3" || document["paths"] == nil {
		t.Fatalf("Swagger缺少openapi或paths: %+v", document)
	}
}
