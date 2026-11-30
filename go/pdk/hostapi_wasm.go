//go:build wasip1

package pdk

import (
	"encoding/json"
	"fmt"

	extism "github.com/extism/go-pdk"
)

// The host offers one function, phx_host(request) -> response, with JSON
// {"op": …, "args": …} -> {"ok": …, "result": …, "error": …, "code": …}.
// One dispatching function keeps the ABI stable while operations are added
// (HostAPI "1"). Every operation is checked against the manifest and runs
// with the rights of the user the plugin works for.
//
//go:wasmimport extism:host/user phx_host
func phxHost(uint64) uint64

func call(op string, args, out any) error {
	b, err := json.Marshal(hostRequest{Op: op, Args: args})
	if err != nil {
		return err
	}
	mem := extism.AllocateBytes(b)
	defer mem.Free()
	res := extism.FindMemory(phxHost(mem.Offset()))
	defer res.Free()
	return decodeResponse(res.ReadBytes(), out)
}

// Input decodes the call's JSON input.
func Input[T any]() (T, error) {
	var v T
	err := json.Unmarshal(extism.Input(), &v)
	return v, err
}

// Output sets the call's JSON output.
func Output(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	extism.Output(b)
	return nil
}

// Fail reports an error to the host and returns the exit code for exports.
func Fail(err error) int32 {
	extism.SetErrorString(err.Error())
	return 1
}

// Log writes to the plugin log admins see.
func Log(msg string) { extism.Log(extism.LogInfo, msg) }

// Logf formats and logs.
func Logf(format string, args ...any) { Log(fmt.Sprintf(format, args...)) }

// Warn logs a warning.
func Warn(msg string) { extism.Log(extism.LogWarn, msg) }

// HandleEvent runs fn for on_event:
//
//	//go:wasmexport on_event
//	func onEvent() int32 { return pdk.HandleEvent(handle) }
func HandleEvent(fn func(Event) error) int32 {
	ev, err := Input[Event]()
	if err == nil {
		err = fn(ev)
	}
	if err != nil {
		return Fail(err)
	}
	return 0
}

// HandleTool runs fn for tool and returns its result as output.
func HandleTool(fn func(ToolCall) (any, error)) int32 {
	tc, err := Input[ToolCall]()
	var out any
	if err == nil {
		out, err = fn(tc)
	}
	if err == nil {
		err = Output(out)
	}
	if err != nil {
		return Fail(err)
	}
	return 0
}

// HandleBlockRender runs fn for block_render (plugin blocks, ADR-0086):
//
//	//go:wasmexport block_render
//	func blockRender() int32 { return pdk.HandleBlockRender(render) }
func HandleBlockRender(fn func(BlockRender) (BlockResult, error)) int32 {
	in, err := Input[BlockRender]()
	var out BlockResult
	if err == nil {
		out, err = fn(in)
	}
	if err == nil {
		err = Output(out)
	}
	if err != nil {
		return Fail(err)
	}
	return 0
}

// HandleDocValidate runs fn for doc_validate (document types, ADR-0087).
func HandleDocValidate(fn func(DocValidateInput) (DocValidateResult, error)) int32 {
	return handle(fn)
}

// HandleDocSaved runs fn for doc_saved.
func HandleDocSaved(fn func(DocSavedInput) error) int32 {
	return handle(func(in DocSavedInput) (struct{}, error) { return struct{}{}, fn(in) })
}

// HandleDocRender runs fn for doc_render.
func HandleDocRender(fn func(DocRenderInput) (DocRenderResult, error)) int32 {
	return handle(fn)
}

// handle reads the input, runs fn and writes its result.
func handle[I, O any](fn func(I) (O, error)) int32 {
	in, err := Input[I]()
	var out O
	if err == nil {
		out, err = fn(in)
	}
	if err == nil {
		err = Output(out)
	}
	if err != nil {
		return Fail(err)
	}
	return 0
}

// Notify sends a notice to the entry's responsible person or the project's
// owners, once per key, at most 50 a day per project (needs notify:send).
// People see it in Phoedox and by mail as they chose ("Notices from
// plugins").
func Notify(n Notice) (NoticeResult, error) {
	var r NoticeResult
	err := call("notify.send", n, &r)
	return r, err
}

// Secret reads a secret the project owner set (needs secrets:<name>).
func Secret(name string) (string, error) {
	var v string
	err := call("secret.get", map[string]string{"name": name}, &v)
	return v, err
}

// Fetch makes an HTTP request (needs net:fetch:<host>).
func Fetch(req FetchRequest) (FetchResponse, error) {
	var res FetchResponse
	err := call("http.fetch", req, &res)
	return res, err
}

type graphAPI struct{}

