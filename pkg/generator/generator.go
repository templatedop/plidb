package generator

import (
	"crypto/md5"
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

// FieldInfo represents a field in a struct
type FieldInfo struct {
	Name        string
	Type        string
	JSONTag     string
	Comment     string
	IsRequired  bool
	OriginalTag string
}

// StructDefinition holds struct information before code generation
type StructDefinition struct {
	Name        string
	Description string
	Fields      []FieldInfo
	BaseStruct  string // Name of base struct if using embedding
}

// FieldGroup represents a group of common fields
type FieldGroup struct {
	Fields      []FieldInfo
	Signature   string
	StructNames []string
}

// GenerateStructs generates Go structs from OpenAPI spec
func GenerateStructs(spec *openapi3.T, packageName string) ([]StructFile, error) {
	var files []StructFile
	generated := make(map[string]bool)
	structDefs := make(map[string]*StructDefinition)

	// First pass: Collect all struct definitions
	if spec.Components != nil && spec.Components.Schemas != nil {
		for name, schemaRef := range spec.Components.Schemas {
			if generated[name] {
				continue
			}

			structDef := collectStructDefinition(name, schemaRef.Value, spec)
			if structDef != nil {
				structDefs[name] = structDef
				generated[name] = true
			}
		}
	}

	// Collect structs from request/response bodies in paths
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
								structDef := collectStructDefinition(name, content.Schema.Value, spec)
								if structDef != nil {
									structDefs[name] = structDef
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
									structDef := collectStructDefinition(name, content.Schema.Value, spec)
									if structDef != nil {
										structDefs[name] = structDef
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

	// Second pass: Find common field groups
	baseStructs := findCommonFieldGroups(structDefs)

	// Third pass: Generate code with base struct embedding
	allStructs := make(map[string]string)

	// Generate base structs first
	for baseName, baseFields := range baseStructs {
		structCode := generateStructCode(baseName, "", baseFields, "")
		allStructs[baseName] = structCode
	}

	// Generate main structs with embedding
	for name, structDef := range structDefs {
		structCode := generateStructCode(name, structDef.Description, structDef.Fields, structDef.BaseStruct)
		allStructs[name] = structCode
	}

	// Create files
	for name, code := range allStructs {
		file := StructFile{
			FileName: toSnakeCase(name) + ".go",
			Content:  buildFileContent(packageName, code),
		}
		files = append(files, file)
	}

	return files, nil
}

// collectStructDefinition collects struct field information
func collectStructDefinition(name string, schema *openapi3.Schema, spec *openapi3.T) *StructDefinition {
	if schema == nil || len(schema.Properties) == 0 {
		return nil
	}

	structDef := &StructDefinition{
		Name:        name,
		Description: schema.Description,
		Fields:      []FieldInfo{},
	}

	// Get all properties
	var propNames []string
	for propName := range schema.Properties {
		propNames = append(propNames, propName)
	}
	sort.Strings(propNames)

	// Collect fields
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

		field := FieldInfo{
			Name:        fieldName,
			Type:        fieldType,
			JSONTag:     jsonTag,
			Comment:     propSchema.Value.Description,
			IsRequired:  isRequired,
			OriginalTag: propName,
		}

		structDef.Fields = append(structDef.Fields, field)
	}

	return structDef
}

// findCommonFieldGroups identifies common field patterns across structs
func findCommonFieldGroups(structDefs map[string]*StructDefinition) map[string][]FieldInfo {
	const minOccurrences = 3 // Minimum number of structs to extract base struct
	const minFields = 2      // Minimum number of fields to be considered a pattern

	fieldGroupMap := make(map[string]*FieldGroup)

	// Analyze each struct for field patterns
	for structName, structDef := range structDefs {
		// Check various window sizes for field patterns
		for windowSize := minFields; windowSize <= len(structDef.Fields); windowSize++ {
			for i := 0; i <= len(structDef.Fields)-windowSize; i++ {
				fieldWindow := structDef.Fields[i : i+windowSize]
				signature := generateFieldSignature(fieldWindow)

				if group, exists := fieldGroupMap[signature]; exists {
					group.StructNames = append(group.StructNames, structName)
				} else {
					fieldGroupMap[signature] = &FieldGroup{
						Fields:      fieldWindow,
						Signature:   signature,
						StructNames: []string{structName},
					}
				}
			}
		}
	}

	// Extract groups that meet the criteria
	baseStructs := make(map[string][]FieldInfo)
	usedStructs := make(map[string]bool)

	// Sort by number of fields (descending) to prioritize larger patterns
	var groups []*FieldGroup
	for _, group := range fieldGroupMap {
		if len(group.StructNames) >= minOccurrences && len(group.Fields) >= minFields {
			groups = append(groups, group)
		}
	}

	sort.Slice(groups, func(i, j int) bool {
		return len(groups[i].Fields) > len(groups[j].Fields)
	})

	// Extract non-overlapping patterns
	for _, group := range groups {
		// Check if any struct in this group is already used
		hasUsed := false
		for _, structName := range group.StructNames {
			if usedStructs[structName] {
				hasUsed = true
				break
			}
		}

		if !hasUsed {
			// Create a base struct name
			baseName := fmt.Sprintf("Base%s", generateBaseStructName(group.Fields))
			baseStructs[baseName] = group.Fields

			// Update struct definitions to use this base struct
			for _, structName := range group.StructNames {
				if structDef, exists := structDefs[structName]; exists {
					structDef.BaseStruct = baseName
					structDef.Fields = removeCommonFields(structDef.Fields, group.Fields)
					usedStructs[structName] = true
				}
			}
		}
	}

	return baseStructs
}

// generateFieldSignature creates a unique signature for a field group
func generateFieldSignature(fields []FieldInfo) string {
	var parts []string
	for _, field := range fields {
		parts = append(parts, fmt.Sprintf("%s:%s:%s", field.OriginalTag, field.Type, field.JSONTag))
	}
	signature := strings.Join(parts, "|")
	return fmt.Sprintf("%x", md5.Sum([]byte(signature)))
}

// generateBaseStructName creates a descriptive name for a base struct
func generateBaseStructName(fields []FieldInfo) string {
	if len(fields) == 0 {
		return "Empty"
	}

	// Use first 2-3 field names to create a meaningful name
	var names []string
	for i := 0; i < len(fields) && i < 3; i++ {
		names = append(names, fields[i].Name)
	}

	return strings.Join(names, "")
}

// removeCommonFields removes fields that match the common pattern
func removeCommonFields(allFields, commonFields []FieldInfo) []FieldInfo {
	var remaining []FieldInfo

	// Create a signature map for common fields
	commonSigs := make(map[string]bool)
	for _, field := range commonFields {
		sig := fmt.Sprintf("%s:%s:%s", field.OriginalTag, field.Type, field.JSONTag)
		commonSigs[sig] = true
	}

	// Keep only fields that don't match common pattern
	for _, field := range allFields {
		sig := fmt.Sprintf("%s:%s:%s", field.OriginalTag, field.Type, field.JSONTag)
		if !commonSigs[sig] {
			remaining = append(remaining, field)
		}
	}

	return remaining
}

// generateStructCode generates Go struct code from field definitions
func generateStructCode(name, description string, fields []FieldInfo, baseStruct string) string {
	var sb strings.Builder

	// Add struct comment
	if description != "" {
		sb.WriteString(fmt.Sprintf("// %s %s\n", toPascalCase(name), description))
	}

	sb.WriteString(fmt.Sprintf("type %s struct {\n", toPascalCase(name)))

	// Add base struct embedding if present
	if baseStruct != "" {
		sb.WriteString(fmt.Sprintf("\t%s\n\n", baseStruct))
	}

	// Generate fields
	for _, field := range fields {
		// Add field comment
		if field.Comment != "" {
			sb.WriteString(fmt.Sprintf("\t// %s\n", field.Comment))
		}

		sb.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n", field.Name, field.Type, field.JSONTag))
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
