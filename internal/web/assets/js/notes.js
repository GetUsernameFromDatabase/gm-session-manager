// Collaborative note blocks: one TipTap editor per block, kept in sync with
// ProseMirror's collab protocol. The server is the authority: steps are
// POSTed against a version, broadcast over the websocket, and a 409 hands
// back the steps to rebase on.
import { Editor, Extension } from "../vendor/tiptap-core.js";
import { StarterKit } from "../vendor/tiptap-starter.js";
import { Image } from "../vendor/tiptap-image.js";
import { collab, getVersion, receiveTransaction, sendableSteps } from "../vendor/pm-collab.js";
import { Step } from "../vendor/pm-transform.js";
import { KEY, MAX_STEPS, MAX_SUB_BLOCKS, MSG, ROUTES } from "./shared.js";
import { KEEP_IMAGES, KeepImages, LINK_PATHS, WikiLink, keepCaretBeside, linkClick, mentionActions, mentionMenu, pickFile, routePath, showMenu, touchDrag } from "./wikilink.js";

const ATTACHMENT_PREFIX = routePath(ROUTES.attachment, ""); // "/attachments/"
const ATTACHMENT_SRC = new RegExp(`^${ATTACHMENT_PREFIX}(\\d+)$`);
const SNAPSHOT_EVERY_MS = 10000;
const SETTLE_MS = 300; // after compositionend, before a peer's steps may redraw the text
const editors = new Map(); // block id -> BlockEditor

function randomID() {
  return Math.random().toString(36).slice(2, 10) + Date.now().toString(36);
}

/** openWeb opens a peer's link or picture only as a web page: never javascript: or data: URLs. */
function openWeb(url) {
  const u = new URL(url, location.href);
  if (u.protocol === "https:" || u.protocol === "http:") window.open(u, "_blank", "noopener");
}

async function json(res) {
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  return res.json();
}

const Collab = Extension.create({
  name: "collab",
  addOptions() {
    return { version: 0, clientID: "" };
  },
  addProseMirrorPlugins() {
    return [collab({ version: this.options.version, clientID: this.options.clientID })];
  },
});

/**
 * links lists the [[mentions]] in a document for backlinks (attached
 * pictures are not link targets).
 */
function links(doc) {
  const out = [];
  const walk = (n) => {
    if (n.type === "mention" && n.attrs && n.attrs.id) {
      const [type, id] = String(n.attrs.id).split(":");
      const num = Number(id);
      if (LINK_PATHS[type] && type !== "attachment" && num > 0 && !out.some((l) => l.type === type && l.id === num)) {
        out.push({ type, id: num });
      }
    }
    (n.content || []).forEach(walk);
  };
  walk(doc);
  return out;
}

class BlockEditor {
  constructor(el, id) {
    this.el = el;
    this.id = id;
    this.clientID = randomID();
    this.inflight = false;
    this.destroyed = false;
  }

  // replay false drops the unsent edits (the server refused them).
  async start(replay = true) {
    const data = await json(await fetch(routePath(ROUTES.blockDoc, this.id)));
    if (this.destroyed) return;
    // After a 410 (fell behind a snapshot): edits not yet confirmed, to replay onto the fresh doc.
    const unsent = replay && this.editor && sendableSteps(this.editor.state)?.steps.map((s) => s.toJSON());
    // Typing goes on into the new editor, at the same place.
    const caret = this.editor?.isFocused && this.editor.state.selection.from;
    this.editor?.destroy();
    this.editor = new Editor({
      element: this.el,
      editable: data[KEY.editable],
      content: data[KEY.doc],
      extensions: [
        StarterKit.configure({ link: { openOnClick: false } }),
        // Attached pictures from before they became [[links]] (attachedPicture).
        Image,
        WikiLink,
        KeepImages,
        Collab.configure({ version: data[KEY.docVersion], clientID: this.clientID }),
      ],
      onUpdate: () => this.send(),
      onSelectionUpdate: keepCaretBeside,
    });
    this.settled = 0;
    this.waiting = false;
    this.editor.view.dom.addEventListener("compositionend", () => {
      this.settled = performance.now() + SETTLE_MS;
      if (this.waiting) this.hold();
    });
    this.lastSnapshot = data[KEY.docVersion];
    this.receive({ version: data[KEY.docVersion], steps: data[KEY.steps], clientIDs: data[KEY.clientIDs] });
    if (unsent?.length) this.replay(unsent);
    if (caret) this.editor.commands.focus(caret);
    gsm.send({ type: MSG.sub, blocks: [this.id] });
    // Steps committed between /doc and the subscription are never pushed.
    this.catchUp();
    clearInterval(this.timer); // start() runs again after a 410
    this.timer = setInterval(() => this.snapshot(), SNAPSHOT_EVERY_MS);
  }

