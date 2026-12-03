# Starter Boilerplate Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement a general-purpose starter boilerplate on Laravel for Go (`go.laravel.com v0.1.1`) featuring Auth (Login, Register, Logout, Profile, Forgot Password via Gmail OTP), RBAC (`admin`, `editor`, `user`), a `shadcn/ui` Dashboard with Blog CMS & User Management, i18n (`en` default + `id`), and an SEO-friendly SSR public main page & blog with `/sitemap.xml` and `/robots.txt`.

**Architecture:** Server-driven Inertia v3 monolith where Go handlers in `handlers/` own all auth, RBAC policy checks (`auth.Ability[models.User]`), OTP mail delivery, and SEO endpoints (`/sitemap.xml`, `/robots.txt`), passing typed props and active `locale` via `inertia.Middleware` `Share`. React 19 + TypeScript + `shadcn/ui` renders SSR-safe `PublicLayout` and `DashboardLayout` pages using `<SeoHead>` and shared i18n dictionaries.

**Tech Stack:** Go 1.27, `go.laravel.com v0.1.1`, PostgreSQL, Inertia v3 (`@inertiajs/react`), React 19, TypeScript, Tailwind CSS v4, `shadcn/ui`, Vite Plus (`vp`).

**Spec:** `docs/superpowers/specs/2026-12-03-boilerplate-auth-rbac-cms-seo-design.md`

## Global Constraints

- Follow `go.laravel.com v0.1.1` conventions and check installed framework docs at `/home/zulfi/go/pkg/mod/go.laravel.com@v0.1.1/docs` before using framework APIs.
- Keep `json:"-"` on `User.Password`, `User.RememberToken`, and never expose OTP codes or hashes in Inertia props or JSON.
- Use Tailwind CSS v4 in `resources/css/app.css` (`@import 'tailwindcss';` and `@theme`) — never create `tailwind.config.js`.
- Keep all pages SSR-safe (`serverHead: true` in `resources/js/app.tsx`); never access `window`/`document` during initial render.
- Default locale is `"en"` with `"id"` supported; all UI copy, backend validation/flash messages, and OTP emails respect the active session locale.
- Role redirects & profile access: `admin`/`editor` redirect to `/dashboard` on auth/guest-route redirect and use `DashboardLayout`; `user` redirects to `/` and uses `/profile` under `PublicLayout`.

## Review Focus

- **Self-demotion lock-out:** An `admin` attempting to change their own `role` to `editor` or `user` via `PATCH /dashboard/users/{id}` must be rejected with a validation/authorization error so the system cannot lose its last admin.
- **OTP brute-force & expiry:** Submitting an expired OTP (>15 min) or >=5 wrong attempts on `POST /reset-password` must fail without resetting the password, and incrementing `attempts` on each wrong code must be persisted.
- **Draft post leakage:** Requesting `GET /blog/{slug}` or `GET /sitemap.xml` must never return `draft` posts to guests or non-authorized users (return `404` on `/blog/{slug}` and omit from `sitemap.xml`).
- **Cross-author post tampering:** An `editor` attempting to edit, update, or delete another user's post must receive `403`/`404` via `ManagePost` policy, while `admin` can manage any post.
- **SSR hydration & i18n:** Switching locale via `POST /locale` must persist in session and reflect on both subsequent Inertia renders and backend flash/validation messages without `window` usage on initial render.

---

### Task 1: Database Migrations, Models, RBAC Policies & Seeders

**Files:**
- Create: `database/migrations/0001_01_01_000003_add_role_to_users_table.go`
- Create: `database/migrations/0001_01_01_000004_create_password_reset_codes_table.go`
- Create: `database/migrations/0001_01_01_000005_create_posts_table.go`
- Modify: `database/migrations/migrations.go`
- Modify: `models/user.go`
- Create: `models/password_reset_code.go`
- Create: `models/post.go`
- Create: `database/factories/post_factory.go`
- Modify: `database/factories/user_factory.go` (check existing factory first)
- Modify: `database/seeders/seeders.go`
- Test: `tests/feature/rbac_models_test.go`

