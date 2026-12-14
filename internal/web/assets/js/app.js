// Page glue for htmx and the websocket. Loaded as a module after the classic
// htmx scripts (modules run deferred, in order, once the page is parsed).
import {
  CMD_FIELD,
  CONSOLE_LEVELS,
  CONSOLE_MSG,
  CONSOLE_PAGE,
  CONSOLE_SIZE,
  IMPORT_CAT_SOURCE,
  IMPORT_CAT_TARGET,
  IMPORT_NOT_SAVED,
  IMPORT_FILTER_ALL,
  IMPORT_FILTER_CAT_PREFIX,
  IMPORT_FILTER_CATEGORY,
  IMPORT_FILTER_NONE,
  IMPORT_FILTER_STATUS,
  IMPORT_LINK_FIELD,
  IMPORT_LINK_ROW,
  IMPORT_ROWS_FIELD,
  IMPORT_STATUS_ANY,
  IMPORT_STATUS_BROKEN,
  IMPORT_STATUS_SHARED,
  IMPORT_STATUS_TICKED,
  IMPORT_STATUS_UNTICKED,
  MSG,
  ROUTES,
} from "./shared.js";

(function () {
  "use strict";

  // The tab's recent console and uncaught errors go with a bug report. Kept
  // in sessionStorage so they survive page loads. A module runs after the
  // parse, so a load that failed during it (an image) is not seen.
  const CONSOLE_KEY = "gsm-console";
  let consoleLog = [];
  try {
    consoleLog = JSON.parse(sessionStorage.getItem(CONSOLE_KEY)) || [];
  } catch (_) {}
  const consoleArg = (v) => {
    if (typeof v === "string") return v;
    if (v instanceof Error) return v.stack || `${v.name}: ${v.message}`;
    try {
      return JSON.stringify(v);
    } catch (_) {
      return String(v);
    }
  };
  const keepConsole = (level, args) => {
    const msg = args.map(consoleArg).join(" ").slice(0, CONSOLE_MSG);
    consoleLog = [...consoleLog, { at: new Date().toISOString(), level, msg, page: location.pathname.slice(0, CONSOLE_PAGE) }].slice(-CONSOLE_SIZE);
    try {
      sessionStorage.setItem(CONSOLE_KEY, JSON.stringify(consoleLog));
    } catch (_) {}
  };
  for (const level of CONSOLE_LEVELS) {
    const original = console[level].bind(console);
    console[level] = (...args) => {
      keepConsole(level, args);
      original(...args);
    };
  }
  // Uncaught errors and failed loads (an image, a script) are logged like any
  // other error. Capture: load errors do not bubble.
  addEventListener(
    "error",
    (e) => {
      const el = e.target;
      if (el instanceof Element) console.error(`Failed to load ${el.tagName.toLowerCase()}:`, el.currentSrc || el.src || el.href);
      else console.error(e.error || `${e.message} (${e.filename}:${e.lineno})`);
    },
    true,
  );
  addEventListener("unhandledrejection", (e) => console.error("Unhandled rejection:", e.reason));

  // Responses are out-of-band fragments (flash messages, refetched live
  // views); nothing swaps into the element that made the request unless it
  // asks with hx-swap.
  htmx.config.defaultSwap = "none";
  // An error response swaps nothing into its target, but its out-of-band flash
  // (a 422 carries the message to show) still shows.
  htmx.config.noSwap = [204, 304, "4xx", "5xx"];
  // Long imports must not be cut off (htmx 4 times out at 60 s by default).
  htmx.config.defaultTimeout = 0;
  // Back reloads the page: htmx 4 would refetch it and swap it into <body>, but
  // the page's hx-swap-oob regions (Browse) are pulled out of that swap and lost.
  htmx.config.history = "reload";
  // Keep the socket open while the page is hidden: join requests and the
  // catch-up after a missed update rely on it.
  (htmx.config.ws ??= {}).pauseOnBackground = false;

  // htmx 4 joins an array value into one "a,b" field and sends the enclosing
  // form with every request: send one field per item, and for a source marked
  // data-vals-only only its own hx-vals.
  document.addEventListener("htmx:config:request", (e) => {
    const { ctx } = e.detail;
    const body = ctx.request.body;
    for (const vals of [ctx.vals, ctx.values]) {
      for (const [k, v] of Object.entries(vals ?? {})) {
        if (!Array.isArray(v)) continue;
        body.delete(k);
        v.forEach((item) => body.append(k, item));
      }
    }
    if (ctx.sourceElement.hasAttribute("data-vals-only")) {
      for (const k of new Set(body.keys())) if (!(k in (ctx.vals ?? {}))) body.delete(k);
    }
  });

  /**
   * Theme is per device; the inline head script in layout.templ applies it
   * before first paint and uses the same key.
   */
  const THEME_KEY = "gsm-theme";

  const gsm = (window.gsm = {
    socket: null,

    toggleTheme() {
      const dark = document.documentElement.classList.toggle("dark");
      try {
        localStorage.setItem(THEME_KEY, dark ? "dark" : "light");
      } catch (_) {}
    },

    // send writes a JSON message to the hub if connected.
    send(msg) {
      if (gsm.socket) gsm.socket.send(JSON.stringify(msg));
    },

    openSwitcher() {
      const d = document.getElementById("switcher");
      if (!d) return;
      d.showModal();
      // The dialog has no padding, so a click whose target is the dialog itself landed on the backdrop.
      d.onclick = (e) => { if (e.target === d) d.close(); };
      const input = d.querySelector("input");
      input.value = "";
      input.focus();
      htmx.trigger(input, "search");
    },

    // ajax is htmx.ajax from a source of its own: htmx runs one request per
    // element and drops all but the last one queued, so live refetches of
    // different views sharing the default source (<body>) were lost. Calls
    // where only the latest matters (source order, builder) keep <body>.
    ajax(verb, url, ctx) {
      const source = document.body.appendChild(document.createElement("span"));
      source.hidden = true;
      return htmx.ajax(verb, url, { ...ctx, source }).finally(() => source.remove());
    },
  });

  // The display window shows the picture the GM picked. The pick lives on the
  // server; a hidden live marker (DisplayMarker) carries it to every page, and
  // its attributes are followed here.
  const displayMarker = () => document.getElementById("display-marker");

  /**
   * syncDisplay shows the marker's pick: the display page's picture (or the
   * campaign's name while nothing is picked) and the pressed state of every
   * show button.
   */
  function syncDisplay() {
    const marker = displayMarker();
    if (!marker) return;
    const { pick, src, name } = marker.dataset;
    const img = document.getElementById("display-image");
    if (img) {
      img.hidden = !pick;
      if (pick) {
        img.alt = name;
        if (img.getAttribute("src") !== src) img.src = src;
      } else img.removeAttribute("src");
    }
    const idle = document.getElementById("display-idle");
    if (idle) idle.hidden = !!pick;
    document.querySelectorAll("[data-show]").forEach((b) => {
      b.setAttribute("aria-pressed", String(!!pick && b.dataset.show === pick));
    });
  }

  /** postDisplay sends the GM's pick ("kind:id", "join", or "" to clear). */
  function postDisplay(pick) {
    const [kind = "", id = ""] = pick.split(":");
    // routePath lives in wikilink.js, which pulls in TipTap: not worth loading on every page.
    const url = ROUTES.display.replace(":campaign", document.body.dataset.campaign);
    return gsm.ajax("POST", url, { values: { kind, id }, swap: "none" });
  }

  Object.assign(gsm, {
    /**
     * showImage puts a pick ("image:12", "attachment:5" or "join") on the
     * display window, or clears it when that pick is already shown.
     */
    showImage(pick) {
      return postDisplay(displayMarker()?.dataset.pick === pick ? "" : pick);
    },

    clearDisplay() {
      return postDisplay("");
    },

    // openDisplay opens the display as its own window, or focuses it.
    openDisplay(href) {
      const win = window.open(href, "gsm-display", "popup,width=1280,height=720");
      if (win) win.focus();
      return !!win;
    },
  });

  // The marker's attributes are patched by live.js, all in one go.
  new MutationObserver(syncDisplay).observe(document.body, { subtree: true, attributes: true, attributeFilter: ["data-pick", "data-src", "data-name"] });

  let sharedOrdered = false;
  /**
   * filterImport hides import rows outside the name filter, the chosen
   * category ({@link IMPORT_FILTER_ALL} for all; rows with no category carry
   * {@link IMPORT_FILTER_NONE}) and the chosen status (ticked, unticked, or a link
   * that didn't load, or one that several ticked rows share; the shared view
   * lists rows of one link together, each group under a header with the
   * link's thumbnail, row count and file name).
   */
  function filterImport(bar) {
    if (!bar) return;
    const text = bar.querySelector("[data-import-q]").value.trim().toLowerCase();
    const sel = bar.querySelector(`input[name=${IMPORT_FILTER_CATEGORY}]`);
    const category = sel ? sel.value : IMPORT_FILTER_ALL;
    const status = bar.querySelector(`input[name=${IMPORT_FILTER_STATUS}]`)?.value || IMPORT_STATUS_ANY;
    const hasStatus = (tr) => {
      const box = tr.querySelector("input[type=checkbox]");
      if (editedRows.has(tr.dataset.index)) return true;
      if (status === IMPORT_STATUS_TICKED) return box.checked;
      if (status === IMPORT_STATUS_UNTICKED) return !box.checked;
      if (status === IMPORT_STATUS_BROKEN) return linkResults.get(tr.dataset.previewSrc) === "broken";
      if (status === IMPORT_STATUS_SHARED) return tr.hasAttribute("data-shared");
      return true;
    };
    // Headers go first: orderImportRows must only ever see rows.
    document.querySelectorAll("[data-shared-head]").forEach((h) => h.remove());
    orderImportRows(status === IMPORT_STATUS_SHARED);
    document.querySelectorAll("[data-import-row]").forEach((tr) => {
      const inCategory = category === IMPORT_FILTER_ALL || tr.dataset.category === category;
      tr.hidden = !inCategory || !tr.dataset.name.toLowerCase().includes(text) || !hasStatus(tr);
    });
    if (status === IMPORT_STATUS_SHARED) addSharedHeads();
    const hint = document.getElementById("status-hint");
    if (hint) hint.hidden = !(status === IMPORT_STATUS_BROKEN && !fullCheck);
  }

  /**
   * orderImportRows lists the rows of one link together (by the lowest index
   * holding it) when grouped, else in index order again.
   */
  function orderImportRows(grouped) {
    if (!grouped && !sharedOrdered) return;
    const body = document.querySelector("[data-link-url]");
    if (!body) return;
    const trs = [...body.querySelectorAll(":scope > [data-import-row]")];
    const first = new Map();
    for (const tr of trs) {
      const i = Number(tr.dataset.index);
      const src = tr.dataset.previewSrc;
      if (src && !(first.get(src) <= i)) first.set(src, i);
    }
    const key = (tr) => (grouped ? first.get(tr.dataset.previewSrc) : undefined) ?? Number(tr.dataset.index);
    trs.sort((a, b) => key(a) - key(b) || a.dataset.index - b.dataset.index);
    body.append(...trs);
    sharedOrdered = grouped;
  }

  /** sharedFileName is the link's last path segment (the host when it has none). */
  function sharedFileName(link) {
    try {
      const url = new URL(link);
      const seg = url.pathname.split("/").filter(Boolean).pop() || "";
      try {
        return decodeURIComponent(seg) || url.host;
      } catch {
        return seg;
      }
    } catch {
      return link;
    }
  }

  function sharedHeadText(n, name) {
    return `${n} ${n === 1 ? "row" : "rows"} · ${name}`;
  }

  /**
   * addSharedHeads puts a header above each run of visible shared rows of one
   * link; rows are already listed by link, so a changed link starts a group.
   */
  function addSharedHeads() {
    const tpl = document.getElementById("shared-group-head");
    const body = document.querySelector("[data-link-url]");
    if (!tpl || !body) return;
    const links = tickedLinks();
    let prev;
    for (const tr of body.querySelectorAll(":scope > [data-import-row]:not([hidden])")) {
      if (!tr.hasAttribute("data-shared")) continue;
      const src = tr.dataset.previewSrc;
      if (src === prev) continue;
      prev = src;
      const head = tpl.content.firstElementChild.cloneNode(true);
      const name = sharedFileName(src);
      head.dataset.previewSrc = src;
      head.dataset.name = name;
      head.querySelector("img").src = src;
      head.querySelector("[data-shared-head-text]").textContent = sharedHeadText(links.get(src) || 0, name);
      tr.before(head);
    }
  }

  /**
   * encodeImportRows writes the unticked import rows for parseRowSet as "!"
   * plus runs ("a-b", "a"), so rows the keep filter hid come back ticked. A
   * run ends where the index skips a row that is not on the page; rows that
   * cannot be imported never break a run. Rows may be listed out of index
   * order (shared-link view), so they are sorted first.
   */
  function encodeImportRows(form) {
    const rows = [...form.querySelectorAll("[data-import-row]")]
      .map((tr) => {
        const box = tr.querySelector("input[type=checkbox]");
        return { i: Number(tr.dataset.index), ticked: box.disabled ? null : box.checked };
      })
      .sort((a, b) => a.i - b.i);
    const out = [];
    let start = -1;
    let end = -1;
    let prev = -2;
    const flush = () => {
      if (start >= 0) out.push(start === end ? `${start}` : `${start}-${end}`);
      start = -1;
    };
    for (const r of rows) {
      if (r.i !== prev + 1) flush();
      prev = r.i;
      if (r.ticked === null) continue;
      if (r.ticked) flush();
      else {
        if (start < 0) start = r.i;
        end = r.i;
      }
    }
    flush();
    return "!" + out.join(",");
  }

  document.addEventListener("htmx:config:request", (e) => {
    const form = document.getElementById("import-review");
    const { ctx } = e.detail;
    if (form && form.contains(ctx.sourceElement)) ctx.request.body.set(IMPORT_ROWS_FIELD, encodeImportRows(form));
  });
  document.addEventListener("submit", (e) => {
    if (e.target.id === "import-review") e.target.elements[IMPORT_ROWS_FIELD].value = encodeImportRows(e.target);
  });

  // A category edit answers with the category list and the filter bar only:
  // relabel each row from the target inputs now on the page.
  document.addEventListener("htmx:after:swap", (e) => {
    if (e.detail.ctx.target?.id !== "import-categories") return;
    const box = document.getElementById("import-categories");
    const sources = box.querySelectorAll(`input[name=${IMPORT_CAT_SOURCE}]`);
    const targets = box.querySelectorAll(`input[name=${IMPORT_CAT_TARGET}]`);
    const target = new Map();
    sources.forEach((s, i) => target.set(s.value, targets[i].value.trim()));
    document.querySelectorAll("[data-import-row]").forEach((tr) => {
      const t = target.get(tr.dataset.source) ?? "";
      tr.dataset.category = t ? IMPORT_FILTER_CAT_PREFIX + t : IMPORT_FILTER_NONE;
      tr.querySelector("[data-import-target]").textContent = t;
    });
    filterImport(document.querySelector("[data-import-filter]"));
    queueSummary();
  });

  // The ticks reach the server only with a review change or the import, so a
  // restart would lose them: save the form about a second after the last tick
  // (Tick shown clicks many boxes), and at once if the page is closing.
  const TICK_SAVE_MS = 1000;
  let tickSave = null;
  function saveImportState(keepalive) {
    clearTimeout(tickSave);
    tickSave = null;
    const form = document.getElementById("import-review");
    if (!form) return;
    const body = new URLSearchParams(new FormData(form));
    body.set(IMPORT_ROWS_FIELD, encodeImportRows(form));
    const req = fetch(form.dataset.stateUrl, { method: "POST", body, keepalive });
    // A closing page shows nothing; an open one warns, as a review refresh does.
    if (keepalive) {
      req.catch(() => {});
      return;
    }
    const warn = () => window.templ.toast.add({ type: "error", description: IMPORT_NOT_SAVED });
    req.then((res) => {
      if (!res.ok) warn();
    }, warn);
  }
  function queueImportSave() {
    clearTimeout(tickSave);
    tickSave = setTimeout(() => saveImportState(false), TICK_SAVE_MS);
  }
  window.addEventListener("pagehide", () => {
    if (tickSave !== null) saveImportState(true);
  });

  // Link check: each distinct link loads as an image, exactly as the picker
  // and display will load it, so 404s, hotlink blocks, expired links and
  // non-images all fail. The download stops as soon as the image's size is
  // known (its first few KB); an error response is a few bytes anyway.
  const LINK_CHECKS_AT_ONCE = 8;
  const LINK_TIMEOUT_MS = 10000;
  const LINK_POLL_MS = 50;
  const LINK_LABELS = { checking: "checking…", ok: "✓ loads", broken: "didn't load" };
  const linkResults = new Map(); // link -> checking | ok | broken
  /** An edited row's own check is no full check: no progress line until one runs. */
  let fullCheck = false;
  /** Edited rows stay shown under any status filter until it changes. */
  const editedRows = new Set();

  function checkLink(link) {
    return new Promise((resolve) => {
      const img = new Image();
      const started = Date.now();
      let poll = 0;
      const finish = (state) => {
        clearInterval(poll);
        img.onload = img.onerror = null;
        img.src = ""; // cancels the rest of the download
        resolve(state);
      };
      img.onload = () => finish("ok");
      img.onerror = () => finish("broken");
      poll = setInterval(() => {
        if (img.naturalWidth > 0) finish("ok");
        else if (Date.now() - started > LINK_TIMEOUT_MS) finish("broken");
      }, LINK_POLL_MS);
      img.src = link;
    });
  }

  /**
   * tickedLinks maps the links of the ticked rows that can be imported to
   * how many ticked rows hold each.
   */
  function tickedLinks() {
    const links = new Map();
    document.querySelectorAll("[data-import-row][data-preview-src]").forEach((tr) => {
      const src = tr.dataset.previewSrc;
      if (tr.querySelector("input[type=checkbox]").checked) links.set(src, (links.get(src) || 0) + 1);
    });
    return links;
  }

  /**
   * One queue for every check (full, edited row, newly ticked), so at most
   * {@link LINK_CHECKS_AT_ONCE} links load at once.
   */
  const pendingChecks = [];
  let runningChecks = 0;
  function queueChecks(links) {
    for (const link of links) {
      if (linkResults.has(link)) continue;
      linkResults.set(link, "checking");
      pendingChecks.push(link);
    }
    queueSummary();
    const worker = async () => {
      for (let link = pendingChecks.shift(); link; link = pendingChecks.shift()) {
        linkResults.set(link, await checkLink(link));
        queueSummary();
      }
      // A "Didn't load" filter can only be applied once results are in.
      if (--runningChecks === 0) filterImport(document.querySelector("[data-import-filter]"));
    };
    while (runningChecks < LINK_CHECKS_AT_ONCE && runningChecks < pendingChecks.length) {
      runningChecks++;
      worker();
    }
  }

  function checkLinks() {
    fullCheck = true;
    queueChecks(tickedLinks().keys());
  }

  /** pickStatus sets the status filter; the select's own change event applies it. */
  function pickStatus(value) {
    // Select has no wrapper: its trigger is a preceding sibling of its input,
    // after the category select's, so walk back instead of querying the bar.
    let trigger = document.querySelector(`[data-import-filter] input[name=${IMPORT_FILTER_STATUS}]`);
    while (trigger && !trigger.matches("[data-slot=select-trigger]")) trigger = trigger.previousElementSibling;
    if (trigger) window.templ.select.setValue(trigger, value);
  }

  /**
   * paintLinkResults shows each row's result and the links overview; rows
   * re-rendered by htmx get their results back here.
   */
  function paintLinkResults() {
    const links = tickedLinks();
    paintShared(links);
    const shared = [...links.values()].filter((n) => n > 1).length;
    document.querySelectorAll("[data-import-row][data-preview-src]").forEach((tr) => {
      const state = linkResults.get(tr.dataset.previewSrc);
      const cell = tr.querySelector("[data-link-status]");
      if (!cell) return;
      if (state) cell.dataset.state = state;
      else delete cell.dataset.state;
      cell.textContent = state ? LINK_LABELS[state] : "";
    });
    const box = document.getElementById("link-check");
    if (!box) return;
    const unique = new Set([...document.querySelectorAll("[data-import-row][data-preview-src]")].map((tr) => tr.dataset.previewSrc));
    const states = [...links.keys()].map((l) => linkResults.get(l));
    const broken = states.filter((s) => s === "broken").length;
    const checking = states.filter((s) => s === "checking").length;
    const done = states.filter((s) => s === "ok" || s === "broken").length;
    box.hidden = unique.size === 0;
    document.getElementById("link-check-status").textContent =
      `Links: ${unique.size} unique (${links.size} used)` +
      (fullCheck && checking ? ` · checking ${done} of ${links.size}…` : "");
    const setButton = (name, n, text) => {
      box.querySelector(`[data-${name}-sep]`).hidden = !n;
      const btn = box.querySelector(`[data-show-${name}]`);
      btn.hidden = !n;
      btn.textContent = text;
    };
    setButton("broken", broken, `${broken} didn't load`);
    setButton("shared", shared, `${shared} on several rows`);
  }

  let sharedTipSeq = 0;
  /**
   * paintShared marks the rows whose link another ticked row holds: a tint
   * (red wins when the link didn't load) and a warning icon, both added only
   * to those rows, so the rest of a long list carries no markup for it.
   */
  function paintShared(links) {
    const tpl = document.getElementById("shared-link-tip");
    // Group headers keep their place until the filter runs again; only the count follows.
    document.querySelectorAll("[data-shared-head]").forEach((h) => {
      const label = h.querySelector("[data-shared-head-text]");
      const text = sharedHeadText(links.get(h.dataset.previewSrc) || 0, h.dataset.name);
      if (label.textContent !== text) label.textContent = text;
    });
    document.querySelectorAll("[data-import-row][data-preview-src]").forEach((tr) => {
      const src = tr.dataset.previewSrc;
      const n = tr.querySelector("input[type=checkbox]").checked ? links.get(src) || 0 : 0;
      const shared = n > 1;
      const broken = linkResults.get(src) === "broken";
      tr.toggleAttribute("data-shared", shared);
      tr.classList.toggle("bg-destructive/10", broken);
      tr.classList.toggle("bg-amber-500/10", shared && !broken);
      let tip = tr.querySelector("[data-shared-tip]");
      if (!shared) return tip?.remove();
      const status = tr.querySelector("[data-link-status]");
      if (!tip && tpl && status) {
        tip = tpl.content.firstElementChild.cloneNode(true);
        const id = `shared-link-tip-${++sharedTipSeq}`;
        tip.querySelector("[data-slot=tooltip-content]").id = id;
        tip.querySelector("[data-templ-tooltip-trigger]").dataset.templTooltipTrigger = id;
        status.after(tip);
      }
      if (!tip) return;
      const trigger = tip.querySelector("[data-templ-tooltip-trigger]");
      const text = `Same link as ${n - 1} other ${n - 1 === 1 ? "row" : "rows"}`;
      if (trigger.getAttribute("aria-label") !== text) trigger.setAttribute("aria-label", text);
      // An open tooltip's popup lives under <body>, so find it by id.
      const label = document.getElementById(trigger.dataset.templTooltipTrigger)?.querySelector("[data-shared-tip-text]");
      if (label && label.textContent !== text) label.textContent = text;
    });
  }

  /**
   * summarizeImport counts the ticked rows, in total and per category they
   * will go into, next to the import button.
   */
  function summarizeImport() {
    const out = document.getElementById("import-summary");
    if (!out) return;
    const counts = new Map();
    let total = 0;
    document.querySelectorAll("[data-import-row]").forEach((tr) => {
      const box = tr.querySelector("input[type=checkbox]");
      if (box.disabled || !box.checked) return;
      total++;
      counts.set(tr.dataset.category, (counts.get(tr.dataset.category) || 0) + 1);
    });
    const parts = [...counts]
      .sort(([a], [b]) => (a === IMPORT_FILTER_NONE) - (b === IMPORT_FILTER_NONE) || a.localeCompare(b))
      .map(([c, n]) => `${c === IMPORT_FILTER_NONE ? "No category" : c.slice(IMPORT_FILTER_CAT_PREFIX.length)} ${n}`);
    out.textContent =
      `${total} ${total === 1 ? "row" : "rows"} to import` +
      (parts.length ? ": " + parts.join(" · ") : "");
  }

  // Ticking many rows or checking many links fires an update each; repaint
  // the link results and the summary once a frame.
  let summaryQueued = false;
  function queueSummary() {
    if (summaryQueued) return;
    summaryQueued = true;
    requestAnimationFrame(() => {
      summaryQueued = false;
      paintLinkResults();
      summarizeImport();
    });
  }

  ["input", "change"].forEach((type) =>
    document.addEventListener(type, (e) => {
      const bar = e.target.closest && e.target.closest("[data-import-filter]");
      if (bar) {
        editedRows.clear();
        filterImport(bar);
      }
      const row = e.target.closest && e.target.closest("[data-import-row]");
      if (!row) return;
      queueSummary();
      if (e.target.closest("input[type=checkbox], [role=checkbox]")) queueImportSave();
      // After a full check, a newly ticked row's link is checked too.
      const link = row.dataset.previewSrc;
      if (fullCheck && link && row.querySelector("input[type=checkbox]").checked) queueChecks([link]);
    }),
  );

  // An edited row link posts to the tbody's data-link-url, which answers with
  // the row. The source is the row, so htmx sends its form (the review form,
  // for the ticks); the input itself has no name, or the form owning every
  // row's input would send them all. Per-row markup would weigh on every refresh.
  document.addEventListener("change", (e) => {
    const input = e.target.closest && e.target.closest("[data-import-link]");
    if (!input) return;
    const tr = input.closest("tr");
    editedRows.add(tr.dataset.index);
    // The answered row comes back ticked; the saved ticks must follow.
    htmx
      .ajax("POST", tr.parentElement.dataset.linkUrl, {
        source: tr,
        target: tr,
        swap: "outerHTML",
        values: { [IMPORT_LINK_ROW]: tr.dataset.index, [IMPORT_LINK_FIELD]: input.value },
      })
      .then(queueImportSave);
  });
  // Text typed or pasted while the edit saved would be swapped away: keep the
  // row; the newer text's own change (or its queued request) posts it.
  document.addEventListener("htmx:before:swap", (e) => {
    const { ctx } = e.detail;
    const tr = ctx.target;
    if (!tr?.matches?.("[data-import-row]")) return;
    const sent = ctx.request.body?.get(IMPORT_LINK_FIELD);
    if (tr.querySelector("[data-import-link]")?.value !== sent) e.preventDefault();
  });
  // The first click selects the whole link to paste over; focus() + select() alone
  // loses to the caret the browser places on mouseup, hence preventDefault.
  document.addEventListener("mousedown", (e) => {
    const input = e.target.closest && e.target.closest("[data-import-link]");
    if (!input || document.activeElement === input) return;
    e.preventDefault();
    input.focus();
    input.select();
  });
  // Enter would submit a form; treat it as leaving the field.
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Enter" || !e.target.closest || !e.target.closest("[data-import-link]")) return;
    e.preventDefault();
    e.target.dispatchEvent(new Event("change", { bubbles: true }));
  });

  document.addEventListener("click", (e) => {
    const show = e.target.closest("[data-show]");
    if (show) gsm.showImage(show.dataset.show);
    if (e.target.closest("[data-clear-display]")) gsm.clearDisplay();
    const open = e.target.closest("a[data-open-display]");
    if (open && !e.ctrlKey && !e.metaKey && gsm.openDisplay(open.href)) e.preventDefault();
    // Tick or untick the import rows the filter shows.
    const check = e.target.closest("[data-check-shown]");
    if (check) {
      const want = check.dataset.checkShown;
      document.querySelectorAll("[data-import-row]:not([hidden]) [role=checkbox]:not([data-disabled])").forEach((box) => {
        if (box.getAttribute("aria-checked") !== want) box.click();
      });
    }
    const copy = e.target.closest("[data-copy]");
    if (copy) {
      navigator.clipboard.writeText(copy.dataset.copy).then(() => {
        copy.dataset.copied = "";
        setTimeout(() => delete copy.dataset.copied, 1500);
      });
    }
    if (e.target.closest("[data-check-links]")) checkLinks();
    if (e.target.closest("[data-show-shared]")) pickStatus(IMPORT_STATUS_SHARED);
    if (e.target.closest("[data-show-broken]")) pickStatus(IMPORT_STATUS_BROKEN);
    // A menu item's action has run: close the popover it sits in (no-op outside one).
    const item = e.target.closest("[data-menu-item]");
    if (item) window.templ?.popover?.closeNearest(item);
    // Phones show only active conditions; this shows all of them in place.
    const conds = e.target.closest("[data-conds-toggle]");
    if (conds) {
      const open = conds.closest("[data-conds]").toggleAttribute("data-open");
      conds.setAttribute("aria-expanded", String(open));
    }
  });

  // Hovering an import row previews its image in the one preview pane. A
  // hidden pane (small screens) fetches nothing.
  document.addEventListener("mouseover", (e) => {
    const tr = e.target.closest && e.target.closest("[data-preview-src]");
    const img = document.getElementById("import-preview");
    if (!tr || !img || !img.parentElement.checkVisibility() || img.getAttribute("src") === tr.dataset.previewSrc) return;
    img.src = tr.dataset.previewSrc;
    img.alt = tr.dataset.name;
    img.hidden = false;
    document.querySelector("[data-import-hint]")?.remove();
  });

  // A joining visitor's name goes with each join form and is remembered on
  // this device only.
  const PLAYER_KEY = "gsm-player";
  /**
   * A feedback report says where it was sent from and who sent it, and shows
   * the reporter those values. Filled on open and again on submit (capture
   * runs before htmx reads the form), since the screen may have turned.
   */
  const fillFeedback = (form) => {
    const values = {
      page: location.pathname + location.search,
      viewport: `${innerWidth}×${innerHeight}`,
      dark: document.documentElement.classList.contains("dark"),
      console: JSON.stringify(consoleLog),
    };
    try {
      values.player = localStorage.getItem(PLAYER_KEY) || "";
    } catch (_) {}
    for (const [name, value] of Object.entries(values)) {
      form.elements.namedItem(name).value = value;
      const shown = form.querySelector(`[data-feedback-show="${name}"]`);
      if (shown) shown.textContent = value;
    }
  };
  document.addEventListener("click", (e) => {
    if (e.target.closest("[data-feedback-open]")) document.querySelectorAll("form[data-feedback]").forEach(fillFeedback);
  });
  document.addEventListener(
    "submit",
    (e) => {
      const form = e.target;
      if (!form.matches("form[data-feedback]")) return;
      fillFeedback(form);
      const files = form.elements.namedItem("screenshots");
      if (files.files.length > Number(files.dataset.max)) {
        e.preventDefault();
        e.stopImmediatePropagation();
        showFormError(form, `Pick at most ${files.dataset.max} screenshots.`);
      }
    },
    true,
  );
  /** Picked screenshots show as thumbnails in the picker. */
  const showThumbs = (input) => {
    const box = input.form.querySelector("[data-feedback-thumbs]");
    box.querySelectorAll("img").forEach((img) => URL.revokeObjectURL(img.src));
    box.replaceChildren(
      ...Array.from(input.files, (f) => {
        const img = document.createElement("img");
        img.src = URL.createObjectURL(f);
        img.alt = f.name;
        img.className = "size-10 rounded-md border object-cover";
        return img;
      }),
    );
  };
  document.addEventListener("change", (e) => {
    if (e.target.matches("form[data-feedback] [name=screenshots]")) showThumbs(e.target);
  });
  // A sent report clears what was typed. Not form.reset(): the kind cards
  // keep their own state, and the chosen kind stays for the next report.
  document.addEventListener("htmx:finally:request", (e) => {
    const form = e.detail.ctx.sourceElement;
    if (!e.detail.successful || !form.matches?.("form[data-feedback]")) return;
    form.querySelectorAll("input[type=text], input:not([type]), textarea").forEach((el) => (el.value = ""));
    const files = form.elements.namedItem("screenshots");
    files.value = "";
    showThumbs(files);
  });
  document.addEventListener("DOMContentLoaded", () => {
    // A refused form reloads at the top: bring its error into view.
    document.querySelector("[data-error-for]")?.scrollIntoView({ block: "center" });
    const input = document.getElementById("player-name");
    if (!input) return;
    try {
      input.value = localStorage.getItem(PLAYER_KEY) || "";
    } catch (_) {}
  });
  /** The native bubble fades fast, so an invalid name also stays marked. */
  const markPlayer = (input, invalid) => {
    if (invalid) input.setAttribute("aria-invalid", "true");
    else input.removeAttribute("aria-invalid");
    document.getElementById("player-name-error").hidden = !invalid;
  };
  document.addEventListener("input", (e) => {
    if (e.target.id === "player-name" && e.target.checkValidity()) markPlayer(e.target, false);
  });
  document.addEventListener("submit", (e) => {
    const input = document.getElementById("player-name");
    if (!input || !e.target.matches("form[data-player]")) return;
    if (!input.reportValidity()) {
      markPlayer(input, true);
      input.focus();
      e.preventDefault();
      return;
    }
    const name = input.value.trim();
    e.target.elements.player.value = name;
    try {
      localStorage.setItem(PLAYER_KEY, name);
    } catch (_) {}
  });

  // Forms marked data-busy show their busy indicator (aria-busy) while they
  // submit or while one of their htmx requests runs. A submitting form also
  // disables its submit buttons, so a second click cannot submit twice. A
  // request from inside [data-not-busy] (a side action in the form) is skipped.
  const busyForm = (el) => el && el.closest && !el.closest("[data-not-busy]") && el.closest("form[data-busy]");
  document.addEventListener("submit", (e) => {
    const form = busyForm(e.target);
    if (!form || e.defaultPrevented) return;
    form.setAttribute("aria-busy", "true");
    // Disabled after this tick, so the clicked button still submits its value.
    setTimeout(() => form.querySelectorAll("button[type=submit]").forEach((b) => (b.disabled = true)));
  });
  /** htmx cancels the submit event itself, so its forms are guarded here. */
  const submits = (form) => form.querySelectorAll("button[type=submit]");
  document.addEventListener("htmx:before:request", (e) => {
    const form = busyForm(e.detail.ctx.sourceElement);
    if (!form) return;
    form.setAttribute("aria-busy", "true");
    submits(form).forEach((b) => (b.disabled = true));
  });
  document.addEventListener("htmx:finally:request", (e) => {
    const form = busyForm(e.detail.ctx.sourceElement);
    if (!form) return;
    // hx-sync="this:replace" aborts a request after its successor went busy: that one ends it.
    const signal = e.detail.ctx.request?.signal;
    if (signal?.aborted && signal.reason !== "timeout") return;
    form.removeAttribute("aria-busy");
    submits(form).forEach((b) => (b.disabled = false));
  });
  // htmx 4 has no `successful`: an error status (a 422 is swapped for its
  // message but changed nothing) or a network error must not run handlers that
  // close or reset. Capture runs before hx-on handlers.
  for (const name of ["htmx:after:request", "htmx:finally:request"]) {
    document.addEventListener(
      name,
      (e) => {
        e.detail.successful = e.detail.ctx.response?.status < 400;
      },
      true,
    );
  }
  // Command forms (form[data-command=url], one "cmd" box, an id) empty the box
  // as they send, so the next command can be typed at once, and send in order,
  // one at a time. An empty box sends nothing, so a double Enter cannot apply
  // a command twice. A refused command comes back if the box is still empty.
  let commands = Promise.resolve();
  document.addEventListener(
    "submit",
    (e) => {
      const form = e.target.closest?.("form[data-command]");
      if (!form) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      const box = form.elements[CMD_FIELD];
      const cmd = box.value.trim();
      if (!cmd) return;
      box.value = "";
      box.dispatchEvent(new Event("input", { bubbles: true }));
      /** A live refetch may have replaced the form by the time it is sent. */
      const send = () => {
        const now = document.getElementById(form.id);
        return now && htmx.ajax("POST", now.dataset.command, { source: now, values: { [CMD_FIELD]: cmd }, swap: "none" });
      };
      commands = commands.then(send, send);
    },
    true,
  );
  document.addEventListener("htmx:finally:request", (e) => {
    const { ctx } = e.detail;
    const form = ctx.sourceElement.closest?.("form[data-command]");
    const box = form && document.getElementById(form.id)?.elements[CMD_FIELD];
    if (box && !e.detail.successful && !box.value) box.value = ctx.request.body?.get(CMD_FIELD) ?? "";
  });
  // A form's 422 flash shows inside that form, where the user is looking
  // (the page flash sits behind an open dialog).
  document.addEventListener("htmx:before:request", (e) => {
    e.detail.ctx.sourceElement.closest("form")?.querySelector("[data-form-error]")?.remove();
  });
  document.addEventListener("htmx:before:swap", (e) => {
    const { ctx } = e.detail;
    const form = ctx.sourceElement.closest("form");
    if (ctx.response.status !== 422 || !form) return;
    const flash = new DOMParser().parseFromString(ctx.text, "text/html").querySelector("#flash[hx-swap-oob]");
    if (!flash) return;
    // An error toast keeps its message in an attribute, not in its text.
    showFormError(form, flash.querySelector("[data-templ-title]")?.dataset.templTitle ?? flash.textContent.trim());
    e.preventDefault();
  });
  /** A form with a [data-form-errors] slot shows errors there, else at its end. */
  function showFormError(form, msg) {
    form.querySelector("[data-form-error]")?.remove();
    const p = document.createElement("p");
    p.dataset.formError = "";
    p.setAttribute("role", "alert");
    p.className = "basis-full text-sm text-destructive";
    p.textContent = msg;
    (form.querySelector("[data-form-errors]") || form).append(p);
  }

  // The command palette puts the picked example in the command bar, ready to
  // adjust; "/" jumps to the bar from anywhere but a text field.
  document.addEventListener("command-select", (e) => {
    const root = e.target.closest("[data-command-help]");
    const input = root && document.getElementById(root.dataset.commandHelp);
    if (!input) return;
    input.value = e.target.dataset.example;
    commandHint(input);
    root.querySelector("[data-slot=dialog-close]").click();
    setTimeout(() => input.focus());
  });

  // While a command is typed, the hint under the bar shows the matching
  // forms (from the palette) with the part being typed in bold; Run is off
  // until the first word is a known command.
  // A slot's alternatives: "-n | +n | =n" or "add|remove"; "<a|b>" is one.
  const SLOT_ALT = /<[^>]*>|[^|\s]+/g;
  /** The fixed part an alternative starts with: "+" of "+n", none for "<name>". */
  const altLiteral = (a) => (/^"?</.test(a) ? "" : /^\W?n$/.test(a) ? a.slice(0, -1) : a);
  function commandState(input) {
    const verbs = input.dataset.verbs.split(" ");
    const tokens = input.value.match(/"[^"]*"?|\S+/g) || [];
    const at = /(^|\s)$/.test(input.value) ? tokens.length : tokens.length - 1;
    const verb = (tokens[0] || "").toLowerCase();
    const all = [...document.querySelectorAll("[data-command-help] [data-syntax]")].map((el) => {
      // Spaced alternatives fill one slot, unless they start another form ("use … | restore …").
      const words = [];
      const raw = el.dataset.syntax.split(" ");
      for (let i = 0; i < raw.length; i++) {
        if (raw[i] === "|" && words.length && !verbs.includes(raw[i + 1])) words[words.length - 1] += " | " + raw[++i];
        else words.push(raw[i]);
      }
      const forVerbs = el.dataset.syntax.split(" | ").map((p) => p.split(" ")[0]).filter((w) => verbs.includes(w));
      return { words, forVerbs, desc: el.dataset.desc };
    });
    let found = all.filter((h) => h.forVerbs.some((v) => (at === 0 ? v.startsWith(verb) : v === verb)));
    const second = (tokens[1] || "").toLowerCase();
    // A second word that is a plain choice ("use|restore") narrows the forms.
    if (at >= 1 && second) {
      const narrowed = found.filter((h) => {
        const opts = (h.words[1] || "").split("|");
        if (!opts.every((o) => /^[a-z]+$/.test(o))) return false;
        return opts.some((o) => (at === 1 ? o.startsWith(second) : o === second));
      });
      if (narrowed.length) found = narrowed;
    }
    return { verbs, tokens, at, verb, found };
  }
  const strongText = (text) => Object.assign(document.createElement("strong"), { className: "text-foreground", textContent: text });
  function commandHint(input) {
    const out = document.getElementById("command-hint");
    const { verbs, tokens, at, verb, found } = commandState(input);
    input.form.querySelector("[data-command-run]").disabled = !verbs.includes(verb);
    out.replaceChildren();
    if (!tokens.length) return;
    if (!found.length) {
      out.textContent = "Unknown command. Browse Commands for the list.";
      return;
    }
    const typed = (tokens[at] || "").toLowerCase();
    for (const h of found.slice(0, 5)) {
      const line = document.createElement("div");
      const bold = Math.min(at, h.words.length - 1);
      const code = document.createElement("code");
      h.words.forEach((w, i) => {
        if (i) code.append(" ");
        if (i !== bold) return code.append(w);
        // Bold the alternative being typed ("+n" for "hp +"), else the whole slot.
        const alts = w.match(SLOT_ALT) || [];
        const pick =
          typed &&
          (alts.find((a) => altLiteral(a) && (typed.startsWith(altLiteral(a)) || altLiteral(a).startsWith(typed))) ||
            alts.find((a) => !altLiteral(a)));
        if (!pick) return code.append(strongText(w));
        w.split(/(<[^>]*>|[^|\s]+)/).forEach((p) => code.append(p === pick ? strongText(p) : p));
      });
      line.append(code, " — " + h.desc);
      out.append(line);
    }
  }

  /**
   * Tab completes the word at the end of the bar (or starts the next one),
   * and again cycles through the choices (Shift+Tab back); Ctrl+Space lists
   * them in the hint first.
   * Choices are command words, the syntax's keywords and, for placeholders,
   * names from the server.
   */
  async function commandChoices(input) {
    const { verbs, tokens, at, found } = commandState(input);
    const typed = at < tokens.length ? tokens[at] : "";
    const prefix = typed.replace(/^"/, "").toLowerCase();
    const list = [];
    if (at === 0) list.push(...verbs);
    for (const slot of new Set(at ? found.map((h) => h.words[at]).filter(Boolean) : [])) {
      for (const a of slot.match(SLOT_ALT) || []) {
        if (/^<[a-z]+(\|[a-z]+)+>$/.test(a)) list.push(...a.slice(1, -1).split("|"));
        else if (/^[a-z][a-z-]*$/.test(a) && a !== "n") list.push(a);
        else if (a === "±n") list.push("+", "-");
        else if (/^\Wn$/.test(a)) list.push(altLiteral(a)); // the sign of "-n", "+n", "=n"
        else if (/^"?<[^>]*>"?$/.test(a)) {
          const q = new URLSearchParams({ words: tokens.slice(0, at).join(" "), slot: a, q: prefix });
          const res = await fetch(input.dataset.complete + "?" + q);
          const names = res.ok ? await res.json() : [];
          list.push(...names.map((n) => (a.includes('"') && n.includes(" ") ? `"${n}"` : n)));
        }
      }
    }
    const choices = [...new Set(list)].filter((c) => c.replace(/^"/, "").toLowerCase().startsWith(prefix));
    return { base: input.value.slice(0, input.value.length - typed.length), choices };
  }
  let cycle = null; // { input, base, choices, i, value } while Tab cycles
  function showChoices() {
    const out = document.getElementById("command-hint");
    if (!cycle.choices.length) {
      // Keep the forms in view; the note is a warning, not an error.
      commandHint(cycle.input);
      return out.append(Object.assign(document.createElement("div"), { className: "text-amber-600 dark:text-amber-500", textContent: "No choices here." }));
    }
    out.replaceChildren();
    const line = document.createElement("div");
    // Every command word fits; names and slugs can run long.
    const shown = cycle.base ? 12 : cycle.choices.length;
    cycle.choices.slice(0, shown).forEach((c, i) => {
      if (i) line.append(" ");
      const code = document.createElement("code");
      code.append(i === cycle.i ? strongText(c) : c);
      line.append(code);
    });
    if (cycle.choices.length > shown) line.append(" …");
    out.append(line);
  }
  document.addEventListener("keydown", async (e) => {
    const input = e.target;
    if (input.id !== "command-input") return;
    if (e.key === "Escape" && cycle) {
      cycle = null;
      return commandHint(input);
    }
    const tab = e.key === "Tab" && !e.ctrlKey && !e.altKey && !e.metaKey;
    const list = e.key === " " && e.ctrlKey;
    if (!tab && !list) return;
    if (tab && cycle && cycle.input === input && cycle.value === input.value && cycle.choices.length) {
      e.preventDefault();
      const n = cycle.choices.length;
      cycle.i = e.shiftKey ? (cycle.i - 1 + n) % n : (cycle.i + 1) % n;
      input.value = cycle.value = cycle.base + cycle.choices[cycle.i];
      commandHint(input);
      return showChoices();
    }
    // Tab on an empty bar, and Shift+Tab outside a cycle, still move focus.
    if (tab && (!input.value.trim() || e.shiftKey)) return;
    e.preventDefault();
    const value = input.value;
    const { base, choices } = await commandChoices(input);
    if (input.value !== value) return;
    cycle = { input, base, choices, i: -1, value };
    if (tab && choices.length === 1) {
      cycle = null;
      // A sign waits for its number ("hp -").
      input.value = base + choices[0] + (/^\W$/.test(choices[0]) ? "" : " ");
      return commandHint(input);
    }
    if (tab && choices.length) {
      cycle.i = 0;
      input.value = cycle.value = base + choices[0];
      commandHint(input);
    }
    showChoices();
  });
  document.addEventListener("input", (e) => {
    if (e.target.id !== "command-input") return;
    cycle = null;
    commandHint(e.target);
  });
  document.addEventListener("reset", (e) => {
    const input = e.target.querySelector && e.target.querySelector("#command-input");
    if (input) setTimeout(() => commandHint(input));
  });
  htmx.onLoad((el) => {
    const input = el.querySelector("#command-input");
    if (input) commandHint(input);
  });

  document.addEventListener("keydown", (e) => {
    const input = document.getElementById("command-input");
    if (e.key !== "/" || !input || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.target.closest("input, textarea, select, [contenteditable]")) return;
    e.preventDefault();
    input.focus();
  });

  /**
   * The homebrew editor shows only the chosen kind's fields; hidden fields
   * are disabled so they submit nothing.
   */
  function showKindFields(form) {
    const kind = form.elements.kind?.value;
    form.querySelectorAll("[data-kinds]").forEach((el) => {
      const off = !el.dataset.kinds.split(" ").includes(kind);
      el.hidden = off;
      el.querySelectorAll("input, textarea").forEach((f) => (f.disabled = off));
    });
  }
  document.addEventListener("change", (e) => {
    const form = e.target.closest && e.target.closest("form[data-homebrew]");
    if (form) showKindFields(form);
  });
  htmx.onLoad(() => document.querySelectorAll("form[data-homebrew]").forEach(showKindFields));

  // 5etools books: a "Select all" box (data-check-all, not posted) ticks the
  // books of its section, or of the whole list, and shows mixed when only
  // some are. checkbox.js redraws a box on its change event; the flag keeps
  // those events from coming back here.
  let syncingAll = false;
  const allScope = (root, form) => (root.dataset.checkAll === "section" ? root.closest("section") : form);
  const books = (scope) => [...scope.querySelectorAll("input[type=checkbox][name]")];
  const setBox = (input, checked, mixed) => {
    input.checked = checked;
    input.indeterminate = mixed;
    input.dispatchEvent(new Event("change", { bubbles: true }));
  };
  function syncCheckAll(form) {
    syncingAll = true;
    form.querySelectorAll("[data-check-all]").forEach((root) => {
      const all = books(allScope(root, form));
      const n = all.filter((b) => b.checked).length;
      setBox(root.nextElementSibling, n > 0 && n === all.length, n > 0 && n < all.length);
    });
    syncingAll = false;
  }
  document.addEventListener("change", (e) => {
    const form = e.target.form;
    if (syncingAll || !form?.querySelector("[data-check-all]")) return;
    const root = e.target.previousElementSibling;
    if (root?.matches("[data-check-all]")) {
      syncingAll = true;
      books(allScope(root, form)).forEach((b) => b.checked !== e.target.checked && setBox(b, e.target.checked, false));
      syncingAll = false;
    }
    syncCheckAll(form);
  });
  htmx.onLoad(() => document.querySelectorAll("form:has([data-check-all])").forEach(syncCheckAll));

  /**
   * Campaign sources: the filter box hides the rows (and edition groups) that
   * do not match. The box survives the card's swaps (hx-preserve), so the
   * filter is applied again to each new card.
   */
  function filterSources(box) {
    const q = box.value.trim().toLowerCase();
    const card = box.closest("[data-sources]");
    card.querySelectorAll("[data-source-name]").forEach((li) => (li.hidden = !li.dataset.sourceName.includes(q)));
    card.querySelectorAll("[data-source-group]").forEach((g) => (g.hidden = !g.querySelector("[data-source-name]:not([hidden])")));
  }
  document.addEventListener("input", (e) => e.target.matches?.("[data-source-filter]") && filterSources(e.target));
  htmx.onLoad((root) => root.querySelectorAll?.("[data-source-filter]").forEach(filterSources));

  // Source priority: drag a row from anywhere but its text, which selects for
  // copying; the new order of every key is posted and the answer replaces the card.
  htmx.onLoad((root) => {
    root.querySelectorAll?.("[data-sortable]").forEach((list) => {
      Sortable.create(list, {
        filter: "button, a, input, [data-no-drag]",
        preventOnFilter: false,
        delayOnTouchOnly: true, // touch still scrolls the list
        delay: 150,
        animation: 150,
        multiDrag: true, // click or shift-click selects rows; a drag moves them all
        // An outside click would deselect on pointerup, before the bar's Delete sees the rows; Esc and Clear deselect.
        avoidImplicitDeselect: true,
        onSelect: (e) => selectSourceRow(list, e.item, true),
        onDeselect: (e) => selectSourceRow(list, e.item, false),
        onEnd(e) {
          // A multi-drag leaves oldIndex unreliable; a needless post of the same order is harmless.
          if (e.oldIndex !== e.newIndex || e.oldIndicies.some((o, i) => o.index !== e.newIndicies[i]?.index)) postSourceOrder(list, e.item);
        },
      });
    });
  });
  /** Mirrors the selection into aria-selected and the delete bar (deletable rows only). */
  function selectSourceRow(list, li, on) {
    li.setAttribute("aria-selected", on);
    const bar = list.parentElement.querySelector("[data-source-selection]");
    const n = selectedSourceRows(list).length;
    bar.hidden = n === 0;
    bar.querySelector("[data-source-selected-label]").textContent = `Delete ${n} ${n === 1 ? "source" : "sources"}`;
  }
  const selectedSourceRows = (list) => [...list.querySelectorAll("[data-source-deletable].sortable-selected")];
  /** utils.deselect fires no onDeselect, so the bar is updated here. */
  function clearSourceSelection(list) {
    list.querySelectorAll(".sortable-selected").forEach((li) => {
      Sortable.utils.deselect(li);
      selectSourceRow(list, li, false);
    });
  }
  // Sortable keeps selected rows in a global list: drop them before a swap
  // detaches them, or the next multi-drag would carry the old rows along.
  document.addEventListener("htmx:before:swap", (e) => {
    if (e.defaultPrevented) return;
    for (const { target } of e.detail.tasks) target?.querySelectorAll?.("[data-sortable]").forEach(clearSourceSelection);
  });
  document.addEventListener("click", (e) => {
    const clear = e.target.closest?.("[data-source-clear]");
    if (clear) return clearSourceSelection(clear.parentElement.parentElement.querySelector("[data-sortable]"));
    const btn = e.target.closest?.("[data-source-delete-selected]");
    if (!btn) return;
    const list = btn.parentElement.parentElement.querySelector("[data-sortable]");
    const rows = selectedSourceRows(list);
    if (!rows.length) return;
    if (!confirm(`Delete ${rows.length} ${rows.length === 1 ? "source" : "sources"} and all their entries?`)) return;
    rememberSourceRow(rows[0]);
    htmx.ajax("POST", btn.dataset.sourceDeleteSelected, { target: list.dataset.sortTarget, swap: "outerHTML", values: { key: rows.map((li) => li.dataset.sourceKey) } });
  });
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Escape" || e.target.closest?.("input, textarea, [role=combobox]")) return;
    document.querySelectorAll("[data-sortable]").forEach(clearSourceSelection);
  });
  function postSourceOrder(list, moved) {
    rememberSourceRow(moved);
    const key = [...list.querySelectorAll("[data-source-key]")].map((li) => li.dataset.sourceKey);
    htmx.ajax("POST", list.dataset.sortable, { target: list.dataset.sortTarget, swap: "outerHTML", values: { key } });
  }

  // Enter in a row's position box moves it to that place among the numbered
  // rows (homebrew is 0 and not counted), clamped, and posts like a drag.
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Enter" || !e.target.matches?.("[data-source-position]")) return;
    e.preventDefault();
    const li = e.target.closest("li");
    const list = li.parentElement;
    const others = [...list.children].filter((r) => r !== li && !r.hasAttribute("data-source-homebrew"));
    const typed = parseInt(e.target.value, 10);
    const at = Math.min(Math.max(typed, 1), others.length + 1);
    // Its numbered place now: the numbered rows above it, plus one.
    const now = others.filter((r) => r.compareDocumentPosition(li) & Node.DOCUMENT_POSITION_FOLLOWING).length + 1;
    // Nothing to do (no number, or the same place): show its place again, so
    // a homebrew row between them never gets jumped over.
    if (Number.isNaN(typed) || at === now) {
      e.target.value = e.target.defaultValue;
      return;
    }
    if (at <= others.length) others[at - 1].before(li);
    else others.at(-1)?.after(li);
    postSourceOrder(list, li);
    sourceRow.focus = true; // the swap replaces this box: focus its new copy
  });

  // "Go to source" scrolls the chosen row into view and flashes it; the list stays whole.
  document.addEventListener("change", (e) => {
    if (!e.target.closest?.("[data-source-goto]") || !e.target.value) return;
    const list = document.querySelector("[data-sortable]");
    const row = list && [...list.children].find((li) => li.dataset.sourceKey === e.target.value);
    if (!row) return;
    centerRow(list, row, true);
    row.dataset.flash = "";
    setTimeout(() => delete row.dataset.flash, 1500);
  });

  // The answer replaces the card, which would start the list at its top: it
  // comes back to the row moved, or after a delete to the row now in its
  // place (the last one when it was last). By position, not scroll offset.
  let sourceRow = null;
  function rememberSourceRow(li) {
    sourceRow = { key: li.dataset.sourceKey, index: [...li.parentElement.children].indexOf(li) };
  }
  document.addEventListener("htmx:before:request", (e) => {
    const li = e.detail.ctx.sourceElement.closest?.("[data-sortable] > li");
    if (li) rememberSourceRow(li);
  });
  document.addEventListener("htmx:finally:request", (e) => {
    if (!e.detail.successful) sourceRow = null; // a refusal swaps nothing
  });
  // A live refetch of the card (after every change, the GM's own too) would
  // drop the focus from a position box: focus the same row's new box.
  document.addEventListener("htmx:before:swap", (e) => {
    const box = document.activeElement;
    if (!box?.matches("[data-source-position]") || !e.detail.tasks.some((t) => t.target?.contains(box))) return;
    const key = box.closest("li").dataset.sourceKey;
    queueMicrotask(() => {
      const row = [...(document.querySelector("[data-sortable]")?.children ?? [])].find((li) => li.dataset.sourceKey === key);
      row?.querySelector("[data-source-position]")?.focus();
    });
  });
  document.addEventListener("htmx:after:swap", (e) => {
    if (e.detail.ctx.response?.status >= 400) return; // only the error toast swapped in; the list did not change
    const list = sourceRow && document.querySelector("[data-sortable]");
    if (!list) return;
    const rows = [...list.children];
    const row = rows.find((li) => li.dataset.sourceKey === sourceRow.key) ?? rows[Math.min(sourceRow.index, rows.length - 1)];
    const focus = sourceRow.focus;
    sourceRow = null;
    if (!row) return;
    centerRow(list, row, false);
    if (focus) row.querySelector("[data-source-position]")?.focus();
  });

  // The creation wizard's ability scores show their point-buy cost (27
  // points for scores 8 to 15), or why they are not a point buy.
  const POINT_COSTS = { 8: 0, 9: 1, 10: 2, 11: 3, 12: 4, 13: 5, 14: 7, 15: 9 };
  function pointCost(form) {
    const out = form.querySelector("[data-point-cost]");
    if (!out) return;
    let total = 0;
    for (const f of form.querySelectorAll("input[type=number]")) {
      const cost = POINT_COSTS[f.value];
      if (cost === undefined) {
        out.textContent = "Not a point buy (scores outside 8–15).";
        return;
      }
      total += cost;
    }
    out.textContent = `Point buy: ${total} of 27 points` + (total > 27 ? " (too many)" : "");
  }
  document.addEventListener("input", (e) => {
    const form = e.target.closest && e.target.closest("form[data-point-buy]");
    if (form) pointCost(form);
  });
  htmx.onLoad(() => document.querySelectorAll("form[data-point-buy]").forEach(pointCost));

  // A page restored by Back must not stay busy.
  window.addEventListener("pageshow", () => {
    document.querySelectorAll("form[data-busy]").forEach((f) => {
      f.removeAttribute("aria-busy");
      f.querySelectorAll("button[type=submit]").forEach((b) => (b.disabled = false));
    });
  });

  htmx.onLoad((el) => {
    syncDisplay();
    // A lone row is an edit's answer: shown even if the filter changed meanwhile.
    if (el.matches?.("[data-import-row]")) editedRows.add(el.dataset.index);
    // Refreshed import rows keep the filter the GM had set; the shared-link
    // filter reads what paintShared marks, so it runs first.
    paintShared(tickedLinks());
    filterImport(document.querySelector("[data-import-filter]"));
    queueSummary();
    // A row whose link was just edited is checked on its own.
    const link = el.matches && el.matches("[data-import-row][data-preview-src]") && el.dataset.previewSrc;
    if (link) queueChecks([link]);
  });

  // Switches marked data-remember keep their last setting in this browser,
  // also across the live refetches that render them afresh.
  htmx.onLoad((el) =>
    el.querySelectorAll("[data-remember]").forEach((sw) => {
      let on = null;
      try {
        on = localStorage.getItem("gsm-" + sw.dataset.remember);
      } catch (_) {}
      if (on !== null && String(sw.getAttribute("aria-checked") === "true") !== on) sw.click();
    }),
  );
  document.addEventListener("switch-change", (e) => {
    const key = e.target.dataset && e.target.dataset.remember;
    if (!key) return;
    try {
      localStorage.setItem("gsm-" + key, String(e.detail.checked));
    } catch (_) {}
  });

  /** Times arrive in UTC; show them in this browser's timezone and locale. */
  const localTime = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });
  const localDate = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short" });
  const relTime = new Intl.RelativeTimeFormat(undefined, { numeric: "auto" });
  /** Seconds in each unit "ago" may use, largest first. */
  const units = [["year", 31536000], ["month", 2592000], ["day", 86400], ["hour", 3600], ["minute", 60]];
  /** A <time data-ago> reads "10 days ago", the full date on hover. */
  const localize = (t) => {
    const at = new Date(t.dateTime);
    if ("date" in t.dataset) {
      t.textContent = localDate.format(at); // "24 Nov"
      t.title = localTime.format(at);
      return;
    }
    if (!("ago" in t.dataset)) {
      t.textContent = localTime.format(at);
      return;
    }
    const s = (at - Date.now()) / 1000;
    const [unit, size] = units.find(([, n]) => Math.abs(s) >= n) || units.at(-1);
    t.textContent = relTime.format(Math.trunc(s / size), unit); // rounding up would say "24 hours ago"
    t.title = localTime.format(at);
  };
  htmx.onLoad((el) => el.querySelectorAll("time[datetime]").forEach(localize));
  setInterval(() => document.querySelectorAll("time[data-ago]").forEach(localize), 60000); // "ago" moves on

  // On every (re)connect, tell the hub where this page is and which live
  // views it shows, so it can send what was missed, or ask for a reload
  // after a restart.
  document.addEventListener("htmx:ws:after:connection", (e) => {
    gsm.socket = e.detail.connection.socket;
    const st = document.getElementById("ws-state");
    gsm.send({ type: MSG.hello, epoch: st.dataset.epoch, seq: Number(st.dataset.seq), watch: gsm.watching() });
    document.body.classList.remove("ws-down");
    document.dispatchEvent(new CustomEvent("gsm:wsopen"));
  });

  document.addEventListener("htmx:ws:close", () => {
    gsm.socket = null;
    document.body.classList.add("ws-down");
  });

  // The hub only sends JSON: live view patches, a reload (after a kick or
  // when catch-up is impossible), and note collaboration for the editors.
  document.addEventListener("htmx:ws:before:message:incoming", (e) => {
    e.preventDefault();
    const m = JSON.parse(e.detail.message.data);
    if (m.type === MSG.patch) gsm.applyPatch(m);
    else if (m.type === MSG.reload) window.location.reload();
    else if (m.type === MSG.gone) {
      // The join request ended while the phone slept: stop the spinner, offer a new one.
      document.querySelector("[data-pending-waiting]")?.setAttribute("hidden", "");
      document.querySelector("[data-pending-gone]")?.removeAttribute("hidden");
    } else document.dispatchEvent(new CustomEvent("gsm:json", { detail: m }));
  });

  // A link-or-upload choice submits only the active tab's input, so a file
  // picked in a tab the GM left does not win over the link.
  document.addEventListener(
    "formdata",
    (e) => e.target.querySelectorAll('[data-source-field] [data-slot="tabs-content"][data-hidden] [name]').forEach((el) => e.formData.delete(el.name)),
    true,
  );

  // The image editor previews the active tab's link or file before it is
  // saved, falling back to the saved image.
  let previewObjectURL;
  function syncImagePreview() {
    const img = document.querySelector("[data-image-preview]");
    const panel = document.querySelector('[data-source-field] [data-slot="tabs-content"]:not([data-hidden])');
    if (!img || !panel) return;
    if (previewObjectURL) URL.revokeObjectURL(previewObjectURL);
    previewObjectURL = null;
    const file = panel.querySelector("input[type=file]")?.files[0];
    const link = panel.querySelector("input[type=url]");
    let src = img.dataset.imagePreview;
    if (file) src = previewObjectURL = URL.createObjectURL(file);
    else if (link?.value && link.checkValidity()) src = link.value;
    if (src) img.src = src;
    img.hidden = !src;
    document.querySelector("[data-image-preview-empty]").hidden = !!src;
  }
  ["input", "change"].forEach((type) =>
    document.addEventListener(type, (e) => {
      if (e.target.closest?.("[data-source-field]")) syncImagePreview();
    }),
  );
  // On window, so tabs.js has switched the panel first.
  window.addEventListener("click", (e) => {
    if (e.target.closest?.('[data-source-field] [data-slot="tabs-trigger"]')) syncImagePreview();
  });

  // The GM's turn buttons bring the combatant whose turn it now is to the
  // middle of the list (its own scroll box), without moving the page.
  // The turn arrives later, over the websocket or a refetch, so a press
  // watches for the row marked active (data-active) to change, for a few
  // seconds at most.
  const activeRow = () => document.querySelector('li[data-active="true"]');
  let turnWatch = null;
  document.addEventListener("click", (e) => {
    if (!e.target.closest?.("[data-turn-button]")) return;
    turnWatch?.disconnect();
    const from = activeRow();
    const watch = (turnWatch = new MutationObserver(() => {
      const row = activeRow();
      if (!row || row === from) return;
      watch.disconnect();
      const list = row.closest("[data-keep-scroll]");
      if (list) centerRow(list, row, true);
    }));
    watch.observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ["data-active"] });
    setTimeout(() => watch.disconnect(), 3000);
  });

  /**
   * centerRow scrolls list (its own scroll box) so row sits in its middle,
   * without moving the page.
   */
  function centerRow(list, row, smooth) {
    const r = row.getBoundingClientRect();
    const box = list.getBoundingClientRect();
    const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
    // The browser clamps at the ends, so the first and last rows sit as near the middle as they can.
    const top = list.scrollTop + r.top - box.top - list.clientTop - (list.clientHeight - r.height) / 2;
    list.scrollTo({ top, behavior: smooth && !reduce ? "smooth" : "auto" });
  }

  // Page tabs (data-url-param, one group per page) keep their value in the
  // address, so a link shares the view. Each tab keeps its own query: Browse's
  // search does not follow the GM to Homebrew, and comes back with Browse.
  // Replaced, not pushed: Back still leaves the page.
  const tabQueries = new WeakMap(); // tab root -> {tab value: query string}
  document.addEventListener("tabs-value-change", (e) => {
    const root = e.target;
    const param = root.dataset?.urlParam;
    if (!param) return;
    const saved = tabQueries.get(root) ?? {};
    tabQueries.set(root, saved);
    const url = new URL(location.href);
    url.searchParams.delete(param);
    // Fired before tabs.js switches, so the active trigger is the tab being left.
    const left = root.querySelector('[data-slot="tabs-trigger"][data-active]')?.dataset.templValue;
    if (left) saved[left] = url.search;
    url.search = saved[e.detail.value] ?? "";
    url.searchParams.set(param, e.detail.value);
    history.replaceState(history.state, "", url);
  });

  // tabSearch is the query of the page tab holding el: the address's while
  // that tab is open, else the one it kept (live.js reloads hidden tabs).
  // The panel is the root's own, so el may sit in an inner tab set.
  gsm.tabSearch = (el) => {
    const root = el.closest("[data-url-param]");
    const panel = [...(root?.querySelectorAll(':scope > [data-slot="tabs-content"]') ?? [])].find((p) => p.contains(el));
    const open = root?.querySelector('[data-slot="tabs-trigger"][data-active]')?.dataset.templValue;
    if (!panel || panel.dataset.templValue === open) return location.search;
    return tabQueries.get(root)?.[panel.dataset.templValue] ?? "";
  };

  // Ctrl/Cmd-click on a filter chip adds or removes its value. htmx ignores a
  // modified click on a boosted link (the browser would open a new tab), so
  // point the link at its toggle address and replay a plain click for htmx,
  // which reads the href as the click happens; then restore the plain link.
  document.addEventListener("click", (e) => {
    if (!(e.ctrlKey || e.metaKey)) return;
    const a = e.target.closest?.("a[data-toggle-href]");
    if (!a) return;
    e.preventDefault();
    const href = a.getAttribute("href");
    a.setAttribute("href", a.dataset.toggleHref);
    a.click();
    a.setAttribute("href", href);
  });

  // The filter sheet's side is server-side only; set it in the capture phase,
  // before the sheet's own click handler opens it: left on wide screens, else bottom.
  document.addEventListener(
    "click",
    (e) => {
      const b = e.target.closest?.("[data-filters-open]");
      const sheet = b && document.getElementById(b.dataset.filtersOpen);
      if (sheet) sheet.dataset.side = matchMedia("(min-width: 48rem)").matches ? "left" : "bottom";
    },
    true,
  );

  // The campaign switcher (compendium, files) opens the page as the address
  // shows it now: the search and tabs update the address without a reload.
  // Only the compendium has pages under its base.
  for (const type of ["click", "auxclick", "contextmenu"]) {
    document.addEventListener(type, (e) => {
      const a = e.target.closest?.("a[data-switch-base]");
      if (!a) return;
      const path = location.pathname;
      const i = path.indexOf(ROUTES.compendium);
      const rest = i < 0 ? "" : path.slice(i + ROUTES.compendium.length);
      a.href = a.dataset.switchBase + rest + location.search;
    });
  }

  // Create-as-you-type comboboxes (image category, NPC field keys) take new
  // names: a create button shows while the text names no item and adds it as
  // an item, which it selects. Closing the list reverts the text to the
  // selection, so a name must become an item.
  const createButton = (input) => document.querySelector(`[data-combobox-create="${input.id}"]`);
  /** The item named name (any case), if the list has one. */
  function createItem(btn, name) {
    const items = btn.parentElement.querySelectorAll('[data-slot="combobox-item"]');
    return [...items].find((i) => i.getAttribute("data-templ-value").toLowerCase() === name.toLowerCase());
  }
  function syncCreate(input) {
    const btn = createButton(input);
    if (!btn) return;
    const name = input.value.trim();
    btn.hidden = name === "" || !!createItem(btn, name);
    btn.querySelector("span").textContent = `Create “${name}”`;
  }
  /**
   * pickCreate selects the item named by the input's text, creating it
   * first if it is new.
   */
  function pickCreate(input) {
    const btn = createButton(input);
    const name = input.value.trim();
    if (!btn || name === "") return;
    let item = createItem(btn, name);
    if (!item) {
      const tpl = btn.parentElement.querySelector("template[data-combobox-create-item]");
      item = tpl.content.firstElementChild.cloneNode(true);
      item.id = `${input.id}-new-${tpl.parentElement.children.length}`;
      item.setAttribute("data-templ-value", name);
      item.setAttribute("data-templ-label", name);
      item.prepend(name);
      tpl.before(item);
    }
    btn.hidden = true;
    item.click();
  }
  ["input", "focusin"].forEach((type) =>
    document.addEventListener(type, (e) => {
      if (e.target.matches?.("[data-combobox-create-input]")) syncCreate(e.target);
    }),
  );
  document.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-combobox-create]");
    if (btn) pickCreate(document.getElementById(btn.dataset.comboboxCreate));
  });
  // Closing the list (a click on Add, Tab away) would revert typed text that
  // names no selection; take it as the name to create instead.
  let creating = false;
  document.addEventListener("combobox-open-change", (e) => {
    if (e.detail.open || creating) return;
    const sel = "[data-combobox-create-input]";
    const input = e.target.matches?.(sel) ? e.target : e.target.querySelector?.(sel);
    const btn = input && createButton(input);
    const name = input?.value.trim();
    if (!btn || !name || createItem(btn, name)?.hasAttribute("data-selected")) return;
    creating = true;
    try {
      pickCreate(input); // selects the item, which closes the list itself
    } finally {
      creating = false;
    }
    e.preventDefault();
  });
  // The list opens as soon as the input has focus, not only on a click.
  document.addEventListener("focusin", (e) => {
    if (e.target.matches?.("[data-combobox-create-input]")) {
      e.target.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, button: 0 }));
    }
  });
  // Item pickers load their options as the text is typed; once they arrive,
  // filter them against the text and update the create button.
  document.addEventListener("htmx:after:swap", (e) => {
    const list = e.detail.ctx.target;
    if (list.matches?.('[data-slot="combobox-list"]')) {
      document.querySelector(`[hx-target="#${CSS.escape(list.id)}"]`)?.dispatchEvent(new Event("input", { bubbles: true }));
    }
  });

  // Feature picker: picking a compendium feature (mouse or Enter, which
  // selects without a click) reloads the builder form filled in from it.
  // The open list is portaled out of the picker, so its items are looked up
  // in the document.
  document.addEventListener("change", (e) => {
    const picker = e.target.closest?.("[data-builder-pick]");
    if (!picker || e.target.getAttribute("aria-hidden") !== "true") return;
    const url = document.querySelector("[data-builder-load][data-selected]")?.dataset.builderLoad;
    if (url) htmx.ajax("GET", url, { target: "#builder", swap: "innerHTML" });
  });

  // Choices: an option's own choices (a feat's spells) show while it is
  // picked, as a checked radio or a select's value. A spell a picked lineage
  // already teaches (data-hide-for, JSON rules) is hidden and not posted.
  const isPicked = (form, rule) => {
    const i = rule.indexOf("=");
    const inputs = form.querySelectorAll(`[name="${CSS.escape(rule.slice(0, i))}"]`);
    return [...inputs].find((x) => !/^(radio|checkbox)$/.test(x.type) || x.checked)?.value === rule.slice(i + 1);
  };
  document.addEventListener("change", (e) => {
    const form = e.target.form;
    form?.querySelectorAll("[data-show-for]").forEach((el) => {
      el.hidden = !isPicked(form, el.dataset.showFor);
    });
    form?.querySelectorAll("[data-hide-for]").forEach((el) => {
      const hide = JSON.parse(el.dataset.hideFor).some((rule) => isPicked(form, rule));
      el.hidden = hide;
      el.querySelector("input[type=checkbox]").disabled = hide;
    });
  });

  // Capped checkbox groups (data-max-checked): at the limit the unticked
  // boxes grey out through the checkbox root's aria-disabled, apart from the
  // hidden input's disabled that data-hide-for owns. Known (unnamed) and
  // taught (disabled) boxes don't count. #<id>-count shows the live count.
  // Registered after data-hide-for, so it counts what that just hid.
  const capChecked = (group) => {
    const boxes = [...group.querySelectorAll("input[type=checkbox][name]")];
    const n = boxes.filter((b) => b.checked && !b.disabled).length;
    const full = n >= Number(group.dataset.maxChecked);
    boxes.forEach((b) => {
      const root = b.previousElementSibling;
      const off = full && !b.checked;
      root.toggleAttribute("data-disabled", off);
      if (off) root.setAttribute("aria-disabled", "true");
      else root.removeAttribute("aria-disabled");
    });
    const count = group.id && document.getElementById(`${group.id}-count`);
    if (count) count.textContent = n;
  };
  document.addEventListener("change", (e) => e.target.form?.querySelectorAll("[data-max-checked]").forEach(capChecked));
  htmx.onLoad(() => document.querySelectorAll("[data-max-checked]").forEach(capChecked));

  /**
   * The [[ picker of notes, NPCs and images to link: TipTap suggestion
   * render hooks for the editors in notes and NPC fields (wikilink.js).
   */
  function suggestionMenu() {
    let el = null;
    let items = [];
    let index = 0;
    let command = null;

    const draw = () => {
      el.replaceChildren();
      if (!items.length) {
        const empty = document.createElement("div");
        empty.className = "px-2 py-1 text-sm text-muted-foreground";
        empty.textContent = "No matches";
        el.append(empty);
      }
      items.forEach((it, i) => {
        const b = document.createElement("button");
        b.type = "button";
        b.className = "block w-full rounded px-2 py-1 text-left text-sm" + (i === index ? " bg-accent" : "");
        b.className += " flex items-center justify-between gap-2";
        const name = document.createElement("span");
        name.className = "truncate";
        name.textContent = it.label;
        const kind = document.createElement("span");
        kind.className = "shrink-0 rounded border px-1 text-xs text-muted-foreground";
        kind.textContent = it.kind;
        b.append(name, kind);
        b.addEventListener("mousedown", (e) => {
          e.preventDefault();
          command(it);
        });
        el.append(b);
      });
    };
    const place = (rect) => {
      if (!rect || !el) return;
      el.style.left = `${rect.left + window.scrollX}px`;
      el.style.top = `${rect.bottom + window.scrollY + 4}px`;
    };
    const update = (p) => {
      items = p.items;
      command = p.command;
      index = 0;
      draw();
      place(p.clientRect && p.clientRect());
    };

    return {
      onStart: (p) => {
        el = document.createElement("div");
        el.className = "absolute z-50 w-64 rounded-md border bg-popover p-1 text-popover-foreground shadow";
        document.body.append(el);
        update(p);
      },
      onUpdate: update,
      onKeyDown: ({ event }) => {
        const n = Math.max(items.length, 1);
        if (event.key === "ArrowDown") index = (index + 1) % n;
        else if (event.key === "ArrowUp") index = (index - 1 + n) % n;
        else if (event.key === "Enter") {
          if (items[index]) command(items[index]);
          return true;
        } else if (event.key === "Escape") {
          el?.remove();
          el = null;
          return true;
        } else return false;
        draw();
        return true;
      },
      onExit: () => {
        el?.remove();
        el = null;
      },
    };
  }
  gsm.suggestionMenu = suggestionMenu;

  document.addEventListener("keydown", (e) => {
    // Runs before combobox.js, which picks a highlighted item on Enter;
    // without one, Enter picks the typed name instead of submitting the form.
    if (e.key === "Enter" && e.target.matches?.("[data-combobox-create-input]") && !document.querySelector('[data-slot="combobox-item"][data-highlighted]')) {
      e.preventDefault();
      pickCreate(e.target);
    }
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      gsm.openSwitcher();
    }
  });
})();