  // replay applies steps made against an older doc; those that no longer fit are dropped.
  replay(steps) {
    const tr = this.editor.state.tr;
    const dropped = steps.filter((s) => tr.maybeStep(Step.fromJSON(this.editor.schema, s)).failed).length;
    if (tr.docChanged) this.editor.view.dispatch(tr);
    if (dropped) window.templ.toast.add({ type: "error", description: "Some of your recent edits to this note could not be kept." });
  }

  setEditable(on) {
    if (this.editor && this.editor.isEditable !== on) this.editor.setEditable(on);
  }

  version() {
    return getVersion(this.editor.state);
  }

  // receive applies steps that start at p.version, skipping any already
  // applied and fetching any gap first.
  receive(p) {
    if (!this.editor || !p.steps) return;
    const have = this.version();
    // A gap ahead means a peer's steps, which wait out a composition anyway.
    if (p.version > have) return this.composing() ? this.hold() : this.catchUp();
    const skip = have - p.version;
    const steps = p.steps.slice(skip);
    // A 409 may bring only steps the websocket already applied: send the rebased edits anyway.
    if (!steps.length) return this.send();
    const clientIDs = p.clientIDs.slice(skip);
    // A peer's steps change the DOM, which under an IME composition (phone keyboards compose whole words)
    // duplicates text: hold them until it has settled. Confirmations of our own steps leave the doc alone.
    const peer = this.composing() ? clientIDs.findIndex((id) => String(id) !== this.clientID) : -1;
    this.waiting = peer >= 0;
    if (this.waiting) {
      this.hold();
      steps.length = clientIDs.length = peer;
      if (!peer) return;
    }
    const schema = this.editor.schema;
    const tr = receiveTransaction(
      this.editor.state,
      steps.map((s) => Step.fromJSON(schema, s)),
      clientIDs,
    );
    this.editor.view.dispatch(tr);
    this.send();
  }

  async catchUp() {
    if (!this.editor) return;
    const res = await fetch(`${routePath(ROUTES.blockSteps, this.id)}?since=${this.version()}`).catch(() => null);
    if (res?.status === 410) return this.start(); // trimmed behind a snapshot
    if (res?.ok) return this.receive(await res.json());
    // While held, sending waits on this fetch: keep trying.
    if (this.waiting) this.retry = setTimeout(() => this.catchUp(), 2000);
  }

  // composing is true during an IME composition and briefly after it, while
  // ProseMirror still reads the composed text from the DOM.
  composing() {
    return this.editor.view.composing || performance.now() < this.settled;
  }

  // hold catches up once an IME composition has settled; compositionend
  // calls it again, so a long composition is checked only now and then.
  // Until then send() waits: the server would refuse steps this far behind.
  hold() {
    this.waiting = true;
    clearTimeout(this.retry);
    const wait = this.editor.view.composing ? 1000 : this.settled - performance.now();
    this.retry = setTimeout(() => this.catchUp(), Math.max(wait, 0));
  }