**Interfaces:**
- Produces in `models`:
  - Constants: `RoleAdmin = "admin"`, `RoleEditor = "editor"`, `RoleUser = "user"`, `PostStatusDraft = "draft"`, `PostStatusPublished = "published"`
  - `User.Role string \`json:"role"\``
  - `UserSummary` struct (`ID int64`, `Name string`, `Email string`, `Role string`)
  - Policies: `AccessDashboard() auth.Ability[User]`, `ManageUsers() auth.Ability[User]`, `ManagePost(post *Post) auth.Ability[User]`
  - `Post` struct & `PasswordResetCode` struct matching migration columns.

- [ ] **Step 1: Inspect existing `database/factories/` and `go.laravel.com` database/auth docs**

Run: `ls database/factories` and read `/home/zulfi/go/pkg/mod/go.laravel.com@v0.1.1/docs/authorization.md` and `migrations.md`.

- [ ] **Step 2: Write the failing test in `tests/feature/rbac_models_test.go`**

Test `AccessDashboard`, `ManageUsers`, and `ManagePost` abilities for `admin`, `editor`, and `user` roles (including `editor` owning vs not owning a `Post`), plus `Post` creation and migration schema.

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./tests/feature -run TestRBACPolicies`
Expected: FAIL (undefined symbols `RoleAdmin`, `AccessDashboard`, `Post`, etc.)

- [ ] **Step 4: Add migrations and register in `database/migrations/migrations.go`**

- `0001_01_01_000003_add_role_to_users_table.go`: add `role` string (default `'user'`, indexed).
- `0001_01_01_000004_create_password_reset_codes_table.go`: `id`, `email` (indexed), `code_hash`, `expires_at`, `attempts` (default `0`), `created_at`.
- `0001_01_01_000005_create_posts_table.go`: `id`, `user_id` (FK `users.id`), `title`, `slug` (unique), `excerpt` (nullable), `content`, `status` (default `'draft'`), `meta_title` (nullable), `meta_description` (nullable), `published_at` (nullable), `timestamps`.

- [ ] **Step 5: Update `models/user.go` and create `models/post.go`, `models/password_reset_code.go`**

Implement structs, role constants, `UserSummary`, `AccessDashboard`, `ManageUsers`, and `ManagePost`.

- [ ] **Step 6: Update factories and `database/seeders/seeders.go`**

Seed default `admin` (`admin@example.com`), `editor` (`editor@example.com`), `user` (`test@example.com`), and 2 sample `published` posts.

- [ ] **Step 7: Run tests and verify pass**

Run: `go test ./tests/feature -run TestRBACPolicies`
Expected: PASS

---

### Task 2: Backend i18n & Inertia Shared Props

**Files:**
- Create: `i18n/i18n.go`
- Create: `handlers/locale/locale.go`
- Modify: `bootstrap/app.go`
- Modify: `routes/web.go`
- Test: `tests/feature/locale_test.go`

**Interfaces:**
- Produces in `i18n`:
  - `DefaultLocale = "en"`
  - `SupportedLocales = []string{"en", "id"}`
  - `Normalize(loc string) string`
  - `FromRequest(r *web.Request) string`
  - `T(locale, key string, args ...any) string`
- Produces route: `POST /locale` (`.Name("locale.update")`)

- [ ] **Step 1: Write the failing test in `tests/feature/locale_test.go`**

Test:
- Default Inertia shared prop `locale` is `"en"`.
- `POST /locale` with `{"locale": "id"}` stores `"id"` in session and subsequent `GET /` has `locale` prop `"id"`.
- Invalid locale falls back to `"en"`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestLocaleSwitching`
Expected: FAIL

- [ ] **Step 3: Implement `i18n/i18n.go`, `handlers/locale/locale.go`, wire `POST /locale` in `routes/web.go`, and update `share()` in `bootstrap/app.go`**

