# internal/web/core

`App` (the dependencies and the websocket hub every handler shares) and the request/response plumbing around it: who is asking, answering errors, rendering, publishing topics. No game feature and no game system: nothing here imports `dnd5e`, and handlers do not live here. A helper goes here only if every handler package needs it; otherwise it stays beside its handlers. `web.App` embeds `*core.App` and sets `GMLayout` for the parts of the page frame only the GM sees.
