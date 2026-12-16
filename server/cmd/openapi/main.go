package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/omkar273/snipple/server/internal/api"
)

func main() {
	if err := writeOpenAPI(); err != nil {
		fmt.Fprintln(os.Stderr, "openapi_failed:", err)
		os.Exit(1)
	}
}

func writeOpenAPI() error {
	files, err := api.Spec()
	if err != nil {
		return err
	}

	out := map[string][]byte{
		filepath.Join("..", "api", "openapi.yaml"):                  files.OpenAPI,
		filepath.Join("..", "api", "schemas", "saved-post.v1.json"): files.SavedPost,
	}

	for path, data := range out {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
		}

		if err := os.WriteFile(path, data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}