`share(r *web.Request)` must return:
- `"name"`: `config.From(r).App.Name`
- `"appUrl"`: `config.From(r).App.URL`
- `"status"`: `r.Session().Get("status")`
- `"locale"`: `i18n.FromRequest(r)`
- `"auth"`: `map[string]any{"user": userSummary}` (`nil` when guest)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tests/feature -run TestLocaleSwitching`
Expected: PASS

---

### Task 3: Auth Handlers (Login, Register, Logout, Profile)

**Files:**
- Create: `handlers/auth/login.go`
- Create: `handlers/auth/register.go`
- Create: `handlers/auth/logout.go`
- Create: `handlers/profile/profile.go`
- Modify: `routes/web.go`
- Test: `tests/feature/auth_test.go`

**Interfaces:**
- Consumes: `models.User`, `models.CurrentUser`, `i18n.T`, `i18n.FromRequest`
- Produces routes in `routes/web.go`:
  - `GET /login`, `POST /login` (`.Name("login")`)
  - `GET /register`, `POST /register` (`.Name("register")`)
  - `POST /logout` (`.Name("logout")`)
  - `GET /profile`, `PATCH /profile` (`.Name("profile.edit")`, `.Name("profile.update")`)

- [ ] **Step 1: Read `/home/zulfi/go/pkg/mod/go.laravel.com@v0.1.1/docs/authentication.md` and `validation.md`**

Verify exact `auth.Attempt` / `auth.Login` / `auth.Logout` / rate-limiting APIs.

- [ ] **Step 2: Write failing tests in `tests/feature/auth_test.go`**

Test:
- `GET /login` and `GET /register` render `Auth/Login` and `Auth/Register`.
- `POST /register` creates user with `role = "user"`, logs in, redirects to `/`.
- `POST /login` redirects `admin`/`editor` to `/dashboard` and `user` to `/`; invalid credentials return validation error.
- `POST /logout` logs out and redirects to `/`.
- `GET /profile` and `PATCH /profile` require auth, allow updating `name`, `email`, and optional `password` (with `current_password` check).

- [ ] **Step 3: Run tests to verify failure**

Run: `go test ./tests/feature -run TestAuth`
Expected: FAIL

- [ ] **Step 4: Implement `handlers/auth/{login,register,logout}.go`, `handlers/profile/profile.go`, and register routes with guest/auth middleware and rate limiting**

- [ ] **Step 5: Run tests to verify pass**

Run: `go test ./tests/feature -run TestAuth`
Expected: PASS

---

### Task 4: Forgot Password via Gmail OTP

**Files:**
- Create: `handlers/auth/forgot_password.go`
- Create: `handlers/auth/reset_password.go`
- Create: `mail/password_reset_code.go`
- Modify: `routes/web.go`
- Test: `tests/feature/password_reset_test.go`

**Interfaces:**
- Consumes: `models.PasswordResetCode`, `models.User`, `i18n.T`
- Produces routes:
  - `GET /forgot-password`, `POST /forgot-password` (`.Name("password.request")`, `.Name("password.email")`)
  - `GET /reset-password`, `POST /reset-password` (`.Name("password.reset")`, `.Name("password.update")`)

- [ ] **Step 1: Read `/home/zulfi/go/pkg/mod/go.laravel.com@v0.1.1/docs/mail.md` and `passwords.md`**

Verify exact `mail.Send` and `mailtest.New` APIs.

- [ ] **Step 2: Write failing tests in `tests/feature/password_reset_test.go`**

Using `mailtest.New`:
- `POST /forgot-password` with existing email creates hashed 6-digit OTP in `password_reset_codes` (15m expiry) and queues/sends mail via `mailtest`; unknown email still returns generic success flash without sending mail.
- `POST /reset-password` with valid email + 6-digit code + matching new password updates user password, deletes OTP record, and redirects to `/login`.
- Wrong code increments `attempts` and fails; after 5 failed attempts or >15 minutes expiry, reset is rejected.

- [ ] **Step 3: Run tests to verify failure**

Run: `go test ./tests/feature -run TestPasswordReset`
Expected: FAIL

- [ ] **Step 4: Implement `mail/password_reset_code.go`, `handlers/auth/forgot_password.go`, `handlers/auth/reset_password.go`, and wire routes**

- [ ] **Step 5: Run tests to verify pass**

Run: `go test ./tests/feature -run TestPasswordReset`
Expected: PASS

---

### Task 5: Dashboard & RBAC Handlers (Overview, Posts CMS, Users Management)

**Files:**
- Create: `handlers/dashboard/dashboard.go`
- Create: `handlers/posts/posts.go`
- Create: `handlers/users/users.go`
- Modify: `routes/web.go`
- Test: `tests/feature/dashboard_test.go`

**Interfaces:**
- Consumes: `models.AccessDashboard`, `models.ManageUsers`, `models.ManagePost`, `models.Post`, `models.User`
- Produces routes under `/dashboard` (auth + `AccessDashboard` middleware):
  - `GET /dashboard` (`dashboard.Show`)
  - `GET /dashboard/posts` (`posts.Index`), `GET /dashboard/posts/create` (`posts.Create`), `POST /dashboard/posts` (`posts.Store`), `GET /dashboard/posts/{id}/edit` (`posts.Edit`), `PATCH /dashboard/posts/{id}` (`posts.Update`), `DELETE /dashboard/posts/{id}` (`posts.Destroy`)
  - `GET /dashboard/users` (`users.Index`), `PATCH /dashboard/users/{id}` (`users.Update`) — additionally guarded by `models.ManageUsers`

- [ ] **Step 1: Write failing tests in `tests/feature/dashboard_test.go`**

Test:
- Guest accessing `/dashboard` redirects to `/login`; `role: user` receives `403`.
- `admin` and `editor` can access `/dashboard` and `/dashboard/posts`.
- `editor` can create/edit/delete their own post, but gets `403` when editing/deleting another user's post; `admin` can manage any post.
- Slug uniqueness & auto-generation from `title` when `slug` is omitted.
- `admin` can list users and update another user's role; `editor` gets `403` on `/dashboard/users`; `admin` attempting to demote their own role gets validation error.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./tests/feature -run TestDashboard`
Expected: FAIL

