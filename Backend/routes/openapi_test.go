package routes

import (
	"depa-consent-backend/docs"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

func TestOpenAPIRegisteredRoutes(t *testing.T) {
	var spec struct {
		Paths map[string]map[string]struct {
			Security  []map[string][]string
			Role      string `yaml:"x-authorized-role"`
			Responses map[string]interface{}
		}
	}
	if err := yaml.Unmarshal(docs.OpenAPI, &spec); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	RegisterRoutes(r, nil)
	parameter := regexp.MustCompile(`:(\w+)`)
	registered := map[string]bool{}
	for _, route := range r.Routes() {
		path := parameter.ReplaceAllString(route.Path, `{${1}}`)
		method := strings.ToLower(route.Method)
		registered[method+" "+path] = true
		op, found := spec.Paths[path][method]
		if !found || op.Role == "" || len(op.Responses) == 0 {
			t.Errorf("missing documentation for %s %s", route.Method, path)
		}
		if (op.Role == "public") != (len(op.Security) == 0) {
			t.Errorf("inconsistent security metadata for %s %s", route.Method, path)
		}
	}
	for path, methods := range spec.Paths {
		for method := range methods {
			if !registered[method+" "+path] {
				t.Errorf("documented endpoint is not registered: %s %s", method, path)
			}
		}
	}
	t.Logf("Checked %d registered operations", len(registered))
}
