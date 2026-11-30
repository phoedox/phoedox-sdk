// Package pdk is the Go plugin development kit for Phoedox backend plugins.
// Plugins are compiled to WASM (GOOS=wasip1 or TinyGo) and run in the
// Phoedox host via Extism. The host API itself is in hostapi_wasm.go.
package pdk

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// HostAPI is the host API major version this SDK targets.
const HostAPI = "1"

// Item types of the store (manifest "type").
const (
	TypePlugin = "plugin"
	TypeTheme  = "theme" // theme.json + optional theme.css
	TypeApp    = "app"   // app template: app.json + files/…
)

// Manifest mirrors schema/phoedox-plugin.schema.json.
type Manifest struct {
	// Type is plugin (default), theme or app.
	Type        string  `json:"type,omitempty"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	HostAPI     string  `json:"hostApi"`
	Engines     Engines `json:"engines"`
	Description string  `json:"description,omitempty"`
	// Icon is a Lucide icon name (kebab-case, e.g. battery-charging). With
	// the category it makes the plugin's tile in the store and the instance.
	Icon string `json:"icon,omitempty"`
	// Category picks the tile colour and the store section (Categories);
	// empty means other.
	Category string `json:"category,omitempty"`
	// Logo is an SVG file at the package root (e.g. logo.svg) shown instead
	// of the tile: the product's own logo where its brand guidelines allow
	// it (ADR-0090). LogoDark is the variant for dark backgrounds.
	Logo     string `json:"logo,omitempty"`
	LogoDark string `json:"logoDark,omitempty"`
	// Screenshots are images in the package (screenshots/…, PNG, JPEG or WebP) shown in the store.
	Screenshots  []Screenshot `json:"screenshots,omitempty"`
	Backend      *Backend     `json:"backend,omitempty"`
	Frontend     *Frontend    `json:"frontend,omitempty"`
	CriticalPath bool         `json:"criticalPath,omitempty"`
	Contributes  Contributes  `json:"contributes,omitempty"`
	// Permissions: net:fetch:<host> for a fixed host, net:fetch:config for
	// the hosts of the addresses the project owner sets (secrets url, *_url).
	Permissions []string        `json:"permissions,omitempty"`
	License     json.RawMessage `json:"license,omitempty"`
}

// Screenshot is an image of the plugin in use.
type Screenshot struct {
	File    string `json:"file"`
	Caption string `json:"caption,omitempty"`
}

// MaxScreenshots limits the screenshots of a plugin.
const MaxScreenshots = 6

// Categories of the store (manifest "category"); each has a colour.
var Categories = []string{"home", "network", "servers", "cloud", "monitoring", "development", "records", "blocks", "other"}

type Engines struct {
	Phoedox string `json:"phoedox"`
}

type Backend struct {
	Wasm     string `json:"wasm"`
	MemoryMB int    `json:"memoryMb,omitempty"`
}

type Frontend struct {
	Module string `json:"module"`
}

type Contributes struct {
	Kinds     []Kind     `json:"kinds,omitempty"`
	Relations []Relation `json:"relations,omitempty"`
	MCPTools  []MCPTool  `json:"mcpTools,omitempty"`
	Events    []string   `json:"events,omitempty"`
	// Blocks are content blocks for pages (ADR-0086): a fenced block whose
	// info string is the block's id. The backend draws it (export
	// block_render → SVG and problems), so it shows in the web app, the
	// mobile app, published pages and on whiteboards; an optional frontend
	// element makes it interactive in the web app and the mobile app.
	Blocks []Block `json:"blocks,omitempty"`
	// Settings is a JSON Schema file with the plugin's options per project
	// (top-level properties of type boolean, string with or without enum,
	// integer or number; title, description, default). Project owners set
	// them in the project's plugin settings; the backend reads them with
	// Settings. Texts may be translated with "x-i18n": {"de": {"title": …,
	// "description": …, "enum": {"value": "label"}}}.
	Settings string `json:"settings,omitempty"`
	// Pages are page templates (ADR-0098): entries in the "new page" type
	// picker that create a Markdown page from the template.
	Pages []Page `json:"pages,omitempty"`
	// Importers appear in the project's import dialog (ADR-0098): people
	// choose one, upload a file and the plugin's tool imports it.
	Importers []Importer `json:"importers,omitempty"`
	// DocumentTypes are types of documents (ADR-0087): the frontend element
	// shows and edits a document; its content is a JSON object Phoedox
	// stores. Optional backend exports: doc_validate checks content before
	// it is saved (from the web app, AI clients or other plugins),
	// doc_saved runs after it was saved (pdk.DocSavedInput, e.g. to update
	// the graph), doc_render draws it as SVG (pdk.DocRenderInput) for
	// publications, the offline copy and printing.
	DocumentTypes []DocType `json:"documentTypes,omitempty"`

	// Tabs are tabs of a project, Screens full-screen views and
	// DocumentActions buttons on documents that open a screen (ADR-0087).
	Tabs            []TabDef       `json:"tabs,omitempty"`
	Screens         []ScreenDef    `json:"screens,omitempty"`
	DocumentActions []DocActionDef `json:"documentActions,omitempty"`
}

// DocType is a document type a plugin adds. The element gets the
// properties project, doc, content, editable and locale and sends changes
// as a "phx-change" event with {content}.
type DocType struct {
	// ID is the document type: 2–30 lowercase letters and digits; core
	// types (markdown, board, whiteboard …) cannot be taken over.
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	// Icon is a Lucide name.
	Icon string `json:"icon,omitempty"`
	// Element is the frontend element (phx-<name>) that shows the document.
	Element string           `json:"element"`
	I18n    map[string]Texts `json:"i18n,omitempty"`
	// Wide: the element uses the full width of the page.
	Wide bool `json:"wide,omitempty"`
	// Drafts: people edit in a shared draft and publish it (live editing
	// with several people, review); the element gets the draft's content.
	Drafts bool `json:"drafts,omitempty"`
}

// Texts are a label and description in another language (by language code).
type Texts struct {
	Label       string `json:"label,omitempty"`
	Description string `json:"description,omitempty"`
}

// Page is a page template offered in the "new page" type picker.
type Page struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	// Icon is a Lucide name.
	Icon string `json:"icon,omitempty"`
	// Template is the page's Markdown (up to 64 KB). {{entity:<kind>}}
	// asks for an entry of that kind and is replaced by its slug.
	Template string `json:"template"`
	// I18n translates label and description, e.g. {"de": {"label": …}}.
	I18n map[string]Texts `json:"i18n,omitempty"`
	// Preview is a picture in the package (SVG, PNG or WebP, about 4:3,
	// shown 92 px high) for the type picker; PreviewDark is its variant for
	// dark themes. Without it the picker shows the icon.
	Preview     string `json:"preview,omitempty"`
	PreviewDark string `json:"previewDark,omitempty"`
}

// Importer is an entry of the import dialog. Tool is one of the plugin's
// MCP tools; it is called with {content, filename, dry_run} (content as
// text) and returns a summary. With dry_run it only counts.
type Importer struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
	// Accept lists file endings like .ged or .json.
	Accept []string `json:"accept,omitempty"`
	// Sources: file (default); url is reserved for later.
	Sources []string         `json:"sources,omitempty"`
	Tool    string           `json:"tool"`
	I18n    map[string]Texts `json:"i18n,omitempty"`
}

// MaxTemplate is the largest page template in bytes.
const MaxTemplate = 64 << 10

// Block is a content block kind a plugin adds.
type Block struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Icon is a Lucide name for menus.
	Icon string `json:"icon,omitempty"`
	// Element is the frontend element (phx-<name>) that shows the block
	// interactively; without it the backend's picture is shown.
	Element string `json:"element,omitempty"`
	// Board: the block may be placed on whiteboards.
	Board bool `json:"board,omitempty"`
	// Live: on whiteboards the element runs interactively (e.g. a poll),
	// not only its picture. Needs Board and Element.
	Live bool `json:"live,omitempty"`
	// Size is the block's size when it is placed on a whiteboard.
	Size *BlockSize `json:"size,omitempty"`
	// Example is a source to start from (slash command, whiteboard tool).
	Example string `json:"example,omitempty"`
}

// BlockSize is a width and height on a whiteboard (80–2000 each).
type BlockSize struct {
	W int `json:"w"`
	H int `json:"h"`
}

type Kind struct {
	ID     string `json:"id"`
	Schema string `json:"schema,omitempty"`
	Icon   string `json:"icon,omitempty"`
}

type Relation struct {
	ID   string   `json:"id"`
	From []string `json:"from"`
	To   []string `json:"to"`
	Card string   `json:"card,omitempty"`
}

type MCPTool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Input       string `json:"input,omitempty"` // JSON Schema file of the arguments
	// Control marks tools that act on the physical world (switching,
	// restarting). Only editors run them; AI calls become suggestions.
	Control bool `json:"control,omitempty"`
	// TimeoutSec limits one call (1–60 s, default 10).
	TimeoutSec int `json:"timeoutSec,omitempty"`
	// Target names the entry a control tool acts on (sharing single
	// devices, AI control per device).
	Target *ToolTarget `json:"target,omitempty"`
}

// ToolTarget points from a tool argument to an entry: without Attr the
// argument is the slug of an entry of a kind the plugin contributes, with
// Attr it matches that attribute of any entry.
type ToolTarget struct {
	Arg  string `json:"arg"`
	Attr string `json:"attr,omitempty"`
}

var (
	argRe     = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	idRe      = regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9-]+)+$`)
	semverRe  = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	permRe    = regexp.MustCompile(`^(graph|docs|assets|events|ai|ha):(read|write|use|emit|control)(:[a-z0-9_,]+)?$|^graph:link$|^notify:send$|^net:fetch:[a-z0-9.-]+$|^secrets:[a-z0-9_]+$`)
	kindRe    = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	toolRe    = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*$`)
	eventRe   = regexp.MustCompile(`^(\*|[a-z_]+\.(\*|[a-z_]+))$|^schedule:every=\d+(s|m|h)$`)
	iconRe    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	shotRe    = regexp.MustCompile(`^screenshots/[A-Za-z0-9._-]+\.(png|jpe?g|webp)$`)
	logoRe    = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*\.svg$`)
	blockRe   = regexp.MustCompile(`^[a-z][a-z0-9]{1,29}$`)
	elementRe = regexp.MustCompile(`^phx-[a-z0-9]+(-[a-z0-9]+)*$`)
	pageRe    = regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)
	previewRe = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._/-]*\.(svg|png|webp)$`)
	acceptRe  = regexp.MustCompile(`^\.[a-z0-9]{1,10}$`)
	langRe    = regexp.MustCompile(`^[a-z]{2}(-[A-Z]{2})?$`)
	entityRe  = regexp.MustCompile(`\{\{entity:([^}]*)\}\}`)
	rangeRe   = regexp.MustCompile(`^((>=|<=|>|<|=)?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?\s*)+$`)
	maxMemory = 256
)

// Kind is the item type (plugin when not set).
func (m Manifest) Kind() string {
	if m.Type == "" {
		return TypePlugin
	}
	return m.Type
}

// ParseManifest decodes and validates a manifest.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("manifest: %w", err)
	}
	return m, m.Validate()
}

// Validate checks the fields the host relies on.
func (m Manifest) Validate() error {
	switch {
	case !idRe.MatchString(m.ID):
		return fmt.Errorf("manifest: id %q must be reverse-DNS like de.example.ups", m.ID)
	case m.Name == "":
		return fmt.Errorf("manifest: name is required")
	case !semverRe.MatchString(m.Version):
		return fmt.Errorf("manifest: version %q is not SemVer", m.Version)
	case m.Kind() == TypePlugin && m.HostAPI == "":
		return fmt.Errorf("manifest: hostApi is required")
	case m.Kind() != TypePlugin && m.Kind() != TypeTheme && m.Kind() != TypeApp:
		return fmt.Errorf("manifest: type %q must be plugin, theme or app", m.Type)
	case m.Kind() != TypePlugin && (m.Backend != nil || m.Frontend != nil || len(m.Permissions) > 0):
		return fmt.Errorf("manifest: themes and app templates have no backend, frontend or permissions")
	case m.Engines.Phoedox == "":
		return fmt.Errorf("manifest: engines.phoedox is required")
	}
	if !rangeRe.MatchString(m.Engines.Phoedox) {
		return fmt.Errorf("manifest: engines.phoedox %q must be a range like >=1.4.0 <2.0.0", m.Engines.Phoedox)
	}
	for _, k := range m.Contributes.Kinds {
		if !kindRe.MatchString(k.ID) {
			return fmt.Errorf("manifest: kind %q must be lowercase letters, digits and _", k.ID)
		}
	}
	for _, t := range m.Contributes.MCPTools {
		if !toolRe.MatchString(t.Name) {
			return fmt.Errorf("manifest: tool name %q is invalid", t.Name)
		}
		if t.TimeoutSec < 0 || t.TimeoutSec > 60 {
			return fmt.Errorf("manifest: tool %s: timeoutSec must be between 1 and 60", t.Name)
		}
		if t.Target != nil && (!argRe.MatchString(t.Target.Arg) || (t.Target.Attr != "" && !argRe.MatchString(t.Target.Attr)) || !t.Control) {
			return fmt.Errorf("manifest: tool %s: target needs control and arg/attr of lowercase letters, digits and _", t.Name)
		}
	}
	for _, b := range m.Contributes.Blocks {
		switch {
		case !blockRe.MatchString(b.ID):
			return fmt.Errorf("manifest: block %q must be 2–30 lowercase letters and digits", b.ID)
		case strings.TrimSpace(b.Label) == "" || utf8.RuneCountInString(b.Label) > 60:
			return fmt.Errorf("manifest: block %s needs a label of at most 60 characters", b.ID)
		case b.Element != "" && !elementRe.MatchString(b.Element):
			return fmt.Errorf("manifest: block %s: element %q must be phx-<name>", b.ID, b.Element)
		case b.Element != "" && m.Frontend == nil:
			return fmt.Errorf("manifest: block %s has an element but the plugin has no frontend", b.ID)
		case m.Backend == nil:
			return fmt.Errorf("manifest: block %s needs a backend that exports block_render", b.ID)
		case b.Icon != "" && (len(b.Icon) > 40 || !iconRe.MatchString(b.Icon)):
			return fmt.Errorf("manifest: block %s: icon %q must be a Lucide name", b.ID, b.Icon)
		case len(b.Example) > 4096:
			return fmt.Errorf("manifest: block %s: example longer than 4096 bytes", b.ID)
		case b.Live && (!b.Board || b.Element == ""):
			return fmt.Errorf("manifest: block %s: live needs board and an element", b.ID)
		case b.Size != nil && (b.Size.W < 80 || b.Size.W > 2000 || b.Size.H < 80 || b.Size.H > 2000):
			return fmt.Errorf("manifest: block %s: size must be 80–2000 wide and high", b.ID)
		}
	}
	if err := m.validatePages(); err != nil {
		return err
	}
	if s := m.Contributes.Settings; s != "" && (!strings.HasSuffix(s, ".json") || strings.Contains(s, "..") || strings.HasPrefix(s, "/")) {
		return fmt.Errorf("manifest: settings %q must be a JSON Schema file in the package, like schemas/settings.json", s)
	}
	for _, e := range m.Contributes.Events {
		if !eventRe.MatchString(e) {
			return fmt.Errorf("manifest: event %q must be schedule:every=<n>s|m|h or a type like entity.saved", e)
		}
	}
	if m.Backend != nil && (m.Backend.MemoryMB < 0 || m.Backend.MemoryMB > maxMemory) {
		return fmt.Errorf("manifest: backend.memoryMb must be between 1 and %d", maxMemory)
	}
	if m.Icon != "" && (len(m.Icon) > 40 || !iconRe.MatchString(m.Icon)) {
		return fmt.Errorf("manifest: icon %q must be a Lucide name like battery-charging", m.Icon)
	}
	if m.Category != "" && !slices.Contains(Categories, m.Category) {
		return fmt.Errorf("manifest: category %q must be one of %s", m.Category, strings.Join(Categories, ", "))
	}
	for _, l := range []string{m.Logo, m.LogoDark} {
		if l != "" && !logoRe.MatchString(l) {
			return fmt.Errorf("manifest: logo %q must be an SVG file at the package root, like logo.svg", l)
		}
	}
	if m.LogoDark != "" && m.Logo == "" {
		return fmt.Errorf("manifest: logoDark needs logo")
	}
	if len(m.Screenshots) > MaxScreenshots {
		return fmt.Errorf("manifest: at most %d screenshots", MaxScreenshots)
	}
	for _, sc := range m.Screenshots {
		if !shotRe.MatchString(sc.File) || strings.Contains(sc.File, "..") {
			return fmt.Errorf("manifest: screenshot %q must be a PNG, JPEG or WebP file in screenshots/", sc.File)
		}
		if utf8.RuneCountInString(sc.Caption) > 140 {
			return fmt.Errorf("manifest: screenshot caption of %s is longer than 140 characters", sc.File)
		}
	}
	for _, p := range m.Permissions {
		if !permRe.MatchString(p) {
			return fmt.Errorf("manifest: unknown permission %q", p)
		}
	}
	return nil
}

// validatePages checks page templates and importers (ADR-0098).
func (m Manifest) validatePages() error {
	texts := func(what, id, label, desc, icon string, i18n map[string]Texts) error {
		switch {
		case strings.TrimSpace(label) == "" || utf8.RuneCountInString(label) > 60:
			return fmt.Errorf("manifest: %s %s needs a label of at most 60 characters", what, id)
		case utf8.RuneCountInString(desc) > 200:
			return fmt.Errorf("manifest: %s %s: description longer than 200 characters", what, id)
		case icon != "" && (len(icon) > 40 || !iconRe.MatchString(icon)):
			return fmt.Errorf("manifest: %s %s: icon %q must be a Lucide name", what, id, icon)
		}
		for lang, t := range i18n {
			if !langRe.MatchString(lang) || utf8.RuneCountInString(t.Label) > 60 || utf8.RuneCountInString(t.Description) > 200 {
				return fmt.Errorf("manifest: %s %s: i18n %q needs a language code and texts of at most 60/200 characters", what, id, lang)
			}
		}
		return nil
	}
	seen := map[string]bool{}
	for _, p := range m.Contributes.Pages {
		if !pageRe.MatchString(p.ID) || seen["p:"+p.ID] {
			return fmt.Errorf("manifest: page %q must be a unique id of 2–40 lowercase letters, digits and -", p.ID)
		}
		seen["p:"+p.ID] = true
		if err := texts("page", p.ID, p.Label, p.Description, p.Icon, p.I18n); err != nil {
			return err
		}
		if strings.TrimSpace(p.Template) == "" || len(p.Template) > MaxTemplate {
			return fmt.Errorf("manifest: page %s needs a template of at most %d bytes", p.ID, MaxTemplate)
		}
		for _, f := range []string{p.Preview, p.PreviewDark} {
			if f != "" && (!previewRe.MatchString(f) || strings.Contains(f, "..")) {
				return fmt.Errorf("manifest: page %s: preview %q must be an SVG, PNG or WebP file in the package", p.ID, f)
			}
		}
		if p.PreviewDark != "" && p.Preview == "" {
			return fmt.Errorf("manifest: page %s: previewDark needs preview", p.ID)
		}
		for _, e := range entityRe.FindAllStringSubmatch(p.Template, -1) {
			if !kindRe.MatchString(e[1]) {
				return fmt.Errorf("manifest: page %s: {{entity:%s}} must name a kind", p.ID, e[1])
			}
		}
	}
	for _, d := range m.Contributes.DocumentTypes {
		switch {
		case !blockRe.MatchString(d.ID) || seen["d:"+d.ID]:
			return fmt.Errorf("manifest: document type %q must be a unique id of 2–30 lowercase letters and digits", d.ID)
		case !elementRe.MatchString(d.Element):
			return fmt.Errorf("manifest: document type %s: element %q must be phx-<name>", d.ID, d.Element)
		case m.Frontend == nil:
			return fmt.Errorf("manifest: document type %s needs a frontend that defines %s", d.ID, d.Element)
		}
		seen["d:"+d.ID] = true
		if err := texts("document type", d.ID, d.Label, d.Description, d.Icon, d.I18n); err != nil {
			return err
		}
	}
	for _, tb := range m.Contributes.Tabs {
		switch {
		case !blockRe.MatchString(tb.ID) || seen["t:"+tb.ID]:
			return fmt.Errorf("manifest: tab %q must be a unique id of 2–30 lowercase letters and digits", tb.ID)
		case !elementRe.MatchString(tb.Element):
			return fmt.Errorf("manifest: tab %s: element %q must be phx-<name>", tb.ID, tb.Element)
		case m.Frontend == nil:
			return fmt.Errorf("manifest: tab %s needs a frontend that defines %s", tb.ID, tb.Element)
		}
		seen["t:"+tb.ID] = true
		if err := texts("tab", tb.ID, tb.Label, tb.Description, tb.Icon, tb.I18n); err != nil {
			return err
		}
	}
	for _, sc := range m.Contributes.Screens {
		switch {
		case !blockRe.MatchString(sc.ID) || seen["s:"+sc.ID]:
			return fmt.Errorf("manifest: screen %q must be a unique id of 2–30 lowercase letters and digits", sc.ID)
		case !elementRe.MatchString(sc.Element):
			return fmt.Errorf("manifest: screen %s: element %q must be phx-<name>", sc.ID, sc.Element)
		case m.Frontend == nil:
			return fmt.Errorf("manifest: screen %s needs a frontend that defines %s", sc.ID, sc.Element)
		}
		seen["s:"+sc.ID] = true
		if err := texts("screen", sc.ID, sc.Label, sc.Description, sc.Icon, sc.I18n); err != nil {
			return err
		}
	}
	for _, da := range m.Contributes.DocumentActions {
		if !pageRe.MatchString(da.ID) || seen["a:"+da.ID] {
			return fmt.Errorf("manifest: document action %q must be a unique id of 2–40 lowercase letters, digits and -", da.ID)
		}
		seen["a:"+da.ID] = true
		if !seen["s:"+da.Screen] {
			return fmt.Errorf("manifest: document action %s: screen %q is not one of the plugin's screens", da.ID, da.Screen)
		}
		if err := texts("document action", da.ID, da.Label, "", da.Icon, da.I18n); err != nil {
			return err
		}
	}
	for _, im := range m.Contributes.Importers {
		if !pageRe.MatchString(im.ID) || seen["i:"+im.ID] {
			return fmt.Errorf("manifest: importer %q must be a unique id of 2–40 lowercase letters, digits and -", im.ID)
		}
		seen["i:"+im.ID] = true
		if err := texts("importer", im.ID, im.Label, im.Description, im.Icon, im.I18n); err != nil {
			return err
		}
		if !slices.ContainsFunc(m.Contributes.MCPTools, func(t MCPTool) bool { return t.Name == im.Tool }) {
			return fmt.Errorf("manifest: importer %s: tool %q is not one of the plugin's mcpTools", im.ID, im.Tool)
		}
		if len(im.Accept) > 10 || len(im.Sources) > 2 {
			return fmt.Errorf("manifest: importer %s: at most 10 file endings and 2 sources", im.ID)
		}
		for _, a := range im.Accept {
			if !acceptRe.MatchString(a) {
				return fmt.Errorf("manifest: importer %s: %q must be a file ending like .json", im.ID, a)
			}
		}
		for _, src := range im.Sources {
			if src != "file" && src != "url" {
				return fmt.Errorf("manifest: importer %s: source %q must be file or url", im.ID, src)
			}
		}
	}
	return nil
}

// TabDef is a tab of a project (ADR-0087): an entry in the project's
// navigation that shows the element as a page of the project (route
// /p/<project>/t/<id>). The element gets the property project.
type TabDef struct {
	ID          string           `json:"id"`
	Label       string           `json:"label"`
	Description string           `json:"description,omitempty"`
	Icon        string           `json:"icon,omitempty"`
	Element     string           `json:"element"`
	I18n        map[string]Texts `json:"i18n,omitempty"`
}

// ScreenDef is a full-screen view without the app around it (ADR-0087,
// e.g. a wall display): route /x/<project>/<id>/<rest>. The element gets
// project, path (the rest of the address) and params (the query).
type ScreenDef struct {
	ID          string           `json:"id"`
	Label       string           `json:"label"`
	Description string           `json:"description,omitempty"`
	Icon        string           `json:"icon,omitempty"`
	Element     string           `json:"element"`
	I18n        map[string]Texts `json:"i18n,omitempty"`
}

// DocActionDef is a button in the header of every document that opens one
// of the plugin's screens for it (/x/<project>/<screen>/<document slug>).
type DocActionDef struct {
	ID     string           `json:"id"`
	Label  string           `json:"label"`
	Icon   string           `json:"icon,omitempty"`
	Screen string           `json:"screen"`
	I18n   map[string]Texts `json:"i18n,omitempty"`
}
