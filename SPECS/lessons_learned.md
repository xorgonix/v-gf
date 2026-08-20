# PocketBase v0.39.5 + Go Lessons Learned

## Auth
- `RequestEvent` has NO `AuthResponse()` method. Must use `apis.RecordAuthResponse()` or generate tokens manually via `authRecord.NewAuthToken()`.
- Auth is loaded from `Authorization` header (Bearer token), NOT from cookies. Need custom middleware for cookie-based auth.
- `e.App.AuthStore` does NOT exist. Use `e.Request` to manage cookies.
- Use `e.App.FindAuthRecordByToken(token, core.TokenTypeAuth)` to verify tokens.
- Import: `"github.com/pocketbase/pocketbase/apis"` for `RecordAuthResponse`.
- **Cookie-based auth for server-rendered apps**: Generate token via `record.NewAuthToken()`, set as HTTP-only cookie with `&http.Cookie{Name: "auth_token", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 86400*7}`, then write with `e.Response.Header().Add("Set-Cookie", cookie.String())`.
- **Auth middleware for cookies**: Create a `hook.Handler[*core.RequestEvent]` with `Priority: -5` (runs AFTER PocketBase's built-in `loadAuthToken` at -20). Read `e.Request.Cookie("auth_token")`, call `e.App.FindAuthRecordByToken(cookie.Value, core.TokenTypeAuth)`, set `e.Auth = record`.
- Logout clears the cookie with `MaxAge: -1`.

## RequestEvent API
- NO `e.NotFound()` method. Use `e.HTML(http.StatusNotFound, ...)` or `e.NotFoundError(...)`.
- `e.Auth` is a `*core.Record` (or nil if not authenticated).
- `e.Request.PathValue("id")` for route params.
- `e.HTML(status, html)` for HTML responses.
- `e.Redirect(status, url)` for redirects.
- `e.NoContent(status)` for empty responses.
- `e.Blob(status, contentType, data)` for binary responses.
- `e.BindBody(&form)` for form parsing.
- Route patterns use `{param}` syntax, NOT `:param`.

## Settings
- `srv.App().Settings().Meta.Port` does NOT exist. Use:
  - Environment variable `PORT` set before server start via `os.Setenv("PORT", port)`.
  - Or `--http` CLI flag.
- `e.Router.Bind()` accepts `*hook.Handler[*core.RequestEvent]` (from `github.com/pocketbase/pocketbase/tools/hook`), NOT `*core.HookHandler`.

## Collections
- `core.NewBaseCollection("name")` creates a base collection.
- Auth collections use the built-in `users` collection (extend with custom fields).
- Fields are added with `collection.Fields.Add(&core.TextField{...})`.
- Rules use pointer strings: `collection.ListRule = &[]string{"..."}[0]`.
- Must check for existing fields before adding to avoid duplicates.
- RelationField requires `CollectionId` from the target collection, so fetch it first.
- CascadeDelete on relation fields for proper cleanup.

## Templates
- PocketBase's `template.Registry.LoadFiles()` caches file sets by **key** (comma-joined filenames). Each combination of files is a separate cache entry.
- For multi-page apps, `Registry.Files()` is impractical — use Go's standard `template.ParseFiles()` with `ExecuteTemplate()` directly instead.
- Register helper functions via `template.New(name).Funcs(funcMap)`:
  - `dict`: creates a map from alternating key/value pairs for passing named args to template inclusions.
  - `add`: simple addition for index-based loops in templates.
  - `raw`: for unescaped HTML.
- File glob for templates: `filepath.Glob("templates/**/*.html")` loads all HTML files recursively.
- Methods like `.GetString "arg"` work in template syntax.
- `{{define}}`, `{{template}}`, `{{block}}` all work with standard Go templates.
- Use `map[string]interface{}` for template data.
- Template file names in `{{define "name"}}` and `{{template "name"}}` must match exactly.
- On Windows, forward slashes work in template names (e.g., "components/navbar.html").

## Project Structure
- `package main` files must be in the SAME directory (Go restriction). Cannot have `main` package split across directories.
- Keep all main package files at root level.
- Internal packages go in `internal/` directory.
- Templates go in `templates/` directory.
- `cmd/server/` is the pattern for pb-ext apps, but in our case everything is at root.

## Duplicate Function Pitfalls
- When refactoring and moving functions between files in the same package, remove the old definitions completely.
- `go build` will catch "redeclared in this block" errors.
- Unused imports are also caught during build.
- After bulk replacements with regex, always re-read the file to verify the changes took effect.

## String Functions
- `strings.TrimSpace` works fine, but if you want to avoid importing `strings` in a file, write small inline helpers.
- `formatJSON` / `convertFormatJSON` functions are useful for displaying raw output nicely in templates.

## pb-ext
- `github.com/magooney-loon/pb-ext/core` provides the `app` package.
- `app.New(opts...)` creates the server.
- `app.InDeveloperMode()` / `app.InNormalMode()` options.
- `app.SetupLogging(srv)` sets up structured logging.
- `app.SetupRecovery(srv.App(), e)` sets up panic recovery.
- `srv.Start()` starts the pb-ext dashboard.

## LLM Integration
- LM Studio at `localhost:1234/v1` uses OpenAI-compatible `/chat/completions` endpoint.
- Response JSON may be wrapped in markdown code blocks (`\`\`\`json ... \`\`\``). Always strip these.
- Temperature 0.3 and MaxTokens 4096 are good defaults for structured JSON output.
- The `go-sse` import was mentioned but not needed — plain HTTP POST with JSON body is simpler and works.
- Set 300s timeout on the HTTP client to handle slow LLM responses.

## Running the App
- PocketBase CLI expects `serve` as the **first positional argument**: `go run ./cmd/server serve --dev --http=127.0.0.1:8090`
- Never put flags before `serve` — `go run ./cmd/server --dev serve` is WRONG.
- **Must call `srv.App().Start()`** (PocketBase's built-in CLI handler) to actually start the HTTP server. pb-ext's `srv.Start()` only starts the monitoring dashboard inside the OnServe hook.
- `srv.App()` returns the underlying `core.App` interface which implements `Start()` for CLI parsing + HTTP serving.
- To set the port: `os.Setenv("PORT", "8090")` before calling `srv.App().Start()`, or use `--http=addr:port` flag.
- URLs after start:
  - `http://127.0.0.1:8090` — the app
  - `http://127.0.0.1:8090/_` — PocketBase admin (first run creates superuser)
  - `http://127.0.0.1:8090/_/_` — pb-ext dashboard (monitoring, logs, cron)
  - `http://127.0.0.1:8090/api/` — REST API

## OnServe Hook Chain (Critical!)
- **Use a SINGLE `OnServe().BindFunc()` handler**, not multiple. Registering multiple can cause chain conflicts and infinite loops with pb-ext.
- The reference pattern (from video_forge):
  ```go
  app.OnServe().BindFunc(func(e *core.ServeEvent) error {
      collections.Setup(e.App)       // synchronous
      registerRoutes(e)              // synchronous, takes *core.ServeEvent
      return e.Next()
  })
  ```
- Do NOT call `app.OnServe().BindFunc()` inside helper functions like `registerCollections()` or `registerRoutes()`.
- Every `OnServe().BindFunc()` handler MUST return `e.Next()`, NOT `nil`.
- If ANY handler returns `nil` instead of `e.Next()`, the chain stops and the server fails with `"The OnServe listener was not initialized"`.

## Template Functions
- Go template functions must be registered in the `FuncMap` BEFORE parsing templates.
- Common functions needed: `dict` (for named template args), `add` (for index arithmetic), `raw` (for unescaped HTML).
- `upper` and `slice` are NOT built-in Go template functions — must register them or avoid using them.
- Do not use pipe filters like `{{.Value | upper}}` unless you've registered the function.
- Method calls with args in templates (e.g. `{{.Auth.GetString "role"}}`) work in Go templates but must match the exact Go method signature.
- Avatar initials: instead of complex template logic, use a simple emoji or compute the value in the handler and pass it to the template.

## Git on Windows
- CRLF warnings are cosmetic; use `.gitattributes` with `* text=auto` to silence them.
- `.gitignore` should include `pb_data/`, `*.exe`, `.env`, `dist/`.

## HTMX + PocketBase
- For HTMX redirects: set `HX-Redirect` response header.
- Use `e.Response.Header().Set("HX-Redirect", "/path")` for client-side redirect after HTMX requests.
- `e.Request.Header.Get("HX-Request")` checks if the request came from HTMX.
- HTMX polling: `hx-get="/path" hx-trigger="every 1.5s" hx-swap="innerHTML"` for live progress updates.
- HTMX DELETE: `hx-delete="/path" hx-target="body"` removes the element and processes the response.

## DaisyUI v5 + Tailwind CSS 4
- CDN approach: daisyui CSS first, then Tailwind browser script, then themes CSS.
- `data-theme="light"` on `<html>` sets the default theme.
- Responsive: `sm:grid-cols-2 lg:grid-cols-4`, `lg:flex hidden`, `sm:flex-row` etc.
- Modal using native `<dialog>` element with `class="modal"`.
- Alpine.js `x-cloak` requires `[x-cloak] { display: none !important; }` CSS (or use `x-show` with Alpine data).
- Steps component: `steps steps-horizontal` + `step step-primary` classes.
- Badge variants: `badge-ghost`, `badge-info`, `badge-success`, `badge-warning`, `badge-error`.
- Card hover: `hover:border-primary/50 transition-colors`.
- Loading: `loading loading-spinner loading-sm text-primary`.