  async send() {
    if (this.destroyed || this.inflight || this.waiting || !this.editor || !this.editor.isEditable) return;
    const s = sendableSteps(this.editor.state);
    if (!s) return;
    this.inflight = true;
    try {
      const res = await fetch(routePath(ROUTES.blockSteps, this.id), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ version: s.version, clientID: String(s.clientID), steps: s.steps.slice(0, MAX_STEPS).map((x) => x.toJSON()) }), // the rest go once these are confirmed
      });
      this.inflight = false;
      if (res.status === 409) {
        this.receive(await res.json()); // rebases, then sends again
      } else if (res.status === 410) {
        await this.start();
      } else if (res.ok) {
        // Confirmation normally arrives over the websocket; fetch it too in
        // case the socket is down.
        await this.catchUp();
        // Edits made while this POST was out: a confirmation that arrived meanwhile could not send them.
        this.send();
      } else if (res.status === 400 || res.status === 413 || res.status === 422) {
        // Refused for good: retrying would loop. Say why and reload without the refused edits.
        const data = await res.json().catch(() => ({}));
        window.templ.toast.add({ type: "error", description: data[KEY.error] || "This edit could not be saved." });
        await this.start(false);
      } else if (res.status !== 403 && res.status !== 404) {
        // Not after 403/404 (gone or no longer editable): the refetch that follows redraws the block.
        setTimeout(() => this.send(), 2000);
      }
    } catch {
      this.inflight = false;
      setTimeout(() => this.send(), 2000);
    }
  }

  // snapshot stores the whole document so the server can trim old steps
  // and index text and links. Only when everything local is confirmed.
  snapshot(keepalive = false) {
    if (!this.editor || !this.editor.isEditable) return;
    const v = this.version();
    if (v <= this.lastSnapshot || sendableSteps(this.editor.state)) return;
    const previous = this.lastSnapshot;
    this.lastSnapshot = v;
    const doc = this.editor.getJSON();
    /** A failed save puts the mark back so the next tick retries. */
    const undo = () => {
      if (this.lastSnapshot === v) this.lastSnapshot = previous;
    };
    fetch(routePath(ROUTES.blockSnapshot, this.id), {
      method: "POST",
      keepalive,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ version: v, doc, text: this.editor.getText(), links: links(doc) }),
    })
      .then((res) => res.ok || undo())
      .catch(undo);
  }

  // upload stores a file on this block; null (after telling the user) on failure.
  async upload(file) {
    const form = new FormData();
    form.append("file", file);
    const res = await fetch(routePath(ROUTES.blockAttachments, this.id), { method: "POST", body: form });
    const data = await res.json();
    if (!res.ok) {
      alert(data[KEY.error] || "Upload failed");
      return null;
    }
    return data;
  }

  async attach(file) {
    const data = await this.upload(file);
    if (!data) return;
    const chain = this.editor.chain().focus("end");
    if (data[KEY.image]) chain.insertContent(attachedPicture(data[KEY.id], data[KEY.name], "break")).run();
    else chain.insertContent({ type: "text", text: data[KEY.name], marks: [{ type: "link", attrs: { href: data[KEY.url] } }] }).run();
  }

  destroy() {
    this.destroyed = true;
    clearInterval(this.timer);
    clearTimeout(this.retry);
    this.snapshot(true);
    gsm.send({ type: MSG.unsub, blocks: [this.id] });
    this.editor?.destroy();
  }
}

/**
 * sync mounts editors for new blocks, drops removed ones and follows
 * editability changes after any swap.
 */
function sync() {
  const seen = new Set();
  document.querySelectorAll("[data-editor]").forEach((el) => {
    const id = Number(el.dataset.editor);
    seen.add(id);
    const article = el.closest("[data-block]");
    const editable = article ? article.dataset.editable === "true" : false;
    let ed = editors.get(id);
    if (!ed || ed.el !== el) {
      ed?.destroy();
      ed = new BlockEditor(el, id);
      watchDrag(el);
      editors.set(id, ed);
      ed.ready = ed.start().catch((err) => console.error("note block", id, err));
    } else {
      ed.setEditable(editable);
    }
  });
  for (const [id, ed] of editors) {
    if (!seen.has(id)) {
      ed.destroy();
      editors.delete(id);
    }
  }
}

document.addEventListener("gsm:json", (e) => {
  const m = e.detail;
  if (m.type === MSG.steps) editors.get(m.block)?.receive(m);
});

// After a reconnect, resubscribe and fetch whatever was missed.
document.addEventListener("gsm:wsopen", () => {
  if (!editors.size) return;
  const ids = [...editors.keys()];
  for (let i = 0; i < ids.length; i += MAX_SUB_BLOCKS) {
    gsm.send({ type: MSG.sub, blocks: ids.slice(i, i + MAX_SUB_BLOCKS) });
  }
  editors.forEach((ed) => ed.catchUp());
});

