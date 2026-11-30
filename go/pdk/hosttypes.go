package pdk

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// Types exchanged with the host API (phoedox: internal/plugins and
// internal/core). They are plain data and also compile outside WASM, so
// plugins can unit-test their logic natively.

// Entity is an entry of the knowledge graph.
type Entity struct {
	ID     string         `json:"id"`
	Kind   string         `json:"kind"`
	Slug   string         `json:"slug"`
	Name   string         `json:"name"`
	Attrs  map[string]any `json:"attrs"`
	Source string         `json:"source,omitempty"`
}

// Edge connects two entities.
type Edge struct {
	ID    string         `json:"id"`
	From  string         `json:"from"`
	Rel   string         `json:"rel"`
	To    string         `json:"to"`
	Attrs map[string]any `json:"attrs,omitempty"`
	// Source tells who drew the edge: "manual", "plugin:<plugin id>" …
	Source string `json:"source,omitempty"`
}

// EntityDetail is an entity with its edges.
type EntityDetail struct {
	Entity Entity `json:"entity"`
	Edges  []Edge `json:"edges"`
}

// Query searches entities of the project (name or slug contains Q).
type Query struct {
	Kind  string `json:"kind,omitempty"`
	Q     string `json:"q,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// ApplyResult tells what Graph.Apply did. Refs maps "$n" references to the
// slugs of upserted entities. In projects where AI clients only suggest,
// changes the plugin makes for an AI client become suggestions.
type ApplyResult struct {
	Applied     int               `json:"applied"`
	Refs        map[string]string `json:"refs"`
	Suggestions int               `json:"suggestions,omitempty"`
}

// FetchRequest is an HTTP request to a host listed as net:fetch:<host>.
// Redirects are not followed.
type FetchRequest struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// FetchResponse is the answer (headers in lower case).
type FetchResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body"`
}

