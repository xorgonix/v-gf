
# SPEC_03_FRONTEND_AND_TEMPLATES.md
## Frontend Templates, HTMX Routing & Dynamic HUD Specification

### 1. Template Inheritance Structure (Pongo2 / Jinja)

templates/
├── layouts/
│ └── base.tmpl # Master HTML Shell (Tailwind, DaisyUI v5, HTMX)
├── pages/
│ └── session.tmpl # Full Date Screen ({% extends "layouts/base.tmpl" %})
└── partials/
├── message_pair.tmpl # HTMX Chat Append Fragment
└── hud_chemistry.tmpl # Out-Of-Band (OOB) HUD Progress Bar Swap

  



---

### 2. Layout & Page Templates

#### Master Layout (`templates/layouts/base.tmpl`)
```html
<!DOCTYPE html>
<html lang="en" data-theme="dim">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{% block title %}Virtual Date Copilot{% endblock %}</title>
    <link href="[https://cdn.jsdelivr.net/npm/daisyui@5/daisyui.css](https://cdn.jsdelivr.net/npm/daisyui@5/daisyui.css)" rel="stylesheet" />
    <script src="[https://cdn.tailwindcss.com](https://cdn.tailwindcss.com)"></script>
    <script src="[https://unpkg.com/htmx.org@1.9.10](https://unpkg.com/htmx.org@1.9.10)"></script>
</head>
<body class="min-h-screen bg-base-300 text-base-content font-sans">
    <div class="navbar bg-base-100 shadow-lg px-6">
        <div class="flex-1"><a class="text-xl font-bold">🥂 Virtual Date Simulator</a></div>
    </div>
    <main class="p-4 md:p-6 max-w-6xl mx-auto">
        {% block content %}{% endblock %}
    </main>
</body>
</html>


#### Active Session View (`templates/pages/session.tmpl`)

HTML


{% extends "layouts/base.tmpl" %}

{% block content %}
<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
    
    <!-- Left Panel: Live Chat Stream -->
    <div class="lg:col-span-8 flex flex-col h-[80vh] bg-base-100 rounded-2xl shadow-xl p-4 border border-base-300">
        <div id="chat-messages" class="flex-grow overflow-y-auto space-y-4 p-2">
            {% for msg in Messages %}
                {% if msg.Sender == "user" %}
                    <div class="chat chat-end">
                        <div class="chat-bubble chat-bubble-primary">{{ msg.Content }}</div>
                    </div>
                {% else %}
                    <div class="chat chat-start">
                        <div class="chat-header text-xs opacity-50 mb-1">{{ Persona.Name }}</div>
                        <div class="chat-bubble">{{ msg.Content }}</div>
                    </div>
                {% endif %}
            {% endfor %}
        </div>

        <!-- Input Form -->
        <form hx-post="/session/{{ Session.Id }}/message" 
              hx-target="#chat-messages" 
              hx-swap="beforeend" 
              hx-on::after-request="this.reset()"
              class="flex gap-2 mt-4 pt-2 border-t border-base-300">
            <input type="text" name="content" placeholder="Say something..." required 
                   class="input input-bordered flex-grow" autocomplete="off" />
            <button type="submit" class="btn btn-primary">Send</button>
        </form>
    </div>

    <!-- Right Panel: Chemistry HUD & Monologue -->
    <div class="lg:col-span-4 space-y-6">
        
        <!-- Live Chemistry HUD -->
        <div id="chemistry-hud" class="card bg-base-100 shadow-xl border border-base-300">
            <div class="card-body">
                <h3 class="card-title text-sm uppercase tracking-wider text-base-content/60">Date Chemistry</h3>
                
                <div class="space-y-3 mt-2">
                    <div>
                        <div class="flex justify-between text-xs mb-1">
                            <span>Warmth</span>
                            <span class="font-mono">{{ State.Warmth }}/10</span>
                        </div>
                        <progress class="progress progress-success w-full" value="{{ State.Warmth }}" max="10"></progress>
                    </div>

                    <div>
                        <div class="flex justify-between text-xs mb-1">
                            <span>Flirtation</span>
                            <span class="font-mono">{{ State.Flirtation }}/10</span>
                        </div>
                        <progress class="progress progress-secondary w-full" value="{{ State.Flirtation }}" max="10"></progress>
                    </div>

                    <div>
                        <div class="flex justify-between text-xs mb-1">
                            <span>Irritation</span>
                            <span class="font-mono">{{ State.Irritation }}/10</span>
                        </div>
                        <progress class="progress progress-error w-full" value="{{ State.Irritation }}" max="10"></progress>
                    </div>
                </div>
            </div>
        </div>

        <!-- Internal Monologue / Perspective Card -->
        <div class="card bg-neutral text-neutral-content shadow-xl">
            <div class="card-body p-4">
                <h3 class="card-title text-xs uppercase tracking-wider text-neutral-400">Persona's Internal Thoughts</h3>
                <p id="thought-monologue" class="text-sm italic text-warning mt-2">
                    "{{ LatestThought|default:"Just getting settled into the date..." }}"
                </p>
            </div>
        </div>

    </div>
</div>
{% endblock %}


### 3. HTMX Partial Swap Fragment (`templates/partials/message_pair.tmpl`)

Returned directly by `HandleSendMessage` on HTMX POST requests. Includes an Out-Of-Band (`hx-swap-oob`) block to update the HUD progress bars and internal monologue simultaneously without full-page reloads.

HTML


<!-- Main Target: Appended to #chat-messages -->
<div class="chat chat-end">
    <div class="chat-bubble chat-bubble-primary">{{ UserContent }}</div>
</div>

<div class="chat chat-start">
    <div class="chat-header text-xs opacity-50 mb-1">{{ PersonaName }}</div>
    <div class="chat-bubble">{{ PersonaContent }}</div>
</div>

<!-- Out-Of-Band HUD Update -->
<div id="chemistry-hud" hx-swap-oob="outerHTML">
    <div id="chemistry-hud" class="card bg-base-100 shadow-xl border border-base-300">
        <div class="card-body">
            <h3 class="card-title text-xs uppercase tracking-wider text-base-content/60">Date Chemistry</h3>
            <div class="space-y-3 mt-2">
                <div>
                    <div class="flex justify-between text-xs mb-1"><span>Warmth</span><span class="font-mono">{{ State.Warmth }}/10</span></div>
                    <progress class="progress progress-success w-full" value="{{ State.Warmth }}" max="10"></progress>
                </div>
                <div>
                    <div class="flex justify-between text-xs mb-1"><span>Flirtation</span><span class="font-mono">{{ State.Flirtation }}/10</span></div>
                    <progress class="progress progress-secondary w-full" value="{{ State.Flirtation }}" max="10"></progress>
                </div>
                <div>
                    <div class="flex justify-between text-xs mb-1"><span>Irritation</span><span class="font-mono">{{ State.Irritation }}/10</span></div>
                    <progress class="progress progress-error w-full" value="{{ State.Irritation }}" max="10"></progress>
                </div>
            </div>
        </div>
    </div>
</div>

<!-- Out-Of-Band Monologue Update -->
<p id="thought-monologue" hx-swap-oob="outerHTML" class="text-sm italic text-warning mt-2">
    "{{ Thought }}"
</p>
```