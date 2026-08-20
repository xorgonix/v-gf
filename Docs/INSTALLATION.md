# Installation Guide — Virtual Date Copilot

This guide walks through installing and running the **Virtual Date Copilot** application locally. The app is a self-contained Go binary embedding PocketBase as its database and workflow engine.

---

## Prerequisites

| Requirement | Version | Why |
|---|---|---|
| **Go** | ≥ 1.25 | Compile and run the Go source |
| **Git** | ≥ 2.30 | Clone the repository |
| **LM Studio** (or compatible) | any | Local LLM inference server (OpenAI-compatible `/v1` API) |
| **A compatible LLM model** | GGUF/Q8 | Downloaded into LM Studio |
| **curl** or **HTTP client** | any | For health-checking endpoints |

> **Note:** A web browser (Chrome/Firefox/Edge) is required for the UI. No frontend build step is needed — templates render server-side.

---

## Step 1: Clone the Repository

```bash
git clone https://github.com/your-org/virtual-date-copilot.git
cd virtual-date-copilot
```

If you don't have the repo on GitHub, extract the zip/tarball and enter the directory.

---

## Step 2: Install Dependencies

The project has no runtime dependencies outside of Go's module cache — PocketBase, PocketFlowGo, and DaisyUI 5 are all vendored via `go.mod`.

```bash
go mod download   # fetches all Go dependencies (first-time only)
go mod verify     # verifies module checksums (recommended)
```

---

## Step 3: Configure the LLM Endpoint

Edit `config.json` in the project root to point at your LM Studio instance:

```json
{
  "llm_base_url": "http://127.0.0.1:1234/v1",
  "llm_model": "gemma-4-12b-it-aeon-abliterated-k4",
  "llm_api_key": "lmstudio"
}
```

| Field | Description |
|---|---|
| `llm_base_url` | URL of your OpenAI-compatible LLM endpoint. **Must** include the `/v1` suffix. LM Studio default: `http://HOST:PORT/v1`. |
| `llm_model` | Hugging Face model identifier as loaded in LM Studio. Must match exactly (case-sensitive). |
| `llm_api_key` | Any string — LM Studio does not validate keys by default. Use `"lmstudio"` or leave any placeholder. |

### Finding the LM Studio Port

1. Open LM Studio desktop app.
2. Go to **Settings → Server**.
3. The default port is `1234`. Use that in your `config.json` as `http://127.0.0.1:1234/v1`.

---

## Step 4: Build the Application

```bash
go build -o vdc ./cmd/server/
```

- `./cmd/server/` is the entry point (`main.go`).
- The output binary `vdc` is the complete server: HTTP router, template engine, PocketBase DB, and PocketFlow pipeline — all in one file.

> On Windows, the binary will be `vdc.exe`. Rename as needed.

---

## Step 5: Run the Application

```bash
./vdc serve --http=127.0.0.1:8090
```

### What Happens on First Run

| Action | Description |
|---|---|
| **DB initialization** | PocketBase creates `pb_data/` directory with `db.sqlite`. |
| **Collection bootstrap** | `personas`, `sessions`, `messages` collections are created automatically. The `users` collection is modified to add `avatar_url`. |
| **Persona seeding** | "Luna" persona (playfully skeptical) is inserted if not present. |
| **Auto-guest auth** | A `guest@local.test` user record is created. Future requests automatically receive a signed JWT cookie. |
| **Route registration** | Routes for `/`, `/session/new`, `/session/{id}`, `/session/{id}/message` are registered on the PocketBase router. |

### Expected Output

```
[00:00:00] running app: http://127.0.0.1:8090
[00:00:00] Bootstrap: personas collection created
[00:00:00] Bootstrap: sessions collection created
[00:00:00] Bootstrap: messages collection created
[00:00:00] Seed: Luna (ptijki83bex6cmk) inserted
[00:00:00] Auth: guest@local.test created, token issued
```

---

## Step 6: Verify the Installation

Open a second terminal and run:

```bash
curl -s http://127.0.0.1:8090/ | grep "Luna"
```

You should see:
```html
<h2 class="card-title">Luna</h2>
```

> If you get a connection error, wait 2–3 seconds for the server to fully boot, then retry.

---

## Step 7: Access the App

Open your browser and navigate to:

```
http://127.0.0.1:8090/
```

You should see the **Persona Selection** screen with Luna's card. Click **"Start Date"** to begin a session.

---

## Configuration Reference

### Command-Line Flags

| Flag | Default | Description |
|---|---|---|
| `--http` | `127.0.0.1:8090` | Host and port to bind the HTTP server |
| `--dir` | `pb_data` | PocketBase data directory (SQLite + file uploads) |

To change the data directory (useful for testing or backups):

```bash
./vdc serve --http=127.0.0.1:8090 --dir=~/vdc-data
```

### Environment Variables (LM Studio)

| Variable | Default | Notes |
|---|---|---|
| `LM_STUDIO_HOST` | `127.0.0.1` | LM Studio doesn't set this — your `config.json` must match. |
| `LM_STUDIO_PORT` | `1234` | Only used by LM Studio, not by the app. |

---

## Troubleshooting

### “Connection refused” to LM Studio

- **Symptom:** Messages return a 500 error or empty response.
- **Fix:** Verify LM Studio is running (green "Server Running" in the app), then check `config.json` `llm_base_url` ends with `/v1`.

### “Persona not found” after restart

- **Cause:** Using `--dir=./some-other-folder` creates a fresh DB with no seeded personas.
- **Fix:** Remove the `--dir` flag, or re-run `./vdc` without it. The default `pb_data/` will retain seeded data.

### Templates fail to render

- **Symptom:** 500 errors on `/` or `/session/{id}`.
- **Fix:** Ensure `templates/` directory exists in the working directory where you launched `./vdc`. The app looks for templates relative to CWD, not binary path.

### Cookie-related auth errors

- **Symptom:** Guest is not auto-authenticated.
- **Fix:** Check browser dev tools → Application → Cookies. Ensure `auth_token` cookie is set on domain `127.0.0.1:8090`. Clear cookies and refresh.

---

## Production Notes (Not Yet Implemented)

| Feature | Status |
|---|---|
| HTTPS support | Not yet — PocketBase native HTTPS not used. Use Caddy or Nginx reverse proxy for production. |
| Admin UI protection | The admin panel at `/_/api/` is accessible. Add firewall rules in production. |
| Backup strategy | Manually back up `pb_data/db.sqlite`. Automated backups not yet implemented. |

---

## Next Steps

Once installed and running, proceed to:
- **[User Guide](USER_GUIDE.md)** — Learn how to navigate the interface, interpret the Chemistry HUD, and manage conversations.
- **[Tutorial](TUTORIAL.md)** — Complete end-to-end walkthrough with a sample conversation.
