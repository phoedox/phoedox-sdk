package pdk

import (
	"fmt"
	"testing"
)

var sprintf = fmt.Sprintf

func TestManifestTypes(t *testing.T) {
	if _, err := ParseManifest([]byte(`{"type":"theme","id":"de.example.forest","name":"Forest","version":"1.0.0","engines":{"phoedox":">=1.0.0"}}`)); err != nil {
		t.Fatalf("theme without hostApi: %v", err)
	}
	if _, err := ParseManifest([]byte(`{"id":"de.example.x","name":"X","version":"1.0.0","engines":{"phoedox":">=1.0.0"}}`)); err == nil {
		t.Fatal("plugins need hostApi")
	}
	if _, err := ParseManifest([]byte(`{"type":"app","id":"de.example.x","name":"X","version":"1.0.0","engines":{"phoedox":">=1.0.0"},"permissions":["graph:read"]}`)); err == nil {
		t.Fatal("app templates have no permissions")
	}
	if _, err := ParseManifest([]byte(`{"type":"widget","id":"de.example.x","name":"X","version":"1.0.0","engines":{"phoedox":">=1.0.0"}}`)); err == nil {
		t.Fatal("unknown type")
	}
}

func TestManifestBlocks(t *testing.T) {
	base := `{"id":"com.phoedox.gantt","name":"Gantt","version":"1.0.0","hostApi":"1","engines":{"phoedox":">=1.0.0"},`
	ok := base + `"backend":{"wasm":"backend.wasm"},"frontend":{"module":"frontend.js"},"contributes":{"blocks":[{"id":"gantt","label":"Schedule","icon":"chart-gantt","element":"phx-gantt","board":true}]}}`
	m, err := ParseManifest([]byte(ok))
	if err != nil || len(m.Contributes.Blocks) != 1 || !m.Contributes.Blocks[0].Board {
		t.Fatalf("block manifest: %v %+v", err, m.Contributes)
	}
	for name, c := range map[string]string{
		"no backend":       base + `"contributes":{"blocks":[{"id":"gantt","label":"Schedule"}]}}`,
		"bad id":           base + `"backend":{"wasm":"b.wasm"},"contributes":{"blocks":[{"id":"Gantt-1","label":"Schedule"}]}}`,
		"no label":         base + `"backend":{"wasm":"b.wasm"},"contributes":{"blocks":[{"id":"gantt","label":" "}]}}`,
		"element, no ui":   base + `"backend":{"wasm":"b.wasm"},"contributes":{"blocks":[{"id":"gantt","label":"S","element":"phx-gantt"}]}}`,
		"element not phx-": base + `"backend":{"wasm":"b.wasm"},"frontend":{"module":"f.js"},"contributes":{"blocks":[{"id":"gantt","label":"S","element":"gantt-view"}]}}`,
	} {
		if _, err := ParseManifest([]byte(c)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestManifestSettings(t *testing.T) {
	base := `{"id":"com.phoedox.genealogy","name":"Family tree","version":"1.0.0","hostApi":"1","engines":{"phoedox":">=1.0.0"},"contributes":{"settings":%q}}`
	for path, ok := range map[string]bool{"schemas/settings.json": true, "settings.json": true, "../x.json": false, "/abs.json": false, "settings.yaml": false} {
		_, err := ParseManifest([]byte(sprintf(base, path)))
		if (err == nil) != ok {
			t.Errorf("settings %q: err %v, want ok=%v", path, err, ok)
		}
	}
}

func TestManifestPagesAndImporters(t *testing.T) {
	base := `{"id":"com.phoedox.genealogy","name":"Family tree","version":"1.0.0","hostApi":"1","engines":{"phoedox":">=1.0.0"},"contributes":{"mcpTools":[{"name":"genealogy.import_json"}],%s}}`
	ok := sprintf(base, `"pages":[{"id":"family-tree","label":"Family tree","icon":"git-fork","template":"`+"```familytree\\n@{{entity:relative}}\\n```"+`","i18n":{"de":{"label":"Stammbaum"}}}],
		"importers":[{"id":"json","label":"Family tree (JSON)","accept":[".json"],"sources":["file"],"tool":"genealogy.import_json"}]`)
	m, err := ParseManifest([]byte(ok))
	if err != nil || len(m.Contributes.Pages) != 1 || m.Contributes.Pages[0].I18n["de"].Label != "Stammbaum" || m.Contributes.Importers[0].Tool != "genealogy.import_json" {
		t.Fatalf("pages/importers: %v %+v", err, m.Contributes)
	}
	for name, c := range map[string]string{
		"page without template": `"pages":[{"id":"tree","label":"Tree","template":" "}]`,
		"page bad id":           `"pages":[{"id":"Tree","label":"Tree","template":"x"}]`,
		"page bad entity kind":  `"pages":[{"id":"tree","label":"Tree","template":"{{entity:Bad Kind}}"}]`,
		"page bad language":     `"pages":[{"id":"tree","label":"Tree","template":"x","i18n":{"german":{"label":"x"}}}]`,
		"importer unknown tool": `"importers":[{"id":"json","label":"JSON","tool":"genealogy.nope"}]`,
		"importer bad ending":   `"importers":[{"id":"json","label":"JSON","accept":["json"],"tool":"genealogy.import_json"}]`,
		"importer bad source":   `"importers":[{"id":"json","label":"JSON","sources":["ftp"],"tool":"genealogy.import_json"}]`,
		"duplicate page":        `"pages":[{"id":"tree","label":"A","template":"x"},{"id":"tree","label":"B","template":"y"}]`,
	} {
		if _, err := ParseManifest([]byte(sprintf(base, c))); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestManifestPagePreview(t *testing.T) {
	base := `{"id":"com.phoedox.genealogy","name":"Family tree","version":"1.0.0","hostApi":"1","engines":{"phoedox":">=1.0.0"},"contributes":{"pages":[{"id":"tree","label":"Tree","template":"x"%s}]}}`
	for c, ok := range map[string]bool{
		`,"preview":"previews/tree.svg","previewDark":"previews/tree-dark.svg"`: true,
		`,"preview":"tree.png"`:              true,
		`,"preview":"../tree.svg"`:           false,
		`,"preview":"tree.gif"`:              false,
		`,"previewDark":"previews/dark.svg"`: false,
	} {
		if _, err := ParseManifest([]byte(sprintf(base, c))); (err == nil) != ok {
			t.Errorf("%s: err %v, want ok=%v", c, err, ok)
		}
	}
}

func TestManifestDocumentTypes(t *testing.T) {
	base := `{"id":"com.phoedox.floorplan","name":"Floor plan","version":"1.0.0","hostApi":"1","engines":{"phoedox":">=1.0.0"},%s"contributes":{"documentTypes":[%s]}}`
	fe := `"frontend":{"module":"frontend/index.js"},`
	m, err := ParseManifest([]byte(sprintf(base, fe, `{"id":"plan","label":"Floor plan","icon":"land-plot","element":"phx-plan","wide":true,"i18n":{"de":{"label":"Grundriss"}}}`)))
	if err != nil || len(m.Contributes.DocumentTypes) != 1 || !m.Contributes.DocumentTypes[0].Wide || m.Contributes.DocumentTypes[0].I18n["de"].Label != "Grundriss" {
		t.Fatalf("document types: %v %+v", err, m.Contributes)
	}
	for name, c := range map[string][2]string{
		"no frontend": {"", `{"id":"plan","label":"Plan","element":"phx-plan"}`},
		"bad element": {fe, `{"id":"plan","label":"Plan","element":"plan"}`},
		"bad id":      {fe, `{"id":"Plan","label":"Plan","element":"phx-plan"}`},
		"no label":    {fe, `{"id":"plan","label":" ","element":"phx-plan"}`},
		"duplicate":   {fe, `{"id":"plan","label":"A","element":"phx-a"},{"id":"plan","label":"B","element":"phx-b"}`},
	} {
		if _, err := ParseManifest([]byte(sprintf(base, c[0], c[1]))); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
