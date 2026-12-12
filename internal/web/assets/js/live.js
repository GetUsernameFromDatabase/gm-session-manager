// Live views. Each [data-live] root on the page is a view the hub keeps
// current: it sends only the values that changed, as JSON. Elements bind
// keys with data-bind="target=key ..." (target: text, value, show, reveal, or an
// attribute name). A change no bound element can show (new markup, a list
// row added or removed) refetches the view's HTML from /live instead.
import { ROUTES } from "./shared.js";

(function () {
  "use strict";
  const gsm = window.gsm;

  function roots(view) {
    return document.querySelectorAll(`[data-live="${CSS.escape(view)}"]`);
  }

  // watching lists the live views on this page, for the hello message.
  gsm.watching = () => [...new Set([...document.querySelectorAll("[data-live]")].map((el) => el.dataset.live))];

  /**
   * within reports whether el belongs to root. An opened shadcn dialog moves
   * its content to <body>; its owner (_templPortalOwner) stays in the view.
   */
  function within(root, el) {
    if (root.contains(el)) return true;
    const owner = el.closest("[data-base-ui-portal]")?._templPortalOwner;
    return !!owner && within(root, owner);
  }

  /** inside lists a view root's elements matching sel, portaled ones included. */
  const inside = (root, sel) => [...root.querySelectorAll(sel), ...[...document.querySelectorAll(`[data-base-ui-portal] ${sel}`)].filter((el) => !root.contains(el) && within(root, el))];

  /** bindings maps each key of a view to the elements showing it. */
  function bindings(view) {
    const map = new Map();
    for (const root of roots(view)) {
      for (const el of [root, ...inside(root, "[data-bind]")]) {
        for (const spec of (el.dataset.bind || "").split(" ")) {
          const i = spec.indexOf("=");
          if (i < 0) continue;
          const key = spec.slice(i + 1);
          if (!map.has(key)) map.set(key, []);
          map.get(key).push({ el, target: spec.slice(0, i) });
        }
      }
    }
    return map;
  }

  function show(el, target, value) {
    switch (target) {
      case "text":
        // Text going away as its element hides stays for the hide transition.
        if (value === "" && el.closest("[hidden],[data-closed]")) break;
        el.textContent = value;
        break;
      case "value":
        el.defaultValue = value; // what a form reset and its change check compare against
        if (document.activeElement !== el) el.value = value; // never under the cursor
        break;
      case "show":
        el.hidden = !value;
        break;
      case "reveal": // hidden's display:none !important would cut a transition short
        el.toggleAttribute("data-closed", !value);
        break;
      default:
        el.setAttribute(target, String(value));
    }
  }

  const edited = (el) => el.matches("textarea, input:not([type=hidden],[type=checkbox],[type=radio],[type=file])") && el.value !== el.defaultValue;
  /**
   * typing reports whether a view shows a form with unsaved text, or has
   * the caret in a rich-text editor (NPC fields save as they go), which a
   * refetch would wipe (a form in a closed dialog does not count).
   */
  const typing = (view) =>
    [...roots(view)].some(
      (root) =>
        (document.activeElement?.isContentEditable && root.contains(document.activeElement)) ||
        inside(root, "form").some((f) => f.checkVisibility() && [...f.elements].some(edited)),
    );

  const inflight = new Map(); // view -> fetch again
  const waiting = new Set();
  /**
   * refetch reloads a view's fragments (out-of-band swaps). A change that
   * lands while a refetch is in flight fetches again afterwards; one that
   * lands while the user types waits until the form is saved or reset.
   */
  gsm.refetch = (view) => {
    if (typing(view)) {
      waiting.add(view);
      return;
    }
    waiting.delete(view);
    if (inflight.has(view)) {
      inflight.set(view, true);
      return;
    }
    inflight.set(view, false);
    // The page's campaign keeps the view's compendium links in it.
    const q = new URLSearchParams({ v: view, campaign: document.body.dataset.campaign ?? "" });
    gsm.ajax("GET", ROUTES.live + "?" + q, { swap: "none" }).finally(() => {
      const again = inflight.get(view);
      inflight.delete(view);
      if (again) gsm.refetch(view);
    });
  };

  const reloading = new Map(); // id -> load again
  const held = new Set();
  /**
   * reload loads a region that follows a live view (data-reload-on) from
   * data-reload-url, or the page's address (its tab's query). A region that
   * is itself an out-of-band root is answered out of band like a refetch;
   * any other is swapped in place. A form sends its fields (ticked boxes
   * stay ticked); data-reload-rows names a parameter carrying how many rows
   * ([data-row]) it shows, so a scrolled list keeps them. Like {@link gsm.refetch}, it
   * loads again after one in flight, and waits while focus is inside (a
   * search being typed is not in the address yet).
   */
  function reload(id) {
    const el = document.getElementById(id);
    if (!el) return;
    if (el.contains(document.activeElement)) {
      held.add(id);
      return;
    }
    held.delete(id);
    if (reloading.has(id)) {
      reloading.set(id, true);
      return;
    }
    reloading.set(id, false);
    const values = {};
    // A form sends what it holds, except inside [data-reload-skip] (the
    // picker's downloaded books, ticked by the server, maybe deleted since).
    if (el instanceof HTMLFormElement) {
      for (const f of el.elements) {
        if (!f.name || f.disabled || (/^(checkbox|radio)$/.test(f.type) && !f.checked) || f.closest("[data-reload-skip]")) continue;
        values[f.name] = f.name in values ? [values[f.name], f.value].flat() : f.value;
      }
    }
    if (el.dataset.reloadRows) values[el.dataset.reloadRows] = el.querySelectorAll("[data-row]").length;
    const url = el.dataset.reloadUrl ?? location.pathname + gsm.tabSearch(el);
    const swap = el.hasAttribute("hx-swap-oob") ? "none" : "outerHTML";
    gsm.ajax("GET", url, { target: "#" + id, swap, values }).finally(() => {
      const again = reloading.get(id);
      reloading.delete(id);
      if (again) reload(id);
    });
  }

  // A refetched view replaces its markup; scrolled lists inside it keep
  // their place (data-keep-scroll, matched by id), expanded lists and opened
  // <details> stay open (data-keep-open), and tabs their active tab.
  // The old target is still in the document here, and the microtask runs
  // after the swap, before paint. Tabs wait for the settle, which puts the
  // server's classes back on their panels (they have ids).
  document.addEventListener("htmx:before:swap", (e) => {
    const { tasks } = e.detail;
    for (const task of [...tasks]) {
      if (task.type !== "oob") continue;
      const view = task.target.dataset?.live;
      // Typing may have started after the refetch did: keep the text, load later.
      if (view && typing(view)) {
        tasks.splice(tasks.indexOf(task), 1);
        waiting.add(view);
        continue;
      }
      keepState(task.target, view);
    }
  });
  /** keepState restores what a swap of the live view root (or region) would reset. */
  function keepState(target, view) {
    if (view) {
      for (const el of document.querySelectorAll(`[data-reload-on="${CSS.escape(view)}"][id]`)) reload(el.id);
    }
    for (const el of target.querySelectorAll('[data-slot="tabs"][id]')) {
      const value = el.querySelector('[data-slot="tabs-trigger"][data-active]')?.dataset.templValue;
      if (!value) continue;
      document.addEventListener("htmx:after:swap", () => {
        const now = document.getElementById(el.id);
        if (now) window.templ.tabs.setActive(now, value);
      }, { once: true });
    }
    for (const el of target.querySelectorAll("[data-keep-scroll][id]")) {
      const { id, scrollTop } = el;
      queueMicrotask(() => {
        const now = document.getElementById(id);
        if (now) now.scrollTop = scrollTop;
      });
    }
    for (const el of target.querySelectorAll("[data-keep-open][id]:is([data-open], details[open])")) {
      const { id } = el;
      queueMicrotask(() => {
        const now = document.getElementById(id);
        if (!now) return;
        if (now.localName === "details") {
          now.open = true;
          return;
        }
        now.setAttribute("data-open", "");
        now.querySelector("[aria-expanded]")?.setAttribute("aria-expanded", "true");
      });
    }
  }

  gsm.applyPatch = (m) => {
    const st = document.getElementById("ws-state");
    if (st) {
      st.dataset.epoch = m.epoch;
      st.dataset.seq = m.seq;
    }
    for (const p of m.views || []) {
      const set = p.set || {};
      const map = p.refetch ? null : bindings(p.v);
      // A key nothing shows yet, or a shown key going away, means the
      // markup itself changed. While a refetch is in flight its older HTML
      // would undo the patch, so that refetch is followed by another.
      if (!map || inflight.has(p.v) || Object.keys(set).some((k) => !map.has(k)) || (p.del || []).some((k) => map.has(k))) {
        gsm.refetch(p.v);
        continue;
      }
      for (const [k, v] of Object.entries(set)) {
        for (const b of map.get(k)) show(b.el, b.target, v);
      }
    }
  };

  // Without a websocket the actor's own changes would not show: refetch
  // the page's views after each successful change instead. Not after a 422:
  // it changed nothing, and a refetch would wipe its message from the form.
  document.addEventListener("htmx:finally:request", (e) => {
    const { ctx } = e.detail;
    const changed = ctx.response?.status < 300;
    if (!gsm.socket && changed && ctx.request.method !== "GET") gsm.watching().forEach(gsm.refetch);
  });

  /** A saved form's text is no longer unsaved; then the waiting views load. */
  const retry = () => {
    [...waiting].forEach(gsm.refetch);
    [...held].forEach(reload);
  };
  document.addEventListener("htmx:finally:request", (e) => {
    // The request's form, kept by htmx: the source may be detached by now (the add-monster button clears its list).
    const { ctx } = e.detail;
    const form = ctx.request.form ?? ctx.sourceElement.closest?.("form");
    // A command form's box already holds the next command, not the sent one.
    if (form && e.detail.successful && !form.dataset.command) [...form.elements].forEach((el) => "defaultValue" in el && (el.defaultValue = el.value));
    retry();
  });
  document.addEventListener("reset", () => setTimeout(retry));
  document.addEventListener("focusout", () => setTimeout(retry));
})();
