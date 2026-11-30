import { LitElement } from "lit";

export { html, css, svg, nothing } from "lit";

/** Services the host passes to a plugin. Implemented by the Phoedox web app. */
export interface PhoedoxSdk {
  graph: {
    get(id: string): Promise<Entity>;
    /** Calls cb now and whenever the entry changes (polling while the page is visible). */
    watch(id: string, cb: (e: Entity) => void): () => void;
    /** All entries and edges of the project the user may see. */
    all(): Promise<{ entities: Entity[]; edges: Edge[] }>;
    /** Creates an entry with the user's rights; null when it became a suggestion for review. */
    create(kind: string, name: string, attrs?: Record<string, unknown>): Promise<Entity | null>;
  };
  docs: {
    /** Documents of the current project the user may read (optionally of one type), without content. */
    list(type?: string): Promise<DocSummary[]>;
    /** A document with its content. */
    get(ref: string): Promise<DocSummary & { content: Record<string, unknown> }>;
    /**
     * Creates a document in the current project with the user's rights. `content` adds the
     * fields of the documents API, e.g. `{ markdown }` or, for decisions (type "adr"),
     * `{ adr: { status: "proposed", context, options: [{ title, description }] } }`.
     */
    create(type: string, title?: string, content?: Record<string, unknown>): Promise<{ id: string; slug: string }>;
  };
  /** Files of the current project, with the user's rights. */
  files: {
    /** Uploads a file, attached to a document or an entry. */
    upload(file: File, attach?: { doc?: string; entity?: string }): Promise<FileInfo>;
    /** The address of a file (for img src and links). */
    url(id: string, name?: string): string;
    /** The first page of a PDF as a PNG file (a plan as background); images come back as they are. */
    pageImage(id: string): Promise<FileInfo>;
  };
  /** The project's data model, with the app's names in the reader's language. */
  model: {
    get(): Promise<Model>;
    kindName(kind: string): Promise<string>;
    relLabel(rel: string): string;
    attrLabel(attr: ModelAttr): string;
    formatValue(attr: ModelAttr | undefined, value: unknown): string;
    /** CSS color of a kind group (a theme token). */
    groupColor(group: string): string;
  };
  /** The current project as the reader sees it (null outside a project). */
  project(): { slug: string; name: string; role: string; mainLocale: string } | null;
  /** Read-only links to a page for people without an account (editors), like Share. */
  share: { create(doc: string, options?: { label?: string; days?: number }): Promise<{ url: string; expiresAt: string | null }> };
  /** A QR code of the text as SVG (drawn by Phoedox, nothing leaves the instance). */
  qr(text: string): Promise<string>;
  /** Calls fn when something in the project changes (pages, entries, cards …); returns the stop function. */
  live: { onChange(fn: () => void): () => void };
  /** Runs a tool of this plugin's backend in the current project with the user's rights. */
  tool<T = unknown>(name: string, input: unknown): Promise<T>;
  ui: {
    /** A short message; "error" shows it as a failure. */
    toast(message: string, kind?: "info" | "error"): void;
    /** Markdown of the project as sanitized HTML (links and mentions resolved), e.g. to print pages. */
    markdown(md: string, doc?: string): string;
    /**
     * Phoedox's own view of a page or other document; kiosk shows it without editing, for a wall
     * display. The element updates live and has reload().
     */
    documentView(doc: string, options?: { kiosk?: boolean }): HTMLElement & { reload(): Promise<void> };
    /** The language of the interface ("de", "en", …), for the plugin's own texts. */
    locale(): string;
    /** Opens a page of the current project in the app, e.g. "d/<slug>" or "e/<entry>". */
    open(path: string): void;
    /**
     * Copies whiteboard elements (the format of save_whiteboard: shapes, texts, arrows …)
     * so that the user can paste them onto a whiteboard.
     */
    copyToWhiteboard(elements: unknown[]): Promise<void>;
  };
  commands: { add(cmd: Command): void };
  /** Lucide icon names, e.g. "battery-charging"; returns an SVG element that renders in any Lit version. */
  icons: { render(name: string, size?: number): unknown };
  /** Cards of a board of the current project, with the reader's rights. */
  tasks: { list(board: string): Promise<Task[]> };
  /** Draws a block of this project's plugins on the server (block_render, cleaned SVG). */
  blocks: {
    render(kind: string, source: string, width?: number): Promise<{ svg: string; problems: { line: number; message: string; severity: string }[] }>;
    /**
     * The reader's state of a block on a page or whiteboard (a JSON object up to 16 KB; null removes it).
     * Signed-in readers keep it on the server; elsewhere (no doc) it stays in the browser.
     */
    state<T = unknown>(ref: { doc: string; key: string }): { get(): Promise<BlockState<T>>; put(data: T | null): Promise<BlockState<T>> };
  };
}

