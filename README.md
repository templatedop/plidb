# Swagger to Go Structs Generator

A CLI tool that parses Swagger/OpenAPI YAML files and generates Go request and response structs.

## Features

- Parses OpenAPI 3.x and Swagger 2.x YAML files
- Generates properly formatted Go structs with JSON tags
- Supports nested objects and arrays
- Handles various data types (string, integer, number, boolean, arrays, objects)
- Automatic PascalCase conversion for struct and field names
- Supports time.Time for date/date-time formats
- Generates separate files for each struct
- Configurable package name and output directory

## Installation

### Build from Source

```bash
go build -o swagger-gen ./cmd/swagger-gen
```

## Usage

### Basic Usage

```bash
./swagger-gen -input <path-to-swagger.yaml> -output <output-directory> -package <package-name>
```

### Command-line Flags

- `-input` (required): Path to the Swagger/OpenAPI YAML file
- `-output` (optional): Output directory for generated structs (default: `./generated`)
- `-package` (optional): Package name for generated structs (default: `models`)

### Examples

Generate structs from Quote.yaml:

```bash
./swagger-gen -input Quote.yaml -output ./generated/quote -package models
```

Generate structs with default output directory:

```bash
./swagger-gen -input approval.yml -package api
```

## Generated Output

The tool generates:

1. One Go file per struct
2. Struct names derived from paths and operation IDs
3. JSON tags for all fields
4. Proper Go types for OpenAPI types
5. `omitempty` tags for optional fields

### Example Generated Struct

```go
package models

import "time"

type QuoteCalculateRequest struct {
    AgeProofType string    `json:"age_proof_type,omitempty"`
    CeasingAge   int       `json:"ceasing_age"`
    DateOfBirth  time.Time `json:"date_Of_birth"`
    Frequency    string    `json:"frequency"`
    Gender       string    `json:"gender"`
    ProductId    int       `json:"product_id"`
    SumAssured   float64   `json:"sum_assured"`
}
```

## Type Mapping

| OpenAPI Type | Go Type |
|--------------|---------|
| string | string |
| string (date) | time.Time |
| string (date-time) | time.Time |
| integer | int |
| integer (int64) | int64 |
| number | float64 |
| number (float) | float32 |
| boolean | bool |
| array | []T |
| object | map[string]T or interface{} |

## Project Structure

```
.
├── cmd/
│   └── swagger-gen/
│       └── main.go          # CLI entry point
├── pkg/
│   ├── parser/
│   │   └── parser.go        # Swagger YAML parser
│   ├── generator/
│   │   └── generator.go     # Struct generator
│   └── writer/
│       └── writer.go        # File writer
├── generated/               # Output directory (created on first run)
├── go.mod
└── README.md
```

## Dependencies

- [kin-openapi](https://github.com/getkin/kin-openapi) - OpenAPI 3 implementation for Go

## License

MIT
