package config

import (
	"encoding/json"
	"log"
	"os"
)

type Manifest map[string]struct {
	File string   `json:"file"`
	CSS  []string `json:"css"`
}

// LoadAssets reads the Vite manifest and returns JS/CSS entry points
// and a flag that signals development mode.
func LoadAssets() (js string, css string, dev bool) {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
	}

	if env == "dev" {
		// In dev we point to the Vite dev server
		return "http://localhost:5173/src/main.jsx", "", true
	}

	// Production – read manifest
	data, err := os.ReadFile("./frontend/dist/.vite/manifest.json")
	if err != nil {
		log.Printf("Manifest not found – falling back to dev defaults: %v", err)
		return "/assets/main.js", "", false
	}

	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		log.Fatalf("invalid manifest: %v", err)
	}

	entry := manifest["index.html"]
	js = "/" + entry.File
	if len(entry.CSS) > 0 {
		css = "/" + entry.CSS[0]
	}
	return js, css, false
}
