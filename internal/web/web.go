package web

import (
	"embed"
	"encoding/json"
)

const (
	viteManifestPath = "dist/.vite/manifest.json"
	viteDevServerURL = "http://localhost:5173/"
	viteDistPath     = "/dist/"
)

//go:embed all:dist
var FS embed.FS

type ViteManifestEntry struct {
	File string `json:"file"`
	Name string `json:"name"`
}

type ViteManifest map[string]ViteManifestEntry

type ViteResolver struct {
	manifest ViteManifest
	Dev      bool
}

func (r *ViteResolver) Setup() error {
	if r.Dev {
		return nil
	}

	file, err := FS.Open(viteManifestPath)

	if err != nil {
		return err
	}

	defer func() {
		_ = file.Close()
	}()

	if err := json.NewDecoder(file).Decode(&r.manifest); err != nil {
		return err
	}

	return nil
}

func (r *ViteResolver) resolveDevPath(path string) string {
	return viteDevServerURL + path
}

func (r *ViteResolver) resolveProdPath(path string) string {
	if entry, exists := r.manifest[path]; exists {
		return viteDistPath + entry.File
	}

	return r.resolveDevPath(path)
}

func (r *ViteResolver) GetPath(path string) string {
	if r.Dev {
		return r.resolveDevPath(path)
	}

	return r.resolveProdPath(path)
}