// Graph reads and changes the knowledge graph of the project.
var Graph graphAPI

// Get returns an entity by slug or id (needs graph:read).
func (graphAPI) Get(ref string) (EntityDetail, error) {
	var d EntityDetail
	err := call("graph.get", map[string]string{"ref": ref}, &d)
	return d, err
}

// Query lists entities (needs graph:read).
func (graphAPI) Query(q Query) ([]Entity, error) {
	var es []Entity
	err := call("graph.query", q, &es)
	return es, err
}

// Subgraph returns all entities of the kinds (all kinds when none are
// given) and the edges between them, in one call (needs graph:read). Block
// renders may read the graph too; their pictures are drawn again when the
// graph changes.
func (graphAPI) Subgraph(kinds ...string) (Subgraph, error) {
	var g Subgraph
	err := call("graph.subgraph", map[string]any{"kinds": kinds}, &g)
	return g, err
}

// Status returns the live status of entries by slug or id (needs
// graph:read): ok, warn, down or unknown, from agents, checks and readings,
// the same as the status tiles of pages. At most 500 entries per call.
func (graphAPI) Status(refs ...string) ([]EntryStatus, error) {
	var s []EntryStatus
	err := call("graph.status", map[string]any{"refs": refs}, &s)
	return s, err
}

// Apply applies changes (needs graph:write:<kinds> for every changed kind).
func (graphAPI) Apply(ops *GraphOps) (ApplyResult, error) {
	var r ApplyResult
	err := call("graph.apply", ops, &r)
	return r, err
}

// Record stores measured values of entries, e.g. a temperature or whether
// a switch is on (1/0). It needs graph:write for the entries' kinds; at most
// 500 per call, readings of one metric closer than 30 s are skipped.
func (graphAPI) Record(readings []Reading) (RecordResult, error) {
	var r RecordResult
	err := call("graph.record", map[string]any{"readings": readings}, &r)
	return r, err
}

// Settings reads the plugin's options in this project (contributes.settings)
// into out: the values the project owner saved, else the schema's defaults.
func Settings(out any) error {
	return call("settings.get", map[string]any{}, out)
}

type kvAPI struct{}

// KV is a small key-value store per plugin and project (1000 keys, 256 KB
// per value).
var KV kvAPI

// Get reads a value into out; found is false for missing keys.
func (kvAPI) Get(key string, out any) (found bool, err error) {
	var raw json.RawMessage
	if err := call("kv.get", map[string]string{"key": key}, &raw); err != nil {
		return false, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return false, nil
	}
	return true, json.Unmarshal(raw, out)
}

// Set writes a value; nil deletes the key.
func (kvAPI) Set(key string, value any) error {
	return call("kv.set", map[string]any{"key": key, "value": value}, nil)
}

type docsAPI struct{}

// Docs reads and writes the project's documents (ADR-0087).
var Docs docsAPI

// List lists the documents (without content), all or of one type (needs docs:read).
func (docsAPI) List(typ string) ([]Doc, error) {
	var ds []Doc
	err := call("docs.list", map[string]string{"type": typ}, &ds)
	return ds, err
}

// Get returns a document with content by slug or id (needs docs:read).
func (docsAPI) Get(ref string) (Doc, error) {
	var d Doc
	err := call("docs.get", map[string]string{"ref": ref}, &d)
	return d, err
}

// Save creates a document (Ref empty) or changes one (needs
// docs:write:<types>). It runs with the rights of the person who called
// the plugin; AI calls may become suggestions (see DocResult).
func (docsAPI) Save(d DocSave) (DocResult, error) {
	var r DocResult
	err := call("docs.save", d, &r)
	return r, err
}

type textAPI struct{}

// Text reads uploaded documents (ADR-0094).
var Text textAPI

// Extract reads the text of a document: PDF (page by page), Word (.docx),
// OpenDocument text (.odt) or plain text. No permission is needed: it only
// reads the bytes it is given.
func (textAPI) Extract(data []byte, filename string) (TextResult, error) {
	var r TextResult
	err := call("text.extract", map[string]any{"data": data, "filename": filename}, &r)
	return r, err
}

type aiAPI struct{}

// AI asks the AI of the project (needs ai:use). It runs as a background
// job of the plugin and counts against the project's monthly AI budget;
// an error with code invalid tells that the project has no AI for it.
var AI aiAPI

// Ask sends instructions (system) and a prompt and returns the answer text.
// maxTokens limits the answer (0: 1500, at most 16000).
func (aiAPI) Ask(system, prompt string, maxTokens int) (string, error) {
	var s string
	err := call("ai.ask", map[string]any{"system": system, "prompt": prompt, "maxTokens": maxTokens}, &s)
	return s, err
}
