package restfulspec

import (
	"encoding/json"
	"github.com/efucloud/mock-runner/pkg/spec"
	"github.com/ghodss/yaml"
	"os"
	"testing"
)

func TestSchema(t *testing.T) {
	data, err := os.ReadFile("./account.yaml")
	if err != nil {
		t.Fatal(err)
	}
	data, err = yaml.YAMLToJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(data))
	var schemaProps spec.SchemaProps
	err = json.Unmarshal(data, &schemaProps)
	if err != nil {
		t.Fatal(err)
	}
}
