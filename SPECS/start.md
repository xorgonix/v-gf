# Agent Directive: Virtual Date Copilot (V1 Implementation)

You are tasked with building Version 1 of the **Virtual Date Copilot**—a Go application embedding PocketBase as a framework, PocketFlowGo as the workflow engine, and HTMX with DaisyUI 5 for the user interface.

Read the specifications below and execute the project setup step-by-step.

---

## 1. Strict Technical Constraints & Rules

### PocketBase v0.39+ Rules
- **Single Hook Handler**: Use a single `app.OnServe().BindFunc()` handler to register collections and routes; every handler MUST return `e.Next()`.
- **Routing & HTTP**: Use `e.Router.GET` / `e.Router.POST`. Read path parameters with `e.Request.PathValue("id")`.
- **Response Helper**: Use `e.HTML(http.StatusOK, htmlContent)` for template output[cite: 15, 17].
- **Auth Handling**: Auth is stateless via `Authorization: Bearer <token>`[cite: 15, 17]. For cookie-based web auth, register a `hook.Handler[*core.RequestEvent]` at `Priority: -5` that reads the `auth_token` cookie and calls `e.App.FindAuthRecordByToken(token, core.TokenTypeAuth)`.
- **Collections Setup**: Build idempotent collection bootstraps using `core.NewBaseCollection("name")` and add typed fields with `col.Fields.Add(&core.TextField{...})`[cite: 15, 17].

### PocketFlowGo Execution Rules
- **Imports**: Import `pf "github.com/lalolv/PocketFlowGo"`.
- **State Passing**: Pass context via `pf.Shared` map[cite: 16].
- **Node Chaining**: Use `nodeA.Then(nodeB)` for sequential nodes and `nodeA.On("action").Then(nodeB)` for conditional branching[cite: 16]. Do NOT use Python `>>` or `-` syntax[cite: 16].
- **Full Lifecycle Nodes**: Use `pf.NewFuncNodeFull(prepFunc, execFunc, postFunc)` for nodes requiring `Prep`, `Exec`, and `Post` lifecycle phases[cite: 16].

### Frontend Rules (DaisyUI v5 & Tailwind CSS v4)
- **CDN Scripts**: Head includes MUST strictly use DaisyUI v5 and Tailwind CSS v4 CDN links:
  ```html
  <link href="[https://cdn.jsdelivr.net/npm/daisyui@5](https://cdn.jsdelivr.net/npm/daisyui@5)" rel="stylesheet" type="text/css" />
  <script src="[https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4](https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4)"></script>
  <link href="[https://cdn.jsdelivr.net/npm/daisyui@5/themes.css](https://cdn.jsdelivr.net/npm/daisyui@5/themes.css)" rel="stylesheet" type="text/css" />


- **Semantic Colors**: Use semantic DaisyUI classes (`bg-base-100`, `text-base-content`, `btn-primary`, `progress-success`, `progress-error`). Do NOT hardcode Tailwind colors like `text-gray-800` on base backgrounds.
    
      
    
- **HTMX Swaps**: Handle chat form submissions via `hx-post` returning HTML partial fragments. Use `hx-swap-oob="outerHTML"` for simultaneous out-of-band updates to the Chemistry HUD progress bars and internal monologue cards.
    
      
    

## 2. Execution Task Checklist

1. **Project Setup**:
    
      
    - Initialize `go.mod` with PocketBase (`github.com/pocketbase/pocketbase`) and PocketFlowGo (`github.com/lalolv/PocketFlowGo`).
        
          
        
    - Create directories: `cmd/server`, `internal/collections`, `internal/engine`, `internal/handlers`, `internal/models`, `templates/layouts`, `templates/pages`, `templates/partials`.
        
          
        
2. **Database Bootstrap (`internal/collections/collections.go`)**:
    
      
    - Create idempotent setup functions for collections: `personas`, `sessions`, and `messages`[cite: 15, 17].
        
          
        
    - `personas`: fields `name` (text), `archetype` (text), `avatar_url` (text), `bio` (text), `config_json` (json).
        
          
        
    - `sessions`: fields `persona` (relation to personas), `scenario` (text), `current_state_json` (json).
        
          
        
    - `messages`: fields `session` (relation to sessions, cascade delete), `sender` (select: `user`|`persona`), `content` (text), `thought_monologue` (text), `state_after_json` (json)[cite: 17].
        
          
        
3. **Engine & Compiler (`internal/engine/compiler.go` & `internal/engine/graph.go`)**:
    
      
    - Implement `CompileDatePrompt(persona, state, scenario)` to turn persona configurations and 0–10 state scores (Warmth, Trust, Flirtation, Irritation) into dynamic system prompts.
        
          
        
    - Build a 4-node PocketFlow execution pipeline: `ChemistryJudgeNode` $\rightarrow$ `StateMutatorNode` $\rightarrow$ `LLMGeneratorNode` $\rightarrow$ `PersistNode`[cite: 16].
        
          
        
4. **HTTP Handlers (`internal/handlers/chat.go`)**:
    
      
    - Implement `HandleSendMessage(e *core.RequestEvent)`[cite: 15, 17].
        
          
        
    - Check `e.Request.Header.Get("HX-Request") == "true"`.
        
          
        
    - If HTMX, render partial `message_pair.tmpl` containing the new chat bubbles and `hx-swap-oob` updates for `#chemistry-hud` and `#thought-monologue`[cite: 15].
        
          
        
5. **Templates (`templates/`)**:
    
      
    - Build `layouts/base.tmpl` with DaisyUI v5 CDN imports and `data-theme="dim"`.
        
          
        
    - Build `pages/session.tmpl` with the main chat container, input box, and side panel for HUD progress bars.
        
          
        
    - Build `partials/message_pair.tmpl` containing DaisyUI chat bubbles (`chat chat-start`, `chat chat-end`, `chat-bubble chat-bubble-primary`) and OOB elements[cite: 14].
        
          
        

Begin by scaffolding `cmd/server/main.go` and `internal/collections/collections.go`.



### Key Technical Guardrails Included in This Prompt

* **PocketBase v0.39 Compatibility**: Ensures the agent uses `e.Request.PathValue()` instead of outdated router parameters, and uses `e.HTML()` for rendering responses[cite: 15, 17].
* **PocketFlowGo Strict Syntax**: Prevents the agent from hallucinating Python-style operator overloading (`>>`) by enforcing Go method chains (`.Then()` and `.On("action").Then()`)[cite: 16].
* **DaisyUI 5 + Tailwind 4 Rules**: Forces the use of the new v4 `@tailwindcss/browser` script and DaisyUI v5 CSS link structure, bypassing deprecated `tailwind.config.js` setups[cite: 14].
* **OOB HTMX Partial Updates**: Guarantees that sending a message updates the message transcript, the live score progress bars, and the AI's internal monologue in a single response[cite: 15].
```
