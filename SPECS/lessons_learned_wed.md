# Lessons Learned — Virtual Date Copilot (Wed Development Session)

> Captured as a single source of truth from the full-stack build session: scaffold → DB → engine → HTMX UI → reveal.js product deck.

---

## 1. PocketBase Architecture & Hooks

| Lesson | Detail |
|---|---|
| **Single `OnServe().BindFunc()` is the entry point** | PocketBase v0.39+ uses **one** hook — no more per-route `BindFunc`/`Bind`. Register all middleware + routes inside this single function, then `return e.Next()`. |
| **Hook registration order matters** | `auth.LoadAuthFromCookie()` (Priority -5) must run **after** `auth.EnsureGuestAuth()` (Priority -6) so the cookie exists before the loader tries to resolve it. |
| **No `OnRecordCreate` needed for auto-guest** | The guest user is created inside the `EnsureGuestAuth` hook itself (not a DB trigger), keeping the entire auth flow in one middleware pass. |
| **`e.HTML()` for template output** | Don't use `e.JSON()` or manual `Write()` — `e.HTML(http.StatusOK, htmlContent)` correctly sets `Content-Type: text/html` and integrates with PocketBase's error handling. |
| **`e.Request.PathValue("id")` for path params** | In PocketBase v0.39+, extract URL params via `e.Request.PathValue()` — NOT `chi.URLParam` or manual regex parsing. |

---

## 2. Database Collections & Schema

| Lesson | Detail |
|---|---|
| **Never recreate system collections** | The `users` collection exists by default. Instead of `NewAuthCollection("users")`. fetch it with `FindCollectionByNameOrId("users")` and add fields additively via `AddField()`. |
| **Idempotent bootstrap pattern** | Always check `FindCollectionByNameOrId()` first. If it returns an error, the collection doesn't exist — create it with `NewBaseCollection()`, add fields, and `Save()`. If it succeeds, the collection is already bootstrapped. |
| **`config_json` field for persona baselines** | Storing persona-specific emotional baselines as JSON in a `config_json` field allows `CompileDatePrompt()` to initialize `SessionState` from the persona archetype rather than hardcoding defaults. |
| **`core.NewRecord(collection)` pattern** | Creating new records: fetch the collection, instantiate via `core.NewRecord(col)`, then `Set()` each field individually before calling `e.App.Save(record)`. |
| **Record relations in PocketBase** | Use `Set("field_name", record.Id)` for relation fields. PocketBase handles the FK internally. |
| **Filter syntax for relational queries** | `FindRecordsByFilter("messages", fmt.Sprintf("session='%s'", sessionID), ...)` is the idiomatic way to query by relation ID. |
| **`state_after_json` on every message** | Snapshots the state after each exchange. Enables rollback/replay and auditability without additional query complexity. |

---

## 3. Engine & PocketFlowGo

