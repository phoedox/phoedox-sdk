# Phoedox SDK

Tools for Phoedox plugins.

| Folder | Content |
|---|---|
| `go/pdk` | Go PDK for backend plugins (WASM, runs via Extism in the Phoedox server) |
| `js` | `@phoedox/sdk` – frontend SDK with Lit (`definePlugin`, `PhxElement`) |
| `schema` | JSON Schema for `phoedox-plugin.json` |
| `go/cmd/phx-plugin` | command line: pack, sign and publish plugins, themes and app templates |
| `actions/publish` | GitHub Action that packs and submits to the store |

Official plugins are in [phoedox-plugins](https://github.com/phoedox/phoedox-plugins),
the host side is in [phoedox](https://github.com/phoedox/phoedox) (`internal/plugins`).

## Building a plugin

```bash
go install github.com/phoedox/phoedox-sdk/go/cmd/phx-plugin@latest
phx-plugin pack plugins/ups -o dist      # checks the manifest, builds backend (Go → WASM reactor) and frontend (Bun)
```

`pack` writes a reproducible `dist/<id>-<version>.phxp` with the manifest, the built `backend.wasm`
and frontend module, and `schemas/`, `screenshots/`, `files/`, `theme.json`, `theme.css`, `app.json`
when they exist, and the logo files the manifest names. A frontend with its own dependencies
(e.g. three.js) keeps a `package.json` and `bun.lock` next to the manifest; `pack` installs them
exactly as locked before it builds. Without the CLI: `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o backend.wasm ./backend`.

## Tile, logo and screenshots (ADR-0090)

The store and the instance draw a plugin's **tile** from `icon` (a Lucide name) and `category`
(`home`, `network`, `servers`, `cloud`, `monitoring`, `development`, `records`, `blocks`, `other`),
which sets its colour and store section.

A plugin for a third-party product may add that product's own **logo** where the brand's guidelines
allow it: `"logo": "logo.svg"` and optionally `"logoDark": "logo-dark.svg"` at the package root. The
SVG must be static (no scripts, event handlers, animation, embedded images or references outside the
file) and at most 64 KB; `pack` runs the same check as the store (`pdk.CheckSVG`). The product is
still named in words, the logo must not suggest endorsement, and moderators can remove it – the tile
shows then.

Screenshots (`screenshots/*.png|jpg|webp`, up to 6, 2 MB each) show the plugin in use, 16:10.

## Content blocks (ADR-0086)

A plugin can add a block kind for pages: a fenced block whose info string is the block's id
(```` ```gantt ````). Declare it in the manifest:

```json
"contributes": { "blocks": [{ "id": "gantt", "label": "Schedule", "icon": "chart-gantt",
  "element": "phx-gantt", "board": true, "example": "Task: 2026-03-01, 2w" }] }
```

The backend draws it – it must export `block_render`:

```go
//go:wasmexport block_render
func blockRender() int32 { return pdk.HandleBlockRender(render) }

func render(in pdk.BlockRender) (pdk.BlockResult, error) { … } // SVG + problems
```

The SVG is shown everywhere (web app, mobile app, published pages, whiteboards; the host
removes scripts, event handlers and outside links) and the problems check AI writes. Use
the CSS variables `--fg`, `--muted`, `--line`, `--surface`, `--tc-<colour>` and
`--tb-<colour>` so the picture follows light and dark mode. The optional `element` of the
frontend makes the block interactive in the web app and, in a WebView, in the mobile app;
the host sets its `source`, `svg`, `project`, `doc` and `stateKey` properties.

**State per reader** (votes, answers, ticked steps): the element keeps it with
`sdk.blocks.state({ doc, key: stateKey }).get()` / `.put(data)` – a JSON object up to 16 KB per
reader, page and block. A state `{ "choices": [...] }` is counted for all readers (`votes`,
`voters`; never who). `stateKey` is the whiteboard element's id or a hash of the trimmed source,
the same keys the built-in blocks used, so state survives a block's move into a plugin; a
plugin may use its own `id:` from the source instead.

**On whiteboards:** `"board": true` lets people place the block, `"size": { "w": 520, "h": 260 }`
sets its first size, and `"live": true` runs the element there instead of only the picture
(polls, for example).

**Own pan and zoom:** an element that moves and zooms its content itself (a canvas, like the
family tree) sets the attribute `canvas` on itself. The page's enlarged view then gives it the
whole dialog instead of scaling it. Where the host sets the size (a whiteboard, that dialog),
the host element `<phx-plugin-block>` carries `data-board`: check
`(this.getRootNode() as ShadowRoot).host?.hasAttribute("data-board")` and fill the height.

**Pictures from the graph:** with `graph:read`, `block_render` may read the project's entries
(`pdk.Graph.Subgraph("relative", "place")` returns entities of the kinds and the edges between
them in one call; `pdk.Graph.Status("rack-basement", …)` returns the live status ok, warn, down
or unknown of entries, as on the status tiles). The host draws the picture again when the graph
changes; a block that shows live status lets its element refresh, e.g. through a tool. `in.Public` is true
when the picture is for readers outside the project (publications, shared single pages, guests):
leave out what must stay inside the project.

**Exported as an image:** people can save a block as a picture ("Export as image", and AI
clients with `block_picture`). Controls are left out of that picture: buttons with the class
`ghost` (actions such as "Copy for a whiteboard"), `role="toolbar"`, and anything you mark with
`data-export="skip"` or the class `phx-no-export`. A row that held only controls leaves no gap.
Buttons that are the content, like a poll's options, stay – give them another class.

## Settings per project

A plugin with options declares a JSON Schema file:

```json
"contributes": { "settings": "schemas/settings.json" }
```

Top-level properties of type `boolean`, `string` (with or without `enum`), `integer` or
`number` become a form in the project's plugin settings (project owners), with `title`,
`description` and `default`. Translate texts with
`"x-i18n": { "de": { "title": "…", "description": "…", "enum": { "value": "Label" } } }`
(also in kind schemas). The backend reads the values with `pdk.Settings(&opts)`: what the owner
saved, else the defaults.

## Page templates and importers (ADR-0098)

**Page templates** appear in the "new page" type picker next to the built-in types and
create a Markdown page from the template. `{{entity:<kind>}}` asks for an entry of that
kind and is replaced by its slug:

```json
"contributes": { "pages": [{
  "id": "family-tree", "label": "Family tree", "icon": "git-fork",
  "description": "Ancestors and descendants of one person.",
  "template": "```familytree\n@{{entity:relative}}\n```\n",
  "i18n": { "de": { "label": "Stammbaum", "description": "Vorfahren und Nachkommen einer Person." } },
  "preview": "previews/family-tree.svg", "previewDark": "previews/family-tree-dark.svg"
}] }
```

`preview` (optional) is a picture in the package, about 4:3 and shown 92 px high in the
type picker, like the built-in types; `previewDark` is its variant for dark themes.

**Importers** appear in the project's import dialog (New → Import). People choose one,
upload a file and see a preview before importing. `tool` is one of the plugin's MCP
tools; it is called with `{"content": "<file as text>", "filename": "…", "dry_run": true}`
for the preview and again with `dry_run: false`, and returns a summary object
(numbers and lists of names are shown as they are):

```json
"contributes": { "importers": [{
  "id": "gedcom", "label": "Family tree (GEDCOM)", "icon": "git-fork",
  "accept": [".ged"], "sources": ["file"], "tool": "genealogy.import_gedcom"
}] }
```

## Document types (ADR-0087)

A plugin can add a **type of document** (a floor plan, a process model, a checklist …).
Its documents appear in the sidebar with the type's icon, people create them under
New → Page, and the plugin's frontend element shows and edits them. The content is a
JSON object that Phoedox stores, versions, searches (all texts in it) and exports.

```json
"frontend": { "module": "frontend/index.js" },
"contributes": { "documentTypes": [{
  "id": "checklist", "label": "Checklist", "icon": "list-checks",
  "element": "phx-checklist", "wide": false,
  "i18n": { "de": { "label": "Checkliste" } }
}] }
```

The element gets the properties `project`, `doc`, `content`, `editable` and `locale`
and sends changes with `emitDocChange(this, content)` from `@phoedox/sdk`; Phoedox
saves them after a short pause and sets `doc` and `content` again.

**Live editing in drafts:** with `"drafts": true` Phoedox shows "Edit" above the
element and runs the shared draft like for floor plans: several people edit at once,
each item of a top-level array of objects with an `id` (rooms, walls …) is shared on its
own, the element gets `editing` and `peers` (others' pointers, sent with
`emitDocCursor`), and Phoedox offers undo, redo, review and publishing. Writes from AI
clients go into the open draft as well.

**Frontend helpers:** `sdk.graph.all()` and `sdk.graph.create(kind, name)`,
`sdk.docs.list(type)` and `sdk.docs.get(ref)`, `sdk.files.upload(file, {doc})`,
`sdk.files.url(id)` and `sdk.files.pageImage(id)` (a PDF page as background), and
`sdk.model` (kinds, fields and relations with the app's own names and colours) – all with
the user's rights.

An optional backend export `doc_validate` checks every write (from the web app, AI
clients through `create_document`/`update_document` with `content`, or other plugins).
It gets `pdk.DocValidateInput` and answers `pdk.DocValidateResult`: problems with
severity `error` refuse the content, `content` replaces it (for clean-ups).

Two more optional exports:
- `doc_saved` (`pdk.DocSavedInput`) runs after a document of the type was saved (not
  for drafts), with the rights of the person who saved it. Use it to keep entries of the
  knowledge graph in step with the document (e.g. the rooms of a floor plan); errors are
  only logged.
- `doc_render` (`pdk.DocRenderInput` → `pdk.DocRenderResult`) draws a document as SVG
  for publications, the offline copy and printing. `options` are the plugin's own (e.g. a
  room to cut a plan to); with `public` set, people outside the project see it. During a
  render the backend may read documents of its own types (`pdk.Docs.Get`); in public
  renders only those that are published too. Block renders (`block_render`) may read
  them the same way.

**Pictures with project files:** `<image href="phx-file:<file id>">` in a picture of
`doc_render` or `block_render` shows a file of the project (a background, a photo).
Phoedox turns the reference into the file's address wherever the picture is shown – in
the app, in a publication or in the offline copy – and leaves out files that people
there may not see. Other links to outside addresses are removed.

**Links between entries:** `graph:write:<kinds>` lets a backend change entries of
those kinds and link them to anything; `graph:link` lets it link and unlink **any**
entries without changing them (e.g. a floor plan puts devices into rooms). Edges a plugin
draws carry `plugin:<plugin id>` as their `source`, so it can tell its own edges from
those people drew and remove only its own.

Backends read and write documents with `pdk.Docs.List(type)`, `pdk.Docs.Get(ref)` and
`pdk.Docs.Save(pdk.DocSave{…})` (permissions `docs:read`, `docs:write:<types>`). Writes
run with the rights of the person who called the plugin.

## Tabs, full-screen views and document actions (ADR-0087)

```json
"contributes": {
  "tabs": [{ "id": "household", "label": "Household", "icon": "house", "element": "phx-household",
             "i18n": { "de": { "label": "Haushalt" } } }],
  "screens": [{ "id": "kiosk", "label": "Wall display", "icon": "monitor-play", "element": "phx-kiosk" }],
  "documentActions": [{ "id": "wall", "label": "Wall display", "icon": "monitor-play", "screen": "kiosk" }]
}
```

- A **tab** is an entry in the project's navigation (`/p/<project>/t/<id>`); the element gets
  `project` and fills the page.
- A **screen** fills the window without the app around it (`/x/<project>/<id>/<rest>`); the
  element gets `project`, `path` (the rest of the address) and `params` (the query).
- A **document action** is a button on every page that opens a screen for it in a new tab
  (`/x/<project>/<screen>/<page slug>`).

Helpers for them: `sdk.project()`, `sdk.ui.documentView(doc, { kiosk })` (Phoedox's own view of a
page, live), `sdk.ui.markdown(md)`, `sdk.share.create(doc, { days })`, `sdk.qr(text)` and
`sdk.live.onChange(fn)`.

**Notices:** with `notify:send` a backend sends a notice with `pdk.Notify(pdk.Notice{…})` to the
person responsible for an entry, or else to the project's owners – once per `Key`, at most 50 a
day per project (e.g. a warranty that ends soon).

## Reading uploaded documents and asking the AI

Importers get the file from the import dialog as `pdk.ImportFile`: text files in
`content`, binary files (Excel, PDF, Word …) as `content_base64`; `Bytes()` returns
either.

- `pdk.Text.Extract(data, filename)` reads a document's text: PDF page by page (with
  `pdftotext` when the server has it, otherwise a built-in reader for PDFs with a text
  layer), Word (.docx), OpenDocument text (.odt) and plain text. No permission needed.
- `pdk.AI.Ask(system, prompt, maxTokens)` asks the project's AI (permission `ai:use`).
  It runs as a background job of the plugin and counts against the project's monthly
  AI budget; without one the call fails with code `invalid`, so keep a way without AI.
  Ship prompts as files in the plugin (`//go:embed`), not in code.

## Publishing to the store

Every upload goes into the store's review queue; nothing is published without a moderator (ADR-0074).

**From GitHub Actions (trusted publishing, no secret):** register the repository and workflow file as
trusted publisher of the plugin in the store's author area (page *Command line*), then:

```yaml
on:
  push:
    tags: ["v*"]
permissions:
  contents: read
  id-token: write          # the workflow gets a GitHub ID token for the store
jobs:
  publish:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: stable }
      - uses: oven-sh/setup-bun@v2   # only for plugins with a frontend
      - uses: phoedox/phoedox-sdk/actions/publish@main
        with:
          path: .
```

**Other CI:** create an upload token (one plugin, upload only, with an expiry date) in the author area and
set it as `PHOEDOX_STORE_TOKEN` (or the action's `upload-token`):

```bash
PHOEDOX_STORE_TOKEN=phxu_… phx-plugin publish dist/de.example.ups-1.2.0.phxp [-beta] [-logo-rights]
```

A package with a `logo` needs `-logo-rights` (action input `logo-rights: true`): you confirm that the
brand's guidelines allow you to use it (ADR-0090).

The author token (`phxa_…`) still works, but it can do everything your account can; moderators see which
way a version came in.

**Author signature (optional, required if the store asks for it):** `phx-plugin keygen` creates a key pair;
register the public key in the author area and keep the private key in `PHOEDOX_AUTHOR_KEY`
(`keyId:base64`). `publish` signs automatically when it is set; `phx-plugin sign <package>` prints the
`Phoedox-Author-Signature` value. Put the private key into CI only if you accept that whoever controls the
CI can sign as you.

## License

MIT – see [LICENSE](LICENSE).
