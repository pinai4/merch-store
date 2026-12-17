package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fixture = "testdata/catalog.swagger.json"

// v3Spec is the part of an OpenAPI 3 document that the tests check.
type v3Spec struct {
	OpenAPI    string                            `json:"openapi"`
	Paths      map[string]map[string]v3Operation `json:"paths"`
	Components struct {
		Schemas map[string]v3Schema `json:"schemas"`
	} `json:"components"`
}

type v3Operation struct {
	OperationID string `json:"operationId"`
	Responses   map[string]struct {
		Content map[string]struct {
			Schema v3Schema `json:"schema"`
		} `json:"content"`
	} `json:"responses"`
}

type v3Schema struct {
	Ref        string              `json:"$ref"`
	Type       string              `json:"type"`
	Format     string              `json:"format"`
	Properties map[string]v3Schema `json:"properties"`
	Items      *v3Schema           `json:"items"`
}

func convertFixture(t *testing.T) []byte {
	t.Helper()
	in, err := os.ReadFile(fixture)
	require.NoError(t, err)
	out, err := convert(t.Context(), in)
	require.NoError(t, err)
	return out
}

func TestConvertKeepsPathsMethodsAndSchemas(t *testing.T) {
	var spec v3Spec
	require.NoError(t, json.Unmarshal(convertFixture(t), &spec))

	assert.Regexp(t, `^3\.0\.`, spec.OpenAPI)

	ops := map[string]string{}
	for path, methods := range spec.Paths {
		for method, op := range methods {
			ops[method+" "+path] = op.OperationID
		}
	}
	assert.Equal(t, map[string]string{
		"get /v1/products":      "CatalogService_ListProducts",
		"get /v1/products/{id}": "CatalogService_GetProduct",
	}, ops)

	assert.ElementsMatch(t,
		[]string{"ListProductsResponse", "Product", "Status"},
		slices.Collect(maps.Keys(spec.Components.Schemas)))
}

func TestConvertKeepsInt64AsString(t *testing.T) {
	var spec v3Spec
	require.NoError(t, json.Unmarshal(convertFixture(t), &spec))

	price := spec.Components.Schemas["Product"].Properties["priceCents"]
	assert.Equal(t, "string", price.Type)
	assert.Equal(t, "int64", price.Format)
}

func TestConvertRewritesReferences(t *testing.T) {
	var spec v3Spec
	require.NoError(t, json.Unmarshal(convertFixture(t), &spec))

	ok := spec.Paths["/v1/products/{id}"]["get"].Responses["200"]
	assert.Equal(t, "#/components/schemas/Product",
		ok.Content["application/json"].Schema.Ref)

	items := spec.Components.Schemas["ListProductsResponse"].Properties["products"].Items
	require.NotNil(t, items)
	assert.Equal(t, "#/components/schemas/Product", items.Ref)
}

func TestConvertIsDeterministic(t *testing.T) {
	first := convertFixture(t)
	for range 5 {
		assert.Equal(t, string(first), string(convertFixture(t)))
	}
	assert.Equal(t, byte('\n'), first[len(first)-1])
}

func TestConvertOrdersTopLevelKeys(t *testing.T) {
	assert.Equal(t,
		[]string{"openapi", "info", "tags", "paths", "components"},
		topLevelKeys(t, convertFixture(t)))
}

func TestOrderTopLevel(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "every key of the specification",
			in:   `{"tags":[],"servers":[],"security":[],"paths":{},"openapi":"3.0.3","info":{},"externalDocs":{},"components":{}}`,
			want: `{"openapi":"3.0.3","info":{},"servers":[],"tags":[],"paths":{},"components":{},"security":[],"externalDocs":{}}`,
		},
		{
			name: "other keys follow in alphabetical order",
			in:   `{"x-b":1,"paths":{},"x-a":2,"openapi":"3.0.3"}`,
			want: `{"openapi":"3.0.3","paths":{},"x-a":2,"x-b":1}`,
		},
		{
			name: "nested values are copied unchanged",
			in:   `{"info":{"version":"v1","title":"T"},"openapi":"3.0.3"}`,
			want: `{"openapi":"3.0.3","info":{"version":"v1","title":"T"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orderTopLevel([]byte(tt.in))
			require.NoError(t, err)
			// Byte comparison, because the order of the keys is what is tested.
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func TestConvertRejectsInvalidInput(t *testing.T) {
	_, err := convert(t.Context(), []byte(`{"swagger": `))
	assert.ErrorContains(t, err, "parse OpenAPI 2 spec")
}

func TestRunWritesOutputFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.openapi.json")
	require.NoError(t, run(t.Context(), fixture, out))

	got, err := os.ReadFile(out) //nolint:gosec // A file in t.TempDir.
	require.NoError(t, err)
	assert.Equal(t, string(convertFixture(t)), string(got))
}

// topLevelKeys returns the keys of a JSON object in the order they are written.
func topLevelKeys(t *testing.T, doc []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(doc))
	tok, err := dec.Token()
	require.NoError(t, err)
	require.Equal(t, json.Delim('{'), tok)

	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		require.NoError(t, err)
		key, ok := tok.(string)
		require.True(t, ok, "object key %v is not a string", tok)
		keys = append(keys, key)
		var skip json.RawMessage
		require.NoError(t, dec.Decode(&skip))
	}
	return keys
}