| Lesson | Detail |
|---|---|
| **`pf.NewFuncNodeFull(prep, exec, post)` is required** | PocketFlowGo's 4-node pipeline (judge → stateMutator → generator → persist) requires the full prep/exec/post signature — not the simplified `FuncNode` variants. Each node must return `(flow.FlowResult, error)` from `Exec` and an `action` string from `Post` to drive `.Then()` chaining. |
| **Typed struct passing** | Flow data is passed via `map[string]any` with typed keys like `"session_state"` and `"persona_config"`. Cast on receipt, never assume types. |
| **Error propagation in flows** | When a node fails, use `flow.ActionError` as the return action from `Post()` and bind an error handler node via `.On("error").Then(errorNode)`. |
| **`RunDateTurn()` as entry point** | All 4 nodes share this single orchestrator function, which creates the `flow.Flow{}` and calls `.Run(startNode, initialData)`. |
| **LLM call timeout = 300s** | LM Studio with local quantized models can take 5-20s per call; set `http.Client.Timeout` to 300s to avoid premature cutoff. |
| **Strip markdown fences from LLM output** | Local LLMs often wrap output in ```text blocks. `CompileDatePrompt()` handles stripping, and the handler double-checks with `strings.Trim`. |
| **Judgment node calls LLM too** | The "Chemistry Judge" is a lightweight LLM prompt that evaluates user tone and returns a structured `ChemistryDelta` — same HTTP client as the generator node, different prompt. |

---

## 4. Prompt Engineering

| Lesson | Detail |
|---|---|
| **Persona state as emotional 0-10 scale** | `SessionState` tracks Warmth, Trust, Flirtation, Irritation on a 0-10 scale. The system prompt includes these values so the LLM adjusts tone dynamically (e.g., Irritation ≥7 → "sharp" alert flag). |
| **Active Mood = derived from numeric scores** | `compileChemistryPrompt()` translates numeric scores into a human-readable `ActiveMood` string ("Casually Curious", "Playfully Flirty", etc.) for the LLM to reference. |
| **Voice directive from `config_json`** | Each persona has a `VoiceDirective` field in config (e.g., "sarcastic wit with a soft underbelly") — `CompileDatePrompt()` weaves this into the system prompt. |
| **Style rule enforcement** | System prompt enforces: no more than 3 sentences per response, must reference at least one sensory detail, must advance the date scenario. |
| **Persona knowledge is baked into prompt** | Facts like "Luna studied linguistics, works in book publishing" are appended as explicit context lines — no RAG or external vector DB needed for V1. |

---

## 5. HTMX & Frontend

| Lesson | Detail |
|---|---|
| **`HX-Request` header check** | `HandleSendMessage()` checks `e.Request.Header.Get("HX-Request") == "true"` — if yes, render the partial (`renderPartial`); if no, redirect to session page. This enables both browser navigation and HTMX swaps from the same endpoint. |
| **OOB swaps for HUD + thought bubble** | The `message_pair.tmpl` partial returns both the chat message DOM and two `hx-swap-oob="outerHTML"` divs (`#chemistry-hud` and `#thought-monologue`) — all updated atomically in one response. |
| **Form `hx-target` + `hx-swap`** | The message form targets `#chat-messages` with `hx-swap="afterend"` — new messages append without disrupting scroll position or existing DOM. |
| **Auto-scroll not needed** | Since the response replaces inner content and the chat container is `overflow-y-auto`, scrolling just works. No custom JS required. |
| **DaisyUI v5 CDN order is strict** | Must load in exact order: (1) `daisyui@5` `<link>`, (2) Tailwind CSS v4 via `<script>`, (3) `themes.css`. Reverse order breaks theme application. |
| **`html/template` over Pongo2** | Using Go's stdlib `html/template` with `ParseFiles(layout, page)` + `ExecuteTemplate(&sb, "base.tmpl", data)`. Pongo2/Jinja-style templates are not used — Go templates are first-class in PocketBase ecosystem. |
| **`renderPartial()` extracts template by filename** | `filepath.Base(partialName)` gives the template name (e.g., `message_pair.tmpl`), and `ExecuteTemplate(&sb, base, data)` executes just that partial for HTMX responses. |
| **Form submission auto-handles loading state** | No custom JS for request throttling — HTMX's built-in `disabled` attribute on submit buttons handles it. |
| **`<progress>` element for HUD bars** | Using native `<progress class="progress progress-success" value="5" max="10">` — simple, accessible, DaisyUI-styled. No Chart.js or canvas needed. |

---

## 6. Auth & Sessions

| Lesson | Detail |
|---|---|
| **Auto-guest: create-if-missing pattern** | `EnsureGuestAuth()` calls `FindAuthRecordByEmail("guest@local.test")`; if `ErrNotFound`, creates a new auth record via `NewRecord(app.FindCollectionByNameOrId("users"))`, sets email+password hash (random), and saves. |
| **Token-based auth, not session-based** | PocketBase uses JWT-style auth tokens. `record.NewAuthToken()` generates a 24-hour token; stored in HTTP-only cookie with `MaxAge: 604800` (7 days). |
| **`SameSite=Lax` on cookies** | Prevents CSRF from external sites but allows the HTMX iframe demo and local dev flow. `http.SameSiteDefaultMode` is too strict for HTMX POSTs on Chrome. |
| **Session ID as separate cookie** | The `session_id` cookie is separate from `auth_token` — it's set during session creation and read by `HandleSessionPage` for URL routing (though the URL path parameter is the primary source). |
| **No login form needed** | Guest auth means zero frontend auth UI. The entire login flow is one middleware hook — dramatically simpler for rapid prototyping. |
| **`PathValue` works for GET route, FormValue for POST** | `e.Request.PathValue("id")` for `/session/{id}` and `e.Request.PathValue("id")` for `/session/{id}/message` POST — both extract from the mux context, not form data. |

---

## 7. External Services (LM Studio)

