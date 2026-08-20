Got it. Here's my refined final plan incorporating all your answers:
Final Master Plan: Virtual Date Copilot V1
Architecture Decisions (Locked)
Decision	Choice
PocketBase	Plain (no pb-ext)
Persona admin	Use PocketBase's built-in /_/ dashboard — it auto-discovers our custom collections and provides full CRUD. No custom admin UI needed.
Config location	Project root config.json
Auth	Auto-Guest Cookie Session (no login forms)
State init	Baseline from persona config_json, deltas turn-by-turn
Frontend	CDN: DaisyUI 5 + Tailwind CSS 4 browser
Template engine	Go html/template
Module path	virtual-date-copilot (local, no GitHub prefix)
Directory Layout (from SPECS)
virtual-date-copilot/
├── cmd/server/main.go              # Entry point, OnServe hook, auth middleware, route registration
├── internal/
│   ├── collections/collections.go  # Idempotent DB bootstrap
│   ├── engine/
│   │   ├── compiler.go             # CompileDatePrompt()
│   │   ├── graph.go                # 4-node PocketFlow pipeline
│   │   └── llm.go                  # HTTP client for OpenAI-compatible API
│   ├── handlers/
│   │   ├── chat.go                 # HandleSendMessage (HTMX partial)
│   │   ├── session.go              # HandleSessionPage, HandleNewSession
│   │   └── home.go                 # HandleHome (persona picker)
│   └── models/models.go            # PersonaConfig, SessionState, ChemistryDelta, FlowResult
├── templates/
│   ├── layouts/base.tmpl           # Master shell (CDN imports, navbar)
│   ├── pages/
│   │   ├── home.tmpl               # Persona picker
│   │   └── session.tmpl            # Chat + Chemistry HUD
│   └── partials/
│       └── message_pair.tmpl       # HTMX swap fragment + OOB updates
├── config.json                     # LLM endpoint, model, API key
├── go.mod
└── go.sum
Part 1: Project Scaffold
- go mod init virtual-date-copilot
- Add deps: github.com/pocketbase/pocketbase, github.com/lalolv/PocketFlowGo
- Create full directory tree
- Scaffold cmd/server/main.go with single OnServe().BindFunc() → calls collections.Setup(), registers auth cookie hook, registers routes, returns e.Next()
- Scaffold config.json with the LM Studio endpoint
- Verify: go build ./cmd/server compiles
Part 2: Config Loader & Models
- internal/config/config.go: Reads config.json into a struct, loaded once at startup
- internal/models/models.go: All data structs (PersonaConfig, SessionState, ChemistryDelta, FlowResult)
Part 3: Auth Middleware (Cookie-Based Auto-Guest)
- Adapted from allfiles.txt syntax patterns + AUTH.md + lessons_learned.md
- LoadAuthFromCookie() hook at Priority -5
- EnsureGuestAuth() middleware: finds/creates guest@local.test user, issues token, sets HTTP-only auth_token cookie
- No login/register pages for V1
Part 4: Database Collections
- internal/collections/collections.go per SPEC_01:36-112 + COLLECTIONS.md pattern
- ensureUsersCollection() — adds avatar_url to existing users collection
- ensurePersonasCollection() — creates with: name, archetype, avatar_url, bio, config_json
- ensureSessionsCollection() — creates with: persona (relation), scenario, user (relation to users), current_state_json
- ensureMessagesCollection() — creates with: session (relation, cascade delete), sender (select: user|persona), persona (relation), content, thought_monologue, state_after_json
Part 5: Engine — LLM Client, Compiler, PocketFlow Graph
- internal/engine/llm.go: HTTP client for OpenAI-compatible /chat/completions endpoint
- Reads from config.json: base URL http://10.222.190.35:1234, model gemma-4-12b-it-aeon-abliterated-k4, key lmstudio
- 300s timeout, strips markdown code fences from response
- internal/engine/compiler.go: CompileDatePrompt() per SPEC_02:17-46
- internal/engine/graph.go: RunDateTurn() with 4 PocketFlowGo nodes per SPEC_02:49-82:
1. ChemistryJudgeNode — evaluates user message tone, outputs delta JSON
2. StateMutatorNode — applies deltas, clamps 0-10, increments turn count
3. LLMGeneratorNode — compiles prompt, calls LLM for persona response
4. PersistNode — saves both messages to PocketBase
Part 6: HTTP Handlers
- internal/handlers/chat.go: HandleSendMessage(e) per SPEC_02:87-132
- Reads session ID from path (e.Request.PathValue("id"))
- Runs pipeline, returns HTMX partial with OOB swaps
- internal/handlers/session.go: Create new session, render session page
- internal/handlers/home.go: Landing page with persona selection
Routes:
Method	Path
GET	/
POST	/session/new
GET	/session/{id}
POST	/session/{id}/message
/agents       Switch agent
/compact     Part 7: Templates & Frontend Compact session
/connect      Connect provider
/copy        - layouts/base.tmpl: DaisyUI 5 CDN (exact order from daisyuiv5.md:1-5), data-theme="dim", navbar Copy session transcript
/debug       - pages/home.tmpl: Persona cards grid View debug info
/diff        - pages/session.tmpl: 2-column layout per SPEC_03:47-134 — chat stream + chemistry HUD sidebar Open diff viewer
/editor      - partials/message_pair.tmpl: Chat bubbles + OOB HUD/ Open editor
/exit         Exit the app
/export      ▣  Plan · Big Pickle Export session transcript
/fork         Fork session
Plan·Big PickleOpenCode Zen
D:\Dev\v-gf
