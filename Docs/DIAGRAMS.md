# Virtual Date Copilot — Architecture Diagrams

A visual companion to `SPECS/SPEC_01_ARCHITECTURE_AND_DATABASE.md` and `SPECS/SPEC_02_ENGINE_AND_POCKETFLOW.md`.
All diagrams are Mermaid and render on GitHub, in VS Code, and in `deck/lib` (Reveal.js) if embedded.

---

## 1. The system, component-wise

One Go binary (PocketBase server + custom handlers). The browser talks HTML/HTMX; the engine calls an
OpenAI-compatible LLM (LM Studio) twice per turn; all state lives in PocketBase's SQLite.

```mermaid
flowchart TB
    subgraph Client["Browser (HTMX + daisyUI)"]
        UI["Server-rendered pages<br/>landing · personas · session · history"]
    end

    subgraph Server["Go binary — PocketBase v0.39 (cmd/server)"]
        subgraph Routes["internal/handlers"]
            Pages["pages.go<br/>marketing · personas · builder"]
            Auth["auth_pages.go<br/>register · login · reset"]
            Chat["chat.go<br/>session + message turn"]
            CAuth["internal/auth<br/>cookie middleware"]
        end

        subgraph Engine["internal/engine (PocketFlow pipeline)"]
            Judge["Judge node<br/>(CallLLMJudge)"]
            Mutator["StateMutator node<br/>clamp 0-10 + mood"]
            Gen["Generator node<br/>(CallLLM)"]
            Persist["Persist node<br/>assembles FlowResult"]
            Judge --> Mutator --> Gen --> Persist
        end
    end

    subgraph Data["PocketBase data (pb_data/data.db)"]
        DB[("users · personas ·<br/>sessions · messages")]
    end

    LLM["LM Studio (OpenAI-compatible)<br/>persona model + 1B judge model"]

    UI -->|"POST /session/:id/message"| Chat
    UI -->|"GET /session/:id"| Chat
    UI --> Pages
    UI --> Auth
    CAuth -->|"hydrates e.Auth from cookie"| Routes

    Chat -->|"TurnInput"| Engine
    Chat -->|"save state + messages"| DB
    Judge -->|"chat/completions"| LLM
    Gen -->|"chat/completions"| LLM
```

**Words to tie it together:** the browser is thin — every interaction is a normal form POST;
HTMX just swaps in a `message_pair` partial instead of a full reload. The Go server is the whole
application: routing, auth, template rendering, the four-node turn pipeline, and persistence.
There is no separate API tier and no client-side state machine; PocketBase is both the database
and the framework, and the LLM is a black box reached over plain HTTP.

---

## 2. One conversational turn (sequence)

The heart of the app. Note the two LLM calls per turn and that **all persistence happens in the
handler** after the pipeline returns.

```mermaid
sequenceDiagram
    autonumber
    actor U as User
    participant H as chat.go<br/>HandleSendMessage
    participant J as Judge node
    participant M as StateMutator
    participant G as Generator
    participant L as LM Studio
    participant DB as PocketBase

    U->>H: POST /session/{id}/message
    H->>DB: last 10 messages (newest-first → reversed)<br/>+ latest persona thought
    H->>J: RunDateTurn(ctx, TurnInput)
    J->>L: judge prompt (temp 0.2)<br/>strict JSON ChemistryDelta
    L-->>J: {"delta_warmth": 2, "thought": "..."}
    J->>J: extractJSONObject() → unmarshal
    J->>M: JudgeOutput{Delta}
    M->>M: clamp deltas, TurnCount++, computeMood()
    M->>G: MutatorOutput{NewState}
    G->>L: date prompt (temp 0.85)<br/>persona + state + history
    L-->>G: persona reply (raw text)
    G-->>H: FlowResult{ResponseText, Thought, NewState}
    H->>DB: save session.current_state_json
    H->>DB: save user message + persona message<br/>(thought_monologue, state_after_json)
    H-->>U: HTMX partial (message_pair + chemistry HUD)
```

**Failure semantics:** if the judge errors or returns unparseable JSON, the turn degrades
gracefully (zero deltas, thought = error text). If the *generator* errors, the whole turn fails
with a 500 and nothing is persisted — the persona never "speaks" an error.

---

## 3. Entity relationships

```mermaid
erDiagram
    USERS ||--o{ SESSIONS : "creates"
    PERSONAS ||--o{ SESSIONS : "is the partner in"
    SESSIONS ||--o{ MESSAGES : "contains"
    PERSONAS ||--o{ MESSAGES : "authored (sender=persona)"

    USERS {
        string id PK
        string email
        string name
        string avatar_url
        string passwordHash
    }
    PERSONAS {
        string id PK
        string name
        string archetype
        string bio
        string avatar_url
        json config_json "PersonaConfig: voice, style rules, linguistics, mechanics, psychology"
    }
    SESSIONS {
        string id PK
        string persona FK
        string user FK
        string scenario "e.g. Coffee Shop"
        json current_state_json "SessionState: warmth, trust, flirtation, irritation, mood, turn_count"
        datetime created
        datetime updated
    }
    MESSAGES {
        string id PK
        string session FK "cascade delete"
        string sender "user | persona"
        string persona FK "optional, set on persona turns"
        string content
        string thought_monologue "judge inner monologue (persona turns)"
        json state_after_json "SessionState snapshot after this turn"
        datetime created
    }
```

**Access rules (PocketBase):** `sessions` and `messages` are scoped by owner
(`user = @request.auth.id`, `session.user = @request.auth.id`); `personas` are publicly
listable/viewable; ownership is additionally re-checked in Go handlers. `messages.state_after_json`
and `messages.thought_monologue` are written every turn — the state snapshot is a ready-made
audit trail / replay source for future features.

---

## 4. SessionState lifecycle (the "chemistry" loop)

```mermaid
stateDiagram-v2
    [*] --> Casually_Curious: new session<br/>W4 T3 F5 I1

    Casually_Curious --> Warm_and_Invested: warmth ≥ 7
    Casually_Curious --> Genuinely_Open: trust ≥ 7
    Casually_Curious --> Playfully_Flirty: flirtation ≥ 7
    Casually_Curious --> Annoyed: irritation ≥ 7

    Annoyed --> Casually_Curious: irritation < 7
    Annoyed --> Playfully_Flirty: irritation < 7 ∧ flirtation ≥ 7
    Playfully_Flirty --> Warm_and_Invested: warmth ≥ 7 ∧ flirtation < 7
    Genuinely_Open --> Warm_and_Invested: warmth ≥ 7 ∧ trust < 7

    note right of Annoyed
        prompt ALERT: be brief, cold
    end note
    note right of Playfully_Flirty
        prompt ALERT: be charming
    end note

    Warm_and_Invested --> [*]: session ends
```

Priority order in `computeMood` is Irritation > Flirtation > Warmth > Trust; all axes clamp
to 0–10 and deltas come from the judge's −3..+3 JSON contract.

---

## Memory model (what the persona "remembers")

| Layer | Where | Lifetime | Status |
|---|---|---|---|
| Emotional state (`SessionState`) | `sessions.current_state_json` | per session | ✅ works |
| Conversation context | last 10 `messages`, chronological | per session | ✅ fixed (was: oldest 10) |
| Inner-monologue continuity | last persona `thought_monologue` → judge prompt | per session | ✅ added |
| Full history / audit | all `messages` rows + `state_after_json` | per session | stored, not yet fed to LLM |
| Cross-session memory | — | — | ❌ not built (no summary record) |