- [ ] **Step 3: Implement `handlers/dashboard/dashboard.go`, `handlers/posts/posts.go`, `handlers/users/users.go`, and wire routes**

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./tests/feature -run TestDashboard`
Expected: PASS

---

### Task 6: Public Blog, Main Page & SEO Endpoints

**Files:**
- Modify: `handlers/welcome/welcome.go`
- Create: `handlers/blog/blog.go`
- Create: `handlers/seo/seo.go`
- Modify: `routes/web.go`
- Modify: `tests/feature/welcome_test.go`
- Create: `tests/feature/seo_test.go`

**Interfaces:**
- Produces routes:
  - `GET /` (`welcome.Show` — renders `Welcome` with published posts list & pagination/limit)
  - `GET /blog/{slug}` (`blog.Show` — renders `Blog/Show` for `published` post, `404` for `draft` or missing)
  - `GET /sitemap.xml` (`seo.Sitemap` — `application/xml` with `/` and all `published` `/blog/{slug}`)
  - `GET /robots.txt` (`seo.Robots` — `text/plain` disallowing `/dashboard`, `/login`, `/register`, `/forgot-password`, `/reset-password`, `/profile`, and linking `Sitemap: ...`)

- [ ] **Step 1: Write failing tests in `tests/feature/welcome_test.go` and `tests/feature/seo_test.go`**

Test:
- `GET /` renders `Welcome` with only `published` posts.
- `GET /blog/{slug}` returns `200` for `published` post and `404` for `draft` post.
- `GET /sitemap.xml` returns XML containing `published` post URLs and omitting `draft` post URLs.
- `GET /robots.txt` returns expected `Disallow` rules and `Sitemap:` line.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./tests/feature -run "TestTheWelcomePageRenders|TestSEO"`
Expected: FAIL

- [ ] **Step 3: Update `handlers/welcome/welcome.go` and implement `handlers/blog/blog.go`, `handlers/seo/seo.go`, and routes**

- [ ] **Step 4: Run tests to verify pass**

Run: `go test ./tests/feature -run "TestTheWelcomePageRenders|TestSEO"`
Expected: PASS

