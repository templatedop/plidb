package parser

import (
	"github.com/getkin/kin-openapi/openapi3"
)

// ParseSwaggerFile parses a Swagger/OpenAPI YAML file and returns the spec
func ParseSwaggerFile(filePath string) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true

	spec, err := loader.LoadFromFile(filePath)
	if err != nil {
		return nil, err
	}

	// Note: We skip strict validation to allow files with minor issues
	// The spec is still usable for struct generation

	return spec, nil
}