document.addEventListener("change", (e) => {
  const input = e.target.closest("input[data-attach]");
  if (!input || !input.files.length) return;
  editors.get(Number(input.dataset.attach))?.attach(input.files[0]);
  input.value = "";
});

/** attachedPicture is the [[link]] node of a picture uploaded to a block. */
const attachedPicture = (id, name, float) => ({ type: "mention", attrs: { id: `attachment:${id}`, label: name, float } });

/**
 * nodeActions offers what can be done to the [[link]], attached image or
 * file link that was clicked in an editable block.
 */
function nodeActions(ed, target, e) {
  const view = ed.editor.view;
  const hit = view.posAtCoords({ left: e.clientX, top: e.clientY });
  if (!hit) return;
  const chain = () => ed.editor.chain().focus();
  const upload = (file) => ed.upload(file);
  if (mentionActions(ed.editor, target, e, { upload })) return;
  const pos = hit.inside;
  const node = pos >= 0 ? view.state.doc.nodeAt(pos) : null;
  if (target.closest("img") && node && node.type.name === "image") {
    const point = { left: e.clientX, top: e.clientY, bottom: e.clientY };
    const attached = ATTACHMENT_SRC.exec(node.attrs.src);
    if (!attached) {
      showMenu(point, [
        ["Open", () => openWeb(node.attrs.src), "external-link"],
        null,
        ["Remove", () => chain().setMeta(KEEP_IMAGES, false).deleteRange({ from: pos, to: pos + node.nodeSize }).run(), "trash-2", true],
      ]);
      return;
    }
    // An attached picture from before they became [[links]]: make it one, on its own line as it was, then show that menu.
    const { schema, tr } = view.state;
    const picture = schema.nodeFromJSON(attachedPicture(attached[1], node.attrs.alt || "", "break"));
    view.dispatch(tr.replaceWith(pos, pos + node.nodeSize, schema.nodes.paragraph.create(null, picture)));
    mentionMenu(ed.editor, pos + 1, point, { upload });
    return;
  }
  const link = target.closest("a[href]");
  if (!link) return;
  const href = link.getAttribute("href");
  /** Select the whole link so Replace and Remove act on all of its text. */
  const select = () => chain().setTextSelection(hit.pos).extendMarkRange("link");
  const actions = [
    ["Open", () => openWeb(href), "external-link"],
    null,
    ["Remove", () => select().deleteSelection().run(), "trash-2", true],
  ];
  if (href.startsWith(ATTACHMENT_PREFIX)) {
    actions.splice(2, 0, [
      "Replace…",
      () =>
        pickFile("", async (file) => {
          const data = await ed.upload(file);
          if (data) select().insertContent({ type: "text", text: data[KEY.name], marks: [{ type: "link", attrs: { href: data[KEY.url] } }] }).run();
        }),
      "pencil",
    ]);
  }
  showMenu(link.getBoundingClientRect(), actions);
}

// In an editable block a click on a link or attachment opens its menu;
// Ctrl/Cmd-click follows the link.
document.addEventListener("click", (e) => {
  if (!e.target.closest(".note-editor a[href], .note-editor img")) return;
  const ed = [...editors.values()].find((x) => x.el.contains(e.target));
  linkClick(e, ed?.editor, () => nodeActions(ed, e.target, e));
});

const watchDrag = touchDrag((el) => [...editors.values()].find((x) => x.el.contains(el))?.editor);


document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "hidden") editors.forEach((ed) => ed.snapshot(true));
});

/** Editors change the DOM on every keystroke; {@link sync} at most once a frame. */
let queued = false;
new MutationObserver(() => {
  if (queued) return;
  queued = true;
  requestAnimationFrame(() => {
    queued = false;
    sync();
  });
}).observe(document.body, { childList: true, subtree: true });
sync();

// Editors fill in after load, so the browser's own restore on Back hits a short page; restore once they have.
history.scrollRestoration = "manual";
window.addEventListener("pagehide", () => history.replaceState({ ...history.state, scrollY: window.scrollY }, ""));
const savedY = history.state?.scrollY;
if (savedY) Promise.allSettled([...editors.values()].map((ed) => ed.ready)).then(() => window.scrollTo(0, savedY));