/** An edge of the graph (from/to are entry ids). */
export interface Edge { id: string; from: string; rel: string; to: string; attrs: Record<string, unknown>; source: string }

/** A document without its content. */
export interface DocSummary { id: string; slug: string; type: string; title: string; category: string; version: number }

/** A project file. */
export interface FileInfo { id: string; name: string; mime: string; size: number; documentId?: string; entityId?: string }

/** A field of a kind. */
export interface ModelAttr { name: string; label?: string; type: string; unit?: string; options?: string[] }

/** The project's data model: kinds (with fields and relations) and relations allowed between any kinds. */
export interface Model {
  kinds: { id: string; name?: string; group: string; icon: string; source: string; attrs: ModelAttr[]; relations?: { rel: string; to: string[] }[] }[];
  generic: string[];
}

/** A card of a board. */
export interface Task {
  id: string;
  title: string;
  column: string;
  due?: string;
  createdAt: string;
  doneAt?: string | null;
  boardTitle?: string;
  labels: string[];
}

export interface Entity {
  id: string;
  kind: string;
  slug: string;
  name: string;
  attrs: Record<string, unknown>;
}

export interface Command {
  id: string;
  label: string;
  run(): void | Promise<void>;
}

/**
 * A content block's interactive element (ADR-0086). The manifest declares the block
 * (`contributes.blocks`); the backend export `block_render` draws it as SVG everywhere.
 * Where the frontend runs (web app, and the mobile app in a WebView), the host creates
 * `element` instead and sets `source` (the block's text), `svg` (the backend's picture,
 * a good first paint) and `project` before connecting it.
 */
export interface BlockDef {
  id: string;
  element: string;
  icon?: string;
}

/** The properties the host sets on a block element. */
export interface BlockElement {
  source: string;
  svg: string;
  project: string;
  /** The page or whiteboard the block is on ("" in previews). */
  doc: string;
  /**
   * The key of the block's state: the whiteboard element's id, else a hash of the
   * trimmed source. A plugin may use its own id from the source instead (1–40 of A–Z a–z 0–9 -).
   */
  stateKey: string;
}

/** A reader's saved state of a block and, for polls (state `{choices: [...]}`), the votes of all readers. */
export interface BlockState<T = unknown> {
  mine: T | null;
  /** choice → number of readers who chose it (never who). */
  votes?: Record<string, number>;
  voters?: number;
}

export interface PluginDef {
  elements?: Record<string, CustomElementConstructor>;
  blocks?: BlockDef[];
  /**
   * Element shown on entry pages of a kind: kind -> element tag. Gets the entry slug as attribute `entity`.
   * Works for the plugin's own kinds and for core kinds (e.g. device); "*" shows the element on every entry's
   * page (e.g. where the entry is on a floor plan). When an entry is not its business the element sets its
   * `hidden` attribute and the host hides the frame around it.
   */
  views?: Record<string, string>;
  onReady?(sdk: PhoedoxSdk): void | Promise<void>;
}

/** Base class for plugin elements. The host injects `sdk` before connecting. */
export class PhxElement extends LitElement {
  sdk!: PhoedoxSdk;
}

const tagRe = /^phx-[a-z0-9]+(-[a-z0-9]+)*$/;

/**
 * Declares a plugin. Element names must start with "phx-" and every block
 * must reference an element the plugin defines.
 */