| Lesson | Detail |
|---|---|
| **Endpoint format: `/v1/chat/completions`** | LM Studio exposes an OpenAI-compatible API at `http://HOST:PORT/v1/chat/completions`. The `/v1` prefix is non-negotiable. |
| **API key = `lmstudio`** | Any string works as the key — LM Studio doesn't validate it by default. The header must still be `Authorization: Bearer lmstudio`. |
| **Quantized models are 5-20s per call** | `gemma-4-12b-it-aeon-abliterated-k4` on a local GPU averages ~8-12s per LLM call. 300s timeout is generous but necessary. |
| **Model output includes markdown fences** | Local models love wrapping output in ```text blocks. Must strip before rendering — done in `InternalCallLLM()` via regex. |
| **`response_format` not reliable locally** | Tried forcing JSON schema output via `response_format` — most local models ignore it. Instead, rely on prompt instructions ("return JSON object with fields...") + manual unmarshaling with error recovery. |

---

## 8. Tooling & Process

| Lesson | Detail |
|---|---|
| **PowerShell background processes die between commands** | The `&` operator terminates child processes when the parent shell exits. For stable server testing, use `Start-Process` or run server + client in the same `bash -c` invocation. |
| **`go build ./...` catches all packages** | Always run `./...` (not just root package) during incremental development to catch broken imports in newly created packages. |
| **`go vet ./...` surfaces nil-pointer risks** | Running `go vet` after adding `e.Auth.Id` in handlers — if `e.Auth` is nil (e.g., middleware not applied), it panics. Guard with `if e.Auth == nil` checks. |
| **`npm install reveal.js@5` in standalone folder** | Keeping the deck in `/deck/` with its own `node_modules` means the reveal.js dependency is isolated from the Go project's `go.mod`. No conflict, easy to publish separately. |
| **Reveal.js v5 uses `lib/dist/reveal.js`** | Older tutorials show `lib/js/reveal.js` — v5 ships as ESM in `lib/dist/`. Using the wrong path silently fails JS loading. |
| **`python3 -m http.server` more stable than `npx serve`** | For quick deck testing, Python's HTTP server doesn't background-kill child processes on Windows the way Node's `serve` does. |
| **`findstr` vs `grep` in PowerShell** | `grep` is aliased to `Select-String` but has different regex syntax. Prefer `findstr /C:"pattern"` for literal string searches in CLI debugging. |
| **Log output via stdout/stderr** | PocketBase logs to stdout — redirect via `> vgf_log.txt 2>&1` to capture boot sequence and HTTP request logs for debugging. |

---

## 9. Gotchas & Gotchas Avoided

| Pitfall | What we did instead |
|---|---|
| Recreating `users` collection on restart | Checked existence first via `FindCollectionByNameOrId` |
| Randomizing initial state | Initialized scores from `persona.config_json` baseline |
| Using Python-style `func` syntax in PocketFlowGo | Used Go-native `func(prep pf.PrepareInput) (flow.FlowResult, error) { ... }` pattern |
| Loading DaisyUI 5 in wrong order | Followed `SPECS/daisyuiv5.md` exact CDN load order |
| Hardcoding persona ID in session creation | Form posts `persona=ptijki83bex6cmk` from hidden input — resolved dynamically |
| No fallback if LLM fails | Added `if err != nil { return e.InternalServerError(...) }` with descriptive message |
| Forgetting to strip markdown fences | Added `stripMarkdownFences()` utility in `llm.go` |
| Template partial execution name mismatch | Used `filepath.Base()` to derive the template name from file path |
| Missing `HX-Request` header causing full page reload | Handler detects `HX-Request == "true"` and returns partial |
| State not persisted between turns | `current_state_json` updated on session record after each pipeline run |
| Thought monologue lost on page refresh | Stored in `messages` collection as `thought_monologue` field — persists indefinitely |

---

## 10. Key Patterns to Reuse

```go
// 1. Idempotent collection bootstrap
col, err := app.FindCollectionByNameOrId("sessions")
if err != nil {
    col = core.NewBaseCollection("sessions")
    // add fields...
    app.Save(col)
}

// 2. PocketFlowGo 4-node pipeline
judgeNode.Then(stateMutatorNode)
stateMutatorNode.Then(llmGeneratorNode)
llmGeneratorNode.Then(persistNode)

// 3. HTMX-aware handler
if e.Request.Header.Get("HX-Request") == "true" {
    return renderPartial(e, "templates/partials/message_pair.tmpl", data)
}
return e.Redirect(http.StatusFound, "/session/"+sessionID)

// 4. OOB update fragment
// In template: <div id="chemistry-hud" hx-swap-oob="outerHTML">...</div>
```
