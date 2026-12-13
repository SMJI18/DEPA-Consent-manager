package controllers

import (
	"bytes"
	"depa-consent-backend/docs"
	"depa-consent-backend/utils"
	"encoding/json"
	"html/template"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// GetOpenAPISpec returns the OpenAPI specification
func GetOpenAPISpec(c *gin.Context) {
	var spec interface{}
	err := yaml.Unmarshal(docs.OpenAPI, &spec)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to parse API specification")
		return
	}

	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, spec)
}

var apiReference = template.Must(template.New("API reference").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>DEPA Consent Manager API</title>
<style>
  body { color:#172520; background:#f5f7f5; margin:0; font:15px system-ui,sans-serif; }
  main { max-width:72rem; margin:auto; padding:2rem clamp(1rem,4vw,3rem); }
  a { color:#175f46; } ul { list-style:none; padding:0; }
  li { border-top:1px solid #dce4de; padding:.65rem 0; overflow-wrap:anywhere; }
  code { margin-right:.5rem; } small { color:#53635c; }
</style>
</head>
<body><main>
<h1>DEPA Consent Manager API</h1>
<p>Import the specification to inspect schemas and execute requests with your API client.</p>
<p><a href="openapi.json">OpenAPI specification</a> · <a href="postman-collection.json">Postman collection</a></p>
<h2>Operations</h2>
<ul>{{range .}}<li><code>{{.Method}} {{.Path}}</code> {{.Summary}}
<small>({{.Role}}{{if .Deprecated}}, deprecated{{end}})</small></li>{{end}}</ul>
</main></body></html>`))

func GetAPIDocumentation(c *gin.Context) {
	var spec struct {
		Paths map[string]map[string]struct {
			Summary    string
			Role       string `yaml:"x-authorized-role"`
			Deprecated bool
		}
	}
	if err := yaml.Unmarshal(docs.OpenAPI, &spec); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not read API reference")
		return
	}
	type entry struct {
		Method, Path, Summary, Role string
		Deprecated                  bool
	}
	operations := make([]entry, 0, len(spec.Paths))
	for _, route := range slices.Sorted(maps.Keys(spec.Paths)) {
		for _, method := range slices.Sorted(maps.Keys(spec.Paths[route])) {
			op := spec.Paths[route][method]
			operations = append(operations, entry{strings.ToUpper(method), route, op.Summary, op.Role, op.Deprecated})
		}
	}
	var html bytes.Buffer
	if err := apiReference.Execute(&html, operations); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not render API reference")
		return
	}
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	c.Data(http.StatusOK, "text/html; charset=utf-8", html.Bytes())
}

func GetPostmanCollection(c *gin.Context) {
	var spec struct {
		Paths map[string]map[string]struct {
			Summary     string
			Security    []map[string][]string
			RequestBody struct {
				Content map[string]struct{ Example interface{} }
			} `yaml:"requestBody"`
		}
	}
	if err := yaml.Unmarshal(docs.OpenAPI, &spec); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not generate API collection")
		return
	}
	items := []gin.H{}
	for _, path := range slices.Sorted(maps.Keys(spec.Paths)) {
		for _, method := range slices.Sorted(maps.Keys(spec.Paths[path])) {
			op := spec.Paths[path][method]
			request := gin.H{"method": strings.ToUpper(method), "url": "{{base_url}}" + strings.NewReplacer("{", "{{", "}", "}}").Replace(path)}
			if len(op.Security) > 0 {
				token := "{{user_token}}"
				if _, ok := op.Security[0]["ClientBearer"]; ok {
					token = "{{client_token}}"
				}
				request["auth"] = gin.H{"type": "bearer", "bearer": []gin.H{{"key": "token", "value": token, "type": "string"}}}
			}
			if example := op.RequestBody.Content["application/json"].Example; example != nil {
				raw, _ := json.MarshalIndent(example, "", "  ")
				request["header"] = []gin.H{{"key": "Content-Type", "value": "application/json"}}
				request["body"] = gin.H{"mode": "raw", "raw": string(raw)}
			}
			items = append(items, gin.H{"name": op.Summary, "request": request})
		}
	}
	variables := []gin.H{{"key": "base_url", "value": "http://127.0.0.1:8080"}}
	for _, key := range []string{"password", "client_id", "client_secret", "user_token", "client_token", "verification_code", "reset_code", "new_password", "organization_id", "user_id", "id", "delivery_id", "recipient_id"} {
		variables = append(variables, gin.H{"key": key, "value": ""})
	}
	c.JSON(http.StatusOK, gin.H{"info": gin.H{"name": "DEPA Consent Manager", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
		"item": items, "variable": variables})
}

func GetAPIMetrics(c *gin.Context) { GetAdminDashboard(c) }
