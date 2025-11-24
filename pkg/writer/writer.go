package writer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/templatedop/plidb/pkg/generator"
)

// WriteStructs writes generated structs to files
func WriteStructs(outputDir string, files []generator.StructFile) error {
	// Create output directory if it doesn't exist
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write each struct file
	for _, file := range files {
		filePath := filepath.Join(outputDir, file.FileName)

		err := os.WriteFile(filePath, []byte(file.Content), 0644)
		if err != nil {
			return fmt.Errorf("failed to write file %s: %w", filePath, err)
		}

		fmt.Printf("  ✓ Generated: %s\n", filePath)
	}

	return nil
}