---

### Task 7: Frontend Foundation — `shadcn/ui`, Tailwind v4 Tokens, i18n & Layouts

**Files:**
- Modify: `package.json`
- Create: `components.json`
- Modify: `resources/css/app.css`
- Create: `resources/js/lib/utils.ts`
- Create: `resources/js/types/index.ts`
- Create: `resources/js/locales/en.ts`
- Create: `resources/js/locales/id.ts`
- Create: `resources/js/hooks/use-translations.ts`
- Create: `resources/js/components/SeoHead.tsx`
- Create: `resources/js/components/ui/*` (Button, Input, Label, Card, Badge, Table, Dialog, DropdownMenu, Select, Textarea, Separator, Avatar, Alert)
- Create: `resources/js/layouts/PublicLayout.tsx`
- Create: `resources/js/layouts/DashboardLayout.tsx`

- [ ] **Step 1: Install `shadcn/ui` dependencies**

Run: `npm install clsx tailwind-merge class-variance-authority lucide-react radix-ui` (or `@radix-ui/react-*` matching `components.json` style).

- [ ] **Step 2: Configure `components.json`, `resources/css/app.css` (Tailwind v4 `@theme` + CSS variables for light/dark), and `resources/js/lib/utils.ts`**

- [ ] **Step 3: Add `shadcn/ui` components under `resources/js/components/ui/`**

- [ ] **Step 4: Create `resources/js/types/index.ts`, `resources/js/locales/{en,id}.ts`, `resources/js/hooks/use-translations.ts`, and `resources/js/components/SeoHead.tsx`**

- [ ] **Step 5: Create `PublicLayout.tsx` and `DashboardLayout.tsx` (SSR-safe, responsive sidebar, role-filtered nav, EN/ID switcher via `POST /locale`)**

- [ ] **Step 6: Verify TypeScript & lint**

Run: `npm run types:check && npm run check`
Expected: PASS with 0 errors.

---

### Task 8: Frontend Pages — Auth, Profile, Dashboard & Public Blog/Main Page

**Files:**
- Create: `resources/js/pages/Auth/Login.tsx`
- Create: `resources/js/pages/Auth/Register.tsx`
- Create: `resources/js/pages/Auth/ForgotPassword.tsx`
- Create: `resources/js/pages/Auth/ResetPassword.tsx`
- Create: `resources/js/pages/Profile/Edit.tsx`
- Create: `resources/js/pages/Dashboard/Index.tsx`
- Create: `resources/js/pages/Dashboard/Posts/Index.tsx`
- Create: `resources/js/pages/Dashboard/Posts/Create.tsx`
- Create: `resources/js/pages/Dashboard/Posts/Edit.tsx`
- Create: `resources/js/pages/Dashboard/Users/Index.tsx`
- Modify: `resources/js/pages/Welcome.tsx`
- Create: `resources/js/pages/Blog/Show.tsx`

- [ ] **Step 1: Implement Auth pages (`Login`, `Register`, `ForgotPassword`, `ResetPassword`) and `Profile/Edit.tsx`**

Use Inertia `<Form>` / `useForm`, `shadcn/ui` components, `<SeoHead>`, and `useTranslations()`.

- [ ] **Step 2: Implement Dashboard pages (`Dashboard/Index`, `Posts/{Index,Create,Edit}`, `Users/Index`)**

Include status filter, auto-slug helper on `Posts/Create`, SEO fields (`meta_title`, `meta_description`), and role selector on `Users/Index` (disabled for self).

- [ ] **Step 3: Update `Welcome.tsx` and create `Blog/Show.tsx`**

`Welcome.tsx` uses `PublicLayout` + `<SeoHead>` and renders published posts grid/list; `Blog/Show.tsx` renders full article with `<SeoHead>` (canonical, OpenGraph, Twitter Card, JSON-LD `Article`).

- [ ] **Step 4: Run full backend & frontend verification**

Run:
- `go vet ./...`
- `go test ./...`
- `npm run types:check`
- `npm run check`
- `npm run build:ssr`
Expected: All checks and tests PASS cleanly.
