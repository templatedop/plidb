package generator

import (
	"fmt"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// StructFile represents a generated Go file with structs
type StructFile struct {
	FileName string
	Content  string
}

// GenerateStructs generates Go structs from OpenAPI spec
func GenerateStructs(spec *openapi3.T, packageName string) ([]StructFile, error) {
	var files []StructFile
	generated := make(map[string]bool)

	// Generate structs from schemas
	if spec.Components != nil && spec.Components.Schemas != nil {
		for name, schemaRef := range spec.Components.Schemas {
			if generated[name] {
				continue
			}

			structCode := generateStruct(name, schemaRef.Value, spec, generated)
			if structCode != "" {
				file := StructFile{
					FileName: toSnakeCase(name) + ".go",
					Content:  buildFileContent(packageName, structCode),
				}
				files = append(files, file)
				generated[name] = true
			}
		}
	}

	// Generate structs from request/response bodies in paths
	if spec.Paths != nil {
		for path, pathItem := range spec.Paths.Map() {
			operations := []*openapi3.Operation{
				pathItem.Get,
				pathItem.Post,
				pathItem.Put,
				pathItem.Delete,
				pathItem.Patch,
			}

			for _, op := range operations {
				if op == nil {
					continue
				}

				// Generate request body structs
				if op.RequestBody != nil && op.RequestBody.Value != nil {
					for mediaType, content := range op.RequestBody.Value.Content {
						if strings.Contains(mediaType, "json") && content.Schema != nil {
							name := generateNameFromPath(path, op.OperationID, "Request")
							if !generated[name] {
								structCode := generateStruct(name, content.Schema.Value, spec, generated)
								if structCode != "" {
									file := StructFile{
										FileName: toSnakeCase(name) + ".go",
										Content:  buildFileContent(packageName, structCode),
									}
									files = append(files, file)
									generated[name] = true
								}
							}
						}
					}
				}

				// Generate response structs
				if op.Responses != nil {
					for statusCode, responseRef := range op.Responses.Map() {
						if responseRef.Value == nil {
							continue
						}
						for mediaType, content := range responseRef.Value.Content {
							if strings.Contains(mediaType, "json") && content.Schema != nil {
								name := generateNameFromPath(path, op.OperationID, fmt.Sprintf("Response%s", statusCode))
								if !generated[name] {
									structCode := generateStruct(name, content.Schema.Value, spec, generated)
									if structCode != "" {
										file := StructFile{
											FileName: toSnakeCase(name) + ".go",
											Content:  buildFileContent(packageName, structCode),
										}
										files = append(files, file)
										generated[name] = true
									}
								}
							}
						}
					}
				}
			}
		}
	}

	return files, nil
}

// generateStruct generates a Go struct from a schema
func generateStruct(name string, schema *openapi3.Schema, spec *openapi3.T, generated map[string]bool) string {
	if schema == nil {
		return ""
	}

	var sb strings.Builder

	// Add struct comment
	if schema.Description != "" {
		sb.WriteString(fmt.Sprintf("// %s %s\n", name, schema.Description))
	}

	sb.WriteString(fmt.Sprintf("type %s struct {\n", toPascalCase(name)))

	// Get all properties
	var propNames []string
	for propName := range schema.Properties {
		propNames = append(propNames, propName)
	}
	sort.Strings(propNames)

	// Generate fields
	for _, propName := range propNames {
		propSchema := schema.Properties[propName]
		if propSchema == nil || propSchema.Value == nil {
			continue
		}

		fieldName := toPascalCase(propName)
		fieldType := getGoType(propSchema.Value, spec)
		jsonTag := propName

		// Check if field is required
		isRequired := false
		for _, req := range schema.Required {
			if req == propName {
				isRequired = true
				break
			}
		}

		if !isRequired {
			jsonTag += ",omitempty"
		}

		// Add field comment
		if propSchema.Value.Description != "" {
			sb.WriteString(fmt.Sprintf("\t// %s\n", propSchema.Value.Description))
		}

		sb.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n", fieldName, fieldType, jsonTag))
	}

	sb.WriteString("}\n")

	return sb.String()
}

// getGoType converts OpenAPI type to Go type
func getGoType(schema *openapi3.Schema, spec *openapi3.T) string {
	// Handle missing type
	if schema.Type == nil || len(*schema.Type) == 0 {
		return "interface{}"
	}

	// Get the first type from the slice
	schemaType := (*schema.Type)[0]

	switch schemaType {
	case "string":
		if schema.Format == "date" || schema.Format == "date-time" {
			return "time.Time"
		}
		if len(schema.Enum) > 0 {
			return "string"
		}
		return "string"

	case "integer":
		if schema.Format == "int64" {
			return "int64"
		}
		return "int"

	case "number":
		if schema.Format == "float" {
			return "float32"
		}
		return "float64"

	case "boolean":
		return "bool"

	case "array":
		if schema.Items != nil && schema.Items.Value != nil {
			itemType := getGoType(schema.Items.Value, spec)
			return "[]" + itemType
		}
		return "[]interface{}"

	case "object":
		if schema.AdditionalProperties.Has != nil && *schema.AdditionalProperties.Has {
			if schema.AdditionalProperties.Schema != nil && schema.AdditionalProperties.Schema.Value != nil {
				valueType := getGoType(schema.AdditionalProperties.Schema.Value, spec)
				return fmt.Sprintf("map[string]%s", valueType)
			}
			return "map[string]interface{}"
		}
		return "interface{}"

	default:
		return "interface{}"
	}
}

// buildFileContent builds the complete Go file content
func buildFileContent(packageName, structCode string) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("package %s\n\n", packageName))

	// Check if we need time import
	if strings.Contains(structCode, "time.Time") {
		sb.WriteString("import \"time\"\n\n")
	}

	sb.WriteString(structCode)

	return sb.String()
}

// generateNameFromPath generates a struct name from path and operation
func generateNameFromPath(path, operationID, suffix string) string {
	if operationID != "" {
		return toPascalCase(operationID) + suffix
	}

	// Clean path and convert to name
	cleanPath := strings.ReplaceAll(path, "/", "_")
	cleanPath = strings.ReplaceAll(cleanPath, "{", "")
	cleanPath = strings.ReplaceAll(cleanPath, "}", "")
	cleanPath = strings.Trim(cleanPath, "_")

	return toPascalCase(cleanPath) + suffix
}

// toPascalCase converts a string to PascalCase
func toPascalCase(s string) string {
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "/", "_")

	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[0:1]) + part[1:]
		}
	}

	return strings.Join(parts, "")
}

// toSnakeCase converts a string to snake_case
func toSnakeCase(s string) string {
	var result strings.Builder

	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}

	return strings.ToLower(result.String())
}
