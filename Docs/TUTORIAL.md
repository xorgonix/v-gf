# Tutorial Guide — Virtual Date Copilot

This tutorial walks through a complete session — from booting the server to having a successful 5-minute conversation with Luna, the Playfully Skeptical persona. Expect ~15 minutes of hands-on time.

> Prerequisites: You've completed [Installation](INSTALLATION.md) and have both Go and LM Studio running.

---

## Step 0: Verify Both Services Are Running

| Service | How to check | Expected |
|---|---|---|
| **Go app** | `curl -s http://127.0.0.1:8090/ \| grep Luna` | Returns `<h2 class="card-title">Luna</h2>` |
| **LM Studio** | Open LM Studio → Settings → Server → "Server Running" is green | Green badge at `http://127.0.0.1:1234` |

If either is down, start them:

```bash
# Terminal 1 — the app
./vdc serve --http=127.0.0.1:8090

# Terminal 2 — health check (should return 200)
curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8090/
```

---

## Step 1: Choose Your Persona

Navigate to `http://127.0.0.1:8090/` in your browser.

You'll see a card for **Luna — Playfully Skeptical**:

> *"Studied linguistics, works in book publishing. Sharp wit, soft underbelly. She notices everything and isn't afraid to call it."*

Click **Start Date**. You'll be redirected to a URL like:

```
http://127.0.0.1:8090/session/stpqr7t8uikjhs1
```

> **Note the session ID** — you'll reference it later for debugging in the Admin Panel.

---

## Step 2: Observe the Initial State

On the session page, look at the **Chemistry HUD** on the right:

| Metric | Starting Value | Meaning |
|---|---|---|
| **Warmth** | 4/10 | Neutral — polite but cautious |
| **Trust** | 3/10 | Barely opening up — just met |
| **Flirtation** | 5/10 | Mildly curious — standard opener territory |
| **Irritation** | 1/10 | Not annoyed yet — good starting point |

And the **Internal Monologue** shows:

> *She seems interested, but guarded...*

This is Luna's initial assessment of you. Your goal: shift these numbers in a positive direction.

---

## Step 3: First Message — The Opener

**Type:** `Hey there, how are you doing tonight?`

Then click **Send** (or press Enter).

### What Happens Behind the Scenes (5–15 seconds)

1. **Chemistry Judge node** evaluates your message: "Friendly opener, no red flags."
2. **State Mutator** adjusts scores: Warmth +1 (4→5), Trust +1 (3→4).
3. **LLM Generator** produces Luna's response.
4. **Persist node** saves everything and renders the HTMX partial:
   - New chat bubbles appear
   - HUD bars update to 5/10 Warmth, 4/10 Trust
   - Thought monologue changes to something like: *"Basic opener, but at least they're looking at the menu. Baby steps."*

> **Key insight:** Watch how the HUD updates **independently** of the chat response. The state mutation happens first.

---

## Step 4: Second Message — Build Rapport

**Type:** `I was actually debating between the lavender latte and the espresso martini. What's your take?`

### Expected Outcome

Luna appreciates you asking for her opinion. The HUD should shift:

| Metric | Before | After |
|---|---|---|
| Warmth | 5/10 | 6–7/10 |
| Trust | 4/10 | 5–6/10 |
| Irritation | 1/10 | 1/10 (stable) |

Her response might be something like:

> *"Espresso martini, obviously. But you're staring at the menu like it holds the secrets of the universe. Just pick something and stop making it weird."*

> **Tip:** Luna's persona is designed to be engaging but slightly impatient. She rewards quick banter and gets irritated by overthinking.

---

## Step 5: Third Message — Test the Boundaries

**Type:** `You seem interesting. What's the most interesting thing that happened to you this week?`

### Expected Outcome

Luna will likely open up a bit more. Watch:

| Metric | Expected |
|---|---|
| Warmth | 6–8/10 |
| Trust | 6–8/10 |
| Flirtation | 6–7/10 |
| Irritation | 1–2/10 |

Her response might reveal something personal:

> *"I accidentally texted my ex a photo of a cat wearing a hat. Took me twenty minutes to figure out why he was asking if I was okay. Anyway — your turn. What's your deal with the philosophical menu stare?"*

> **Why this works:** Asking for her story, then self-disclosing ("your turn"), is a classic trust-building technique. The LLM judge recognizes this pattern and boosts Trust.

---

## Step 6: Push Flirtation (Carefully)

**Type:** `Okay, but if we're being honest — you're kind of cute when you're annoyed.`

### Expected Outcome

Luna will likely tease you back. Watch **Flirtation** spike:

| Metric | Expected |
|---|---|
| Flirtation | 7–9/10 |
| Irritation | 3–5/10 |

Her response might be:

> *"Oh, now you're complimenting me? What, did my sarcasm not work the first three times? Fine — but I'm warning you, I bite."*

> **Danger zone:** Flirtation ≥7 + Irritation ≥5 can trigger a "challenge" mode. Luna might test you further. Don't back down — but don't push too hard.

---

## Step 7: Handle the Pushback (Recovery Test)

If Luna gets more challenging:

**Type:** `I'm actually here to be bitten. Just warning you — I bite back.`

This keeps the energy up — you're matching her intensity without backing down. Watch the HUD:

| Metric | Ideal outcome |
|---|---|
| Flirtation | Stays 7–8/10 (escalation is fun) |
| Irritation | Drops back to ~3/10 (respect for matching energy) |
| Warmth | 7–8/10 (she likes your confidence) |
| Trust | 6–7/10 |

> **Key lesson:** Don't apologize when a persona pushes back. Match or exceed their energy — but stay playful.

---

## Step 8: End on a High Note

After ~5 minutes of good rapport, gracefully close the conversation:

**Type:** `This has been really fun. Want to exchange numbers for round two?`

### Expected Outcome

By now, metrics should look like:

| Metric | Target |
|---|---|
| Warmth | 8–10/10 |
| Trust | 7–9/10 |
| Flirtation | 7–9/10 |
| Irritation | < 4/10 |

Luna’s final response:

> *"Fine, but next time you're buying. And you better be ready for round two — I don't go easy on second dates."*

> **Congratulations!** You've completed a full successful date. All messages, state changes, and thoughts are stored in the database.

---

## Step 9: Verify Persistence (Optional)

1. Refresh the page (`Cmd + R`).
2. Everything — messages, HUD values, thought bubble — is restored exactly as left.
3. To inspect raw data:
   - Go to `http://127.0.0.1:8090/_/`
   - Navigate to **Collections → sessions**
   - Find your session (filter by `session_id` or persona name)
   - Click it → check `current_state_json` field
   - Go to **Collections → messages** → filter by `session = your_session_id` → view all messages with `state_after_json` and `thought_monologue`

---

## Step 10: Reset and Try Again

Want to experience a different outcome?

### Hard Reset (clean slate)
```bash
# Stop the server (Ctrl + C), then:
rm -rf pb_data/
./vdc serve --http=127.0.0.1:8090
```

### Soft Reset (keep personas, new session)
Just visit `http://127.0.0.1:8090/` and click **Start Date** again. The system will create a fresh session.

---

## Challenge Missions

After completing the tutorial, try these advanced scenarios:

### Mission 1: The Awkward Recovery
Intentionally send the most awkward message possible. Then recover within 3 turns so Irritation stays below 5.

### Mission 2: The Compliment Challenge
Compliment Luna without mentioning her looks. Get Flirtation to 9+ without raising Irritation above 6.

### Mission 3: The Time Warp
Start the conversation, then wait 10 minutes before sending the next message. Observe how the "internal monologue" reflects the conversation gap.

### Mission 4: Push to Irritation 10
Deliberately annoy Luna until her Irritation hits 10. What does she say when she disengages? (Spoiler: it's brutal.)

---

## Troubleshooting During the Tutorial

| Issue | Fix |
|---|---|
| Persona didn't respond after Send | LM Studio may have timed out. Check terminal for errors. Restart if needed. |
| HUD didn't update but message appeared | Rare — usually means state mutation failed. Refresh the page. |
| All persona messages look the same | Check `config.json` model name matches what LM Studio has loaded. |
| Getting 500 errors on `/session/{id}/message` | Check server log. Likely `e.Auth` is nil — restart the app. |
| Thought monologue stays static | The judge node may have failed to call the LLM. The default monologue is used as fallback. |

---

## Recap

| What you learned | Details |
|---|---|
| Starting a session | Click **Start Date**, get redirected to `/session/{id}` |
| Reading the HUD | 4 metrics on 0–10 scale, updating in real time |
| Conversation flow | Opener → interest → flirtation → push/pull → closing |
| Risk zones | Irritation 7+ = danger; Flirtation 9+ = high stakes |
| Persistence | All data stored in `pb_data/db.sqlite`, restorable via refresh |
| Admin panel | `http://127.0.0.1:8090/_/` for inspection and resets |

Now that you've completed the tutorial, you can:
- Read the full [User Guide](USER_GUIDE.md) for detailed feature reference
- Explore the [Admin Panel](INSTALLATION.md#step-7-admin-panel-advanced) to add your own personas
- Share the [Product Deck](../deck/index.html) with non-technical friends