export function definePlugin(def: PluginDef): PluginDef {
  const elements = def.elements ?? {};
  for (const tag of Object.keys(elements)) {
    if (!tagRe.test(tag)) throw new Error(`definePlugin: element "${tag}" must match phx-<name>`);
  }
  for (const [kind, tag] of Object.entries(def.views ?? {})) {
    if (!(tag in elements)) throw new Error(`definePlugin: view for "${kind}" uses unknown element "${tag}"`);
  }
  for (const b of def.blocks ?? []) {
    if (!(b.element in elements)) throw new Error(`definePlugin: block "${b.id}" uses unknown element "${b.element}"`);
  }
  return def;
}

/** Item types of the store (manifest `type`). */
export type ItemType = "plugin" | "theme" | "app";

/**
 * phoedox-plugin.json (see schema/phoedox-plugin.schema.json and go/pdk). Themes carry theme.json and an
 * optional theme.css, app templates app.json and files/…; neither has a backend, frontend or permissions.
 */
export interface Manifest {
  type?: ItemType;
  id: string;
  name: string;
  version: string;
  /** Required for plugins. */
  hostApi?: string;
  engines: { phoedox: string };
  description?: string;
  /** Lucide icon name; with category it makes the plugin's tile. */
  icon?: string;
  /** Store section and tile colour (default other). */
  category?: Category;
  /** SVG at the package root shown instead of the tile (the product's own logo where its brand allows it). */
  logo?: string;
  /** Variant of logo for dark backgrounds. */
  logoDark?: string;
  screenshots?: { file: string; caption?: string }[];
  backend?: { wasm: string; memoryMb?: number };
  frontend?: { module: string };
  permissions?: string[];
  criticalPath?: boolean;
  contributes?: Contributes;
}

/** Store categories (manifest `category`); each has a tile colour. */
export const categories = ["home", "network", "servers", "cloud", "monitoring", "development", "records", "blocks", "other"] as const;
export type Category = (typeof categories)[number];

/** What a plugin adds to Phoedox (manifest `contributes`). */
export interface Contributes {
  kinds?: { id: string; schema?: string; icon?: string }[];
  relations?: { id: string; from: string[]; to: string[]; card?: string }[];
  mcpTools?: { name: string; description?: string; input?: string; control?: boolean; timeoutSec?: number; target?: { arg: string; attr?: string } }[];
  events?: string[];
  /** Content blocks for pages; the backend must export block_render. */
  blocks?: ManifestBlock[];
  /**
   * JSON Schema file with the plugin's options per project (boolean, string with or without enum,
   * integer, number; title, description, default; translations in "x-i18n"). Project owners set
   * them in the project's plugin settings; the backend reads them with pdk.Settings.
   */
  settings?: string;
  /** Page templates in the "new page" type picker (ADR-0098). */
  pages?: ManifestPage[];
  /** Entries of the project's import dialog (ADR-0098). */
  importers?: ManifestImporter[];
  /** Document types (ADR-0087): the element shows and edits a document; its content is a JSON object. */
  documentTypes?: ManifestDocType[];
    /** Tabs of a project, full-screen views and buttons on documents that open a view (ADR-0087). */
    tabs?: TabDef[];
    screens?: ScreenDef[];
    documentActions?: DocActionDef[];
}

export interface ManifestDocType {
  /** The document type: 2–30 lowercase letters and digits (not a core type). */
  id: string;
  label: string;
  description?: string;
  /** Lucide icon name. */
  icon?: string;
  /** The element (phx-<name>) that shows the document. */
  element: string;
  i18n?: Record<string, Texts>;
  /** The element uses the full width of the page. */
  wide?: boolean;
  /** People edit in a shared draft and publish it (live editing with several people, review); see DocTypeElement. */
  drafts?: boolean;
}

/**
 * Properties Phoedox sets on the element of a document type (ADR-0087).
 * Send changes with emitDocChange; Phoedox saves them after a short pause
 * and sets doc and content again with the stored version.
 *
 * Types with `drafts`: Phoedox shows "Edit" above the element and runs the
 * shared draft. While someone edits, `editable` and `editing` are true and
 * `content` is the draft, kept in step live with everyone editing it (every
 * item of a top-level array of objects with an `id` is shared on its own, so
 * people changing different items do not overwrite each other; set
 * `liveCollections` to name those arrays yourself). Send every change with
 * emitDocChange; share the pointer with emitDocCursor. Publishing, undo and
 * redo are Phoedox's.
 */