// Event is the input of on_event: "schedule" for timed runs or an event
// type like "entity.saved".
type Event struct {
	Type    string          `json:"type"`
	Project string          `json:"project"`
	Subject string          `json:"subject,omitempty"`
	Actor   string          `json:"actor,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	At      time.Time       `json:"at"`
}

// ToolCall is the input of tool: a tool listed in contributes.mcpTools.
type ToolCall struct {
	Name    string          `json:"name"`
	Args    json.RawMessage `json:"args"`
	Project string          `json:"project"`
}

// BlockRender is what block_render receives: the kind and source of a
// fenced block (ADR-0086).
type BlockRender struct {
	Kind    string `json:"kind"`
	Source  string `json:"source"`
	Project string `json:"project"`
	// Locale is the reader's language (de, en …) for dates and numbers.
	Locale string `json:"locale,omitempty"`
	// Width is a hint in pixels; the SVG should scale (viewBox).
	Width int `json:"width,omitempty"`
	// Public is true when the picture is for readers outside the project:
	// publications, shared single pages and guests. Plugins leave out what
	// must stay inside the project (e.g. living people in a family tree).
	Public bool `json:"public,omitempty"`
}

// Subgraph is a part of the knowledge graph: entities of some kinds and
// the edges between them (Graph.Subgraph).
type Subgraph struct {
	Entities []Entity `json:"entities"`
	Edges    []Edge   `json:"edges"`
	// Truncated is set when the project has more entities than one call
	// returns (5000).
	Truncated bool `json:"truncated,omitempty"`
}

// EntryStatus is the live status of an entry (Graph.Status).
type EntryStatus struct {
	// Ref is the slug or id as asked; Slug is the entry's slug ("" when
	// there is no such entry).
	Ref  string `json:"ref"`
	Slug string `json:"slug,omitempty"`
	// Status is ok, warn, down or unknown.
	Status string `json:"status"`
	// Reason is a short key why (e.g. status.agent_offline); may be empty.
	Reason string `json:"reason,omitempty"`
}

// BlockProblem is a finding in a block's source; Line counts from 1.
type BlockProblem struct {
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	// Severity is "error" (the block cannot be drawn) or "warning".
	Severity string `json:"severity,omitempty"`
}

// BlockResult is what block_render returns: an SVG picture (drawn with
// currentColor and the CSS variables --fg, --muted, --line, --surface,
// --tc-<colour>, --tb-<colour> so it follows light and dark mode) and the
// problems of the source. Scripts, event handlers and outside links are
// removed by the host.
type BlockResult struct {
	SVG      string         `json:"svg"`
	Problems []BlockProblem `json:"problems,omitempty"`
}

// HostError is an error the host returned. Code is one of denied (not in
// the manifest), forbidden (the user lacks the role), not_found, invalid,
// conflict, quota, failed.
type HostError struct {
	Code    string `json:"code"`
	Message string `json:"error"`
}

func (e *HostError) Error() string { return e.Code + ": " + e.Message }

// IsCode tells whether err is a HostError with the code.
func IsCode(err error, code string) bool {
	h, ok := err.(*HostError)
	return ok && h.Code == code
}

type hostRequest struct {
	Op   string `json:"op"`
	Args any    `json:"args"`
}

type hostResponse struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
	Code   string          `json:"code"`
}

// decodeResponse turns a phx_host answer into out or a HostError.
func decodeResponse(raw []byte, out any) error {
	var r hostResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return &HostError{Code: "failed", Message: "bad host response"}
	}
	if !r.OK {
		return &HostError{Code: r.Code, Message: r.Error}
	}
	if out == nil || len(r.Result) == 0 || string(r.Result) == "null" {
		return nil
	}
	return json.Unmarshal(r.Result, out)
}

// Reading is one measured value of an entry (Graph.Record).
type Reading struct {
	Entity string     `json:"entity"` // slug or id
	Metric string     `json:"metric"` // letters, digits, _ . : / -
	Value  float64    `json:"value"`
	Unit   string     `json:"unit,omitempty"`
	At     *time.Time `json:"at,omitempty"` // default: now
}

// RecordResult tells how many readings were stored.
type RecordResult struct {
	Recorded int `json:"recorded"`
	Skipped  int `json:"skipped"`
}

// Doc is a project document (Docs.List, Docs.Get). Content is the
// type's content: {"markdown": …} for pages, the JSON object of a plugin's
// document type, the whiteboard, board … for other types.
type Doc struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Slug     string          `json:"slug"`
	Title    string          `json:"title"`
	Category string          `json:"category,omitempty"`
	Version  int             `json:"version"`
	Content  json.RawMessage `json:"content,omitempty"`
}

// DocSave creates (Ref empty) or changes a document. Content is the type's
// content (a whiteboard, a plugin document's object …); pages may give
// Markdown instead. ExpectVersion refuses the change when the document
// changed since.
type DocSave struct {
	Ref           string          `json:"ref,omitempty"`
	Type          string          `json:"type,omitempty"`
	Title         string          `json:"title,omitempty"`
	Category      string          `json:"category,omitempty"`
	Markdown      *string         `json:"markdown,omitempty"`
	Content       json.RawMessage `json:"content,omitempty"`
	ExpectVersion int             `json:"expectVersion,omitempty"`
}

// DocResult is what Docs.Save did: Applied with the Document, or a
// Suggestion a person still accepts.
type DocResult struct {
	Applied    bool            `json:"applied"`
	Document   *Doc            `json:"document,omitempty"`
	Suggestion json.RawMessage `json:"suggestion,omitempty"`
}

// DocValidateInput is the input of the doc_validate export.
type DocValidateInput struct {
	Type    string          `json:"type"`
	Content json.RawMessage `json:"content"`
	Project string          `json:"project"`
}

// DocValidateResult is doc_validate's answer: Problems with severity
// "error" (the default) refuse the content; Content, if set, is stored
// instead (e.g. cleaned up).
type DocValidateResult struct {
	Content json.RawMessage `json:"content,omitempty"`
	// Text is what search finds for the document; "@slug" in it links the
	// entries it names to the document (mentions).
	Text     string       `json:"text,omitempty"`
	Problems []DocProblem `json:"problems,omitempty"`
}

// DocSavedInput is the input of the doc_saved export: a document of the
// plugin's type was saved (published, not a draft). It runs with the rights
// of the person who saved it, through the plugin's permissions, e.g. to keep
// entries of the graph in step with the document. Errors are only logged.
type DocSavedInput struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Slug    string          `json:"slug"`
	Title   string          `json:"title"`
	Content json.RawMessage `json:"content"`
	Project string          `json:"project"`
}

// DocRenderInput is the input of the doc_render export: draw a document of
// the plugin's type as SVG for publications, the offline copy and
// printing. Options are the plugin's own (e.g. a room to cut a plan to);
// Public is set when people outside the project see the picture.
type DocRenderInput struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Slug    string          `json:"slug"`
	Title   string          `json:"title"`
	Content json.RawMessage `json:"content"`
	Options string          `json:"options,omitempty"`
	Project string          `json:"project"`
	Locale  string          `json:"locale"`
	Width   int             `json:"width"`
	Public  bool            `json:"public"`
}

// DocRenderResult is doc_render's answer (the host cleans the SVG).
type DocRenderResult struct {
	SVG string `json:"svg"`
}

// DocProblem is a problem of a document's content.
type DocProblem struct {
	Path     string `json:"path,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity,omitempty"`
}

// TextResult is the text of an uploaded document (Text.Extract). Pages is
// set for PDFs, one entry per page.
type TextResult struct {
	Format    string   `json:"format"` // pdf | docx | odt | text
	Text      string   `json:"text"`
	Pages     []string `json:"pages,omitempty"`
	Truncated bool     `json:"truncated,omitempty"`
}

// ImportFile is what the import dialog sends to an importer's tool (ADR-0098):
// text files as Content, binary files (Excel, PDF, Word …) as ContentBase64.
type ImportFile struct {
	Content       string `json:"content"`
	ContentBase64 string `json:"content_base64,omitempty"`
	Filename      string `json:"filename"`
	DryRun        bool   `json:"dry_run"`
}

// Bytes returns the file's content.
func (f ImportFile) Bytes() ([]byte, error) {
	if f.ContentBase64 != "" {
		return base64.StdEncoding.DecodeString(f.ContentBase64)
	}
	return []byte(f.Content), nil
}

// Notice is a notification (Notify): Entity names the entry whose
// responsible person gets it (else the project's owners), Link a path in the
// project ("e/<entry>", "d/<page>", "t/<tab>"); Key makes it once only.
type Notice struct {
	Entity string `json:"entity,omitempty"`
	Title  string `json:"title"`
	Body   string `json:"body,omitempty"`
	Link   string `json:"link,omitempty"`
	Key    string `json:"key"`
}

// NoticeResult tells whom Notify reached; Seen is set when the key was
// sent before (nothing is sent again).
type NoticeResult struct {
	Sent int  `json:"sent"`
	Seen bool `json:"seen,omitempty"`
}
