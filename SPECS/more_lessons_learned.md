# Additional PocketBase Lessons Learned

## Auth Record Creation
- `core.NewRecord(collection)` takes a `*core.Collection`, NOT the return of `FindCollectionByNameOrId()` which returns `(*core.Collection, error)`. Must split error handling.
- `record.SetEmail()` and `record.SetPassword()` on Auth collection records auto-hash passwords on `Save()`.
- `record.NewAuthToken()` generates a valid auth token string for setting as HTTP-only cookies.
- `e.App.FindAuthRecordByEmail("users", email)` is the correct way to find existing guest users before creating one.

## Hook Handler Ordering
- Lower Priority numbers run first. PocketBase's built-in auth loader is at Priority -20.
- Custom auth loaders should be at Priority -5 to run after built-in but before route handlers.
- `e.Router.Bind(handler)` registers a hook handler on the router's middleware chain.
- Every handler MUST call `e.Next()` or the request pipeline halts.

## PocketBase Admin Auth Endpoint (v0.23+)
- The old `/api/admins/auth-with-password` endpoint was **removed** in PocketBase v0.23+.
- Superusers are now stored in the `_superusers` collection (type: auth).
- Correct auth endpoint: `POST /api/collections/_superusers/auth-with-password`
- Request body: `{"identity": "email", "password": "..."}`
- Response includes `token` and `record` fields.

## DaisyUI v5 CDN Import Order
Must be in this exact order:
1. `<link href="https://cdn.jsdelivr.net/npm/daisyui@5" rel="stylesheet" type="text/css" />`
2. `<script src="https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4"></script>`
3. `<link href="https://cdn.jsdelivr.net/npm/daisyui@5/themes.css" rel="stylesheet" type="text/css" />`
- Do NOT use `daisyui@5/daisyui.css` — the bare `daisyui@5` path is correct for v5.
- Do NOT use `tailwind.config.js` — Tailwind v4 uses `@tailwindcss/browser` for CDN.

## Record Operations
- `core.NewRecord(collection)` takes a `*core.Collection` directly, NOT the `(collection, error)` tuple returned by `FindCollectionByNameOrId()`. Must split them.
- Use `e.App.Save(record)` for both create and update (not a separate `Create()` method).
- `record.Set("field", value)` for setting field values before saving.