export interface DocTypeElement<C = Record<string, unknown>> extends HTMLElement {
  project: string;
  doc: { id: string; slug: string; type: string; title: string; version: number };
  content: C;
  editable: boolean;
  locale: string;
  /** In the live draft (types with drafts). */
  editing?: boolean;
  /** Others in the live draft, with the pointer they shared. */
  peers?: DocPeer[];
  /** Arrays shared item by item (default: detected from the content). */
  liveCollections?: string[];
}

/** Someone else in a document's live draft. */
export interface DocPeer { id: number; name: string; color: string; cursor?: unknown }

/** Shares this person's pointer with the others in the live draft (a small JSON value, e.g. [x, y]; undefined hides it). */
export function emitDocCursor(el: HTMLElement, cursor?: unknown) {
  el.dispatchEvent(new CustomEvent("phx-cursor", { detail: { cursor }, bubbles: true, composed: true }));
}

/** Sends a document's new content to Phoedox (from a document type's element). */
export function emitDocChange<C extends Record<string, unknown>>(el: HTMLElement, content: C) {
  el.dispatchEvent(new CustomEvent("phx-change", { detail: { content }, bubbles: true, composed: true }));
}

/**
 * A tab of a project (manifest contributes.tabs): an entry in the project's navigation that shows
 * the element as a page of the project (/p/<project>/t/<id>). Phoedox sets project.
 */
export interface TabDef { id: string; label: string; description?: string; icon?: string; element: string; i18n?: Record<string, Texts> }

/**
 * A full-screen view without the app around it (contributes.screens), e.g. a wall display:
 * /x/<project>/<id>/<rest>. Phoedox sets project, path (the rest) and params (the query).
 */
export interface ScreenDef { id: string; label: string; description?: string; icon?: string; element: string; i18n?: Record<string, Texts> }

/** A button on every document that opens a screen for it (/x/<project>/<screen>/<document slug>). */
export interface DocActionDef { id: string; label: string; icon?: string; screen: string; i18n?: Record<string, Texts> }

/** Properties Phoedox sets on a screen's element. */
export interface ScreenElement extends HTMLElement { project: string; path: string; params: URLSearchParams }

/** Label and description in another language. */
export interface Texts { label?: string; description?: string }

export interface ManifestPage {
  /** 2–40 lowercase letters, digits and -. */
  id: string;
  label: string;
  description?: string;
  /** Lucide icon name. */
  icon?: string;
  /** Markdown of the new page (≤ 64 KB); {{entity:<kind>}} asks for an entry and becomes its slug. */
  template: string;
  /** Translations by language code. */
  i18n?: Record<string, Texts>;
  /** Picture in the package (SVG, PNG or WebP, about 4:3) for the type picker; previewDark for dark themes. */
  preview?: string;
  previewDark?: string;
}

export interface ManifestImporter {
  id: string;
  label: string;
  description?: string;
  icon?: string;
  /** File endings like ".ged". */
  accept?: string[];
  /** file (default); url is reserved for later. */
  sources?: ("file" | "url")[];
  /** One of the plugin's mcpTools; called with {content, filename, dry_run}. */
  tool: string;
  i18n?: Record<string, Texts>;
}

export interface ManifestBlock {
  /** The fenced block's info string: 2–30 lowercase letters and digits. */
  id: string;
  label: string;
  /** Lucide icon name. */
  icon?: string;
  /** phx-<name> element of the frontend that shows the block interactively. */
  element?: string;
  /** May be placed on whiteboards. */
  board?: boolean;
  /** On whiteboards the element runs interactively (e.g. a poll); needs board and element. */
  live?: boolean;
  /** Size on a whiteboard (80–2000 each). */
  size?: { w: number; h: number };
  /** A source to start from. */
  example?: string;
}
