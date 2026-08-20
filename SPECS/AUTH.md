For V1, the sweet spot between frictionless local testing and HTMX compatibility is an Auto-Guest Cookie Session. You get real cookie-based auth so HTMX headers work seamlessly out of the box, without wasting dev time building registration forms.  Why Auto-Guest Auth Beats Mocking & Full LoginHTMX Compatibility: HTMX natively passes browser cookies on every hx-post request. If you try to mock user IDs using query params or custom headers, you’ll end up cluttering your HTMX forms with extra state-tracking boilerplate.  Zero Registration Friction: Building email/password forms and reset flows slows down V1 execution. An auto-guest session issues a genuine PocketBase token instantly, keeping your SQLite relationships clean and realistic.  The V1 Auto-Guest Auth Strategy1. The Auto-Guest Middleware
When a browser hits / or /session/new without an auth_token cookie, the Go server automatically checks for a local guest_v1 account in PocketBase's users collection (creating it on the fly if missing).  2. Cookie Issuance
The server generates a token via record.NewAuthToken(), writes the auth_token HTTP-only cookie to the response, and sets e.Auth = record.  3. HTMX Session Isolation
Your standard priority -5 auth hook reads the auth_token cookie on subsequent requests and resolves e.Auth. Every new date session links directly to e.Auth.Id, ensuring database queries stay properly scoped.  Agent Specification UpdatePass this instruction to your agent to execute the V1 auth setup:Markdown# V1 Auth Requirement: Auto-Guest Session (No Login Form Needed)

- Do NOT build registration or login HTML pages for V1.
- Register an HTTP middleware `EnsureGuestAuth` on the main router.
- Check for the `auth_token` cookie using `e.Request.Cookie("auth_token")`.
- If missing or invalid:
  1. Find or create a default user record in the `users` collection (`email: "guest@local.test"`).
  2. Generate a token using `record.NewAuthToken()`.
  3. Set an HTTP-only cookie named `auth_token` on the response (`SameSite: Lax`, `MaxAge: 7 days`).
  4. Assign the record to `e.Auth`.
- Ensure all session creation (`POST /session/new`) attaches `e.Auth.Id` to the session record.
