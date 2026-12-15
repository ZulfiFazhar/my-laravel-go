<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Features

- **Public site**
  - Landing page, public blog posts at `/blog/{slug}`, and a custom error page.
  - SEO: per-post meta title and description, `/sitemap.xml`, and `/robots.txt`.
- **Authentication**
  - Register, log in, and log out, with session-based auth.
  - Password reset with a one-time code sent by email (hashed, expiring, with an attempt counter). With `MAIL_MAILER=log`, the email is written to the application log.
  - Profile page to update your name, email, and password.
- **Role-based access control**
  - Three roles: `admin`, `editor`, and `user`.
  - Admins and editors can open the dashboard. Only admins can manage users.
  - Editors can manage only their own posts. Admins can manage all posts.
- **Dashboard** (`/dashboard`)
  - Overview page.
  - Posts: create, edit, and delete, with draft and published status, slug, excerpt, and SEO fields.
  - Users: list users and change their roles (admin only).
- **Internationalization:** English and Indonesian, switchable from the UI. The choice is stored in the session, and both server and client have translations (`i18n/`, `resources/js/locales/`).
- **Dark mode:** light, dark, or system theme, remembered in the browser and applied before first paint to avoid a flash.
- **Frontend:** Inertia v3 with React 19, TypeScript, Tailwind CSS v4, and [shadcn/ui](https://ui.shadcn.com/) components, built with Vite Plus.
- **Backend:** PostgreSQL migrations, seeders, and factories; a Redis-backed queue; database-backed cache and sessions; and a JSON endpoint at `/api/version`.
- **Tests:** feature tests for auth, password reset, RBAC, the dashboard, locale switching, SEO, and the welcome page.

## Getting Started

This project is a Laravel for Go application with an Inertia + React + TypeScript + Tailwind CSS frontend. It includes authentication, role-based access (admin, editor, user), a public blog, a dashboard for managing posts and users, i18n, and SEO endpoints (`/sitemap.xml`, `/robots.txt`).

### Prerequisites

- [Go](https://go.dev/dl/) 1.27 or newer
- [Node.js](https://nodejs.org/) `^22.18.0`, `^24.11.0`, or `>=26.0.0` (required by Vite and the frontend tooling)
- [Bun](https://bun.sh/) 1.x, the default package manager and script runner
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose (for PostgreSQL and Redis)
- Optional: the [`laravel` CLI](https://laravel.com/go/docs/installation). Without it, replace `laravel <command>` with `go run . <command>`, and use `bun run dev` instead of `laravel dev`.

### Setup

1. **Install dependencies**

   ```bash
   go mod download
   bun install
   ```

2. **Create the environment file**

   ```bash
   cp .env.example .env
   laravel key:generate
   ```

   The defaults in `.env.example` match `compose.yaml`, so no other changes are needed for local development.

3. **Start PostgreSQL and Redis**

   ```bash
   docker compose up -d
   ```

   | Service    | Host port | Connection string                       |
   | ---------- | --------- | --------------------------------------- |
   | PostgreSQL | `2432`    | `postgres://postgres@127.0.0.1:2432/laravel` |
   | Redis      | `2379`    | `redis://127.0.0.1:2379`                |

4. **Run migrations and seed the database**

   ```bash
   laravel migrate
   laravel db:seed
   ```

   The seeder creates these users, plus two published sample posts:

   | Role   | Email                | Dashboard access       |
   | ------ | -------------------- | ---------------------- |
   | Admin  | `admin@example.com`  | Posts and users        |
   | Editor | `editor@example.com` | Posts                  |
   | User   | `test@example.com`   | None (public site only)|

   All seeded accounts use the password `password`. You can also register a new account at `/register`.

### Running the app

Start the Go server, the queue worker, and the Vite dev server together:

```bash
laravel dev
```

Then open <http://localhost:2170>. While it runs, saving a `.go` file, `go.mod`, `go.sum`, or `.env` rebuilds and restarts the server and queue worker and refreshes the browser. Frontend edits in `resources/` hot-reload through Vite.

`bun run dev` does the same thing and works without the `laravel` CLI. To run a single process on its own, use the individual scripts:

```bash
bun run dev:server   # Go server with live reload (Air)
bun run dev:queue    # queue worker (queue:work)
bun run dev:vite     # Vite dev server for the frontend
```

### Ports

| Port | Process                | What it is                                                                 |
| ---- | ---------------------- | -------------------------------------------------------------------------- |
| 2170 | Go application server  | The app itself. **Open this one in your browser.** (`SERVER_PORT` in `.env`) |
| 2173 | Vite dev server        | Serves frontend assets and hot module reloading. Pages load scripts and styles from it, so it is not meant to be opened directly. (`server.port` in `vite.config.ts`) |
| 2432 | PostgreSQL (Docker)    | Database                                                                   |
| 2379 | Redis (Docker)         | Queue backend (`REDIS_URL`)                                                |

### Common commands

| Task                         | Command                                      |
| ---------------------------- | -------------------------------------------- |
| List all app commands        | `laravel list`                               |
| List routes                  | `laravel route:list`                         |
| Migration status             | `laravel migrate:status`                     |
| Reset the database           | `laravel migrate:fresh` then `laravel db:seed` |
| Start dev processes          | `laravel dev`                                |
| Run Go tests                 | `go test ./...`                              |
| Run tests by name            | `go test ./tests/feature -run Posts`         |
| Vet / format Go              | `go vet ./...` / `gofmt -w .`                |
| Type-check the frontend      | `bun run types:check`                        |
| Lint / format the frontend   | `bun run check` / `bun run check:fix`        |

### Production build

```bash
bun run build        # or `bun run build:ssr` when INERTIA_SSR=true
go build -o app .
./app serve   # run migrations first: ./app migrate --force
```

Set `APP_ENV=production`, `APP_DEBUG=false`, a real `APP_KEY`, and production values for `DATABASE_URL`, `REDIS_URL`, and `MAIL_*` in `.env`. Run `./app queue:work` as a separate process to handle queued jobs, and `./app schedule:work` for scheduled tasks.

## Deployment with Dokploy

The repository includes a multi-stage `Dockerfile` (Vite build, Go build, then a small Alpine runtime running as a non-root user) and `dokploy.compose.yml`.

The compose file defines four services:

| Service     | Purpose                                                              |
| ----------- | -------------------------------------------------------------------- |
| `app`       | Runs `migrate --force`, then serves the app on port 8000. Has a health check on `/up`. |
| `queue`     | Runs `queue:work` against Redis.                                     |
| `scheduler` | Runs `schedule:work`.                                                |
| `postgres`  | PostgreSQL 17 with a persistent volume. Only reachable by the other services. |
| `redis`     | Redis 7 with persistence (AOF) and `noeviction`, so queued jobs are never dropped. Only reachable by the other services. |

Only `app` joins the external `dokploy-network`, so Traefik can route to it. Uploads and logs persist in the `app_storage` volume.

1. In Dokploy, create a **Compose** service from this repository and set the compose path to `./dokploy.compose.yml`.
2. In the **Environment** tab, set:

   | Variable            | Required | Description                                                      |
   | ------------------- | -------- | ---------------------------------------------------------------- |
   | `APP_KEY`           | yes      | Must be the full output of `laravel key:generate --show` (`base64:` followed by 44 characters). Without the CLI: `docker run --rm <image> ./app key:generate --show`. A key of any other length makes the app crash on start. |
   | `APP_URL`           | yes      | Public URL, e.g. `https://example.com`. Requests for other hosts are rejected with 400. |
   | `DB_PASSWORD`       | yes      | PostgreSQL password                                              |
   | `DB_USER`, `DB_NAME`| no       | Default `laravel`                                                |
   | `APP_NAME`          | no       | Default `Laravel Go`                                             |
   | `MAIL_MAILER`, `MAIL_FROM_ADDRESS`, `RESEND_API_KEY` | no | Default `MAIL_MAILER=log`. Set up a real mailer for password reset emails. |

3. In the **Domains** tab, add your domain for service `app` on port `8000`, with HTTPS enabled.
4. Deploy.

To build the image locally, run `docker build -t laravel-go .`.

## Project Structure

```text
.
├── main.go                 # Entry point: laravel.Run(bootstrap.Options())
├── bootstrap/app.go        # App options: routes, middleware, drivers, migrations, seeders, commands, jobs
├── internal/               # Backend application code (Go packages: laravel-go/internal/...)
│   ├── handlers/           #   Request handlers, one package per resource
│   │   ├── auth/           #     Login, register, logout, forgot and reset password
│   │   ├── blog/           #     Public blog post page
│   │   ├── dashboard/      #     Dashboard overview
│   │   ├── locale/         #     Language switching
│   │   ├── posts/          #     Dashboard post CRUD
│   │   ├── profile/        #     Profile edit and update
│   │   ├── seo/            #     sitemap.xml and robots.txt
│   │   ├── users/          #     User list and role updates
│   │   └── welcome/        #     Landing page
│   ├── models/             #   Models and their authorization abilities (User, Post, PasswordResetCode)
│   ├── services/           #   Application services, accessed via services.From(ctx)
│   ├── mail/               #   Mailables (password reset code)
│   ├── jobs/               #   Queued jobs
│   ├── events/             #   Application events
│   ├── listeners/          #   Event listeners
│   ├── commands/           #   Console commands and scheduled tasks
│   └── i18n/               #   Locale detection and T() helper
│       └── lang/           #     Server-side translations (en.json, id.json), embedded in the binary
├── routes/                 # Route definitions
│   ├── web.go              #   Web routes (public, auth, profile, dashboard)
│   ├── api.go              #   API routes (/version)
│   └── channels.go         #   Broadcast channels
├── database/
│   ├── migrations/         #   Forward-only schema migrations
│   ├── factories/          #   Model factories (User, Post)
│   ├── seeders/            #   Seed data (demo users and posts)
│   └── schema/             #   Schema definitions
├── resources/
│   ├── views/app.html      #   Root HTML template (includes the theme init script)
│   ├── css/app.css         #   Tailwind v4 entry and design tokens (light and dark)
│   ├── images/             #   Static images imported by pages
│   └── js/
│       ├── app.tsx         #     Inertia client entry
│       ├── pages/          #     Inertia pages (Auth, Blog, Dashboard, Profile, Welcome, Error)
│       ├── layouts/        #     PublicLayout and DashboardLayout
│       ├── components/     #     App components (LanguageSwitcher, ThemeSwitcher, SeoHead)
│       │   └── ui/         #       shadcn/ui primitives
│       ├── hooks/          #     use-translations, use-theme
│       ├── locales/        #     en.ts and id.ts translations
│       ├── lib/            #     Utilities
│       └── types/          #     Shared TypeScript types
├── tests/feature/          # Feature tests using tests.New(t)
├── public/                 # Public web root (favicon, built assets in public/build)
├── app                     # Compiled binary (go build -o app .), ignored by git
├── storage/                # Logs, sessions, and local file storage
├── compose.yaml            # PostgreSQL and Redis for local development
├── Dockerfile              # Multi-stage production image
├── dokploy.compose.yml     # Dokploy deployment (app, queue, scheduler, postgres)
├── .env.example            # Environment template
├── .air.toml               # Live-reload config for the dev server
├── vite.config.ts          # Vite Plus config (dev server on port 2173)
├── package.json            # Frontend dependencies and dev scripts
└── AGENTS.md               # Conventions for AI coding agents
```

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
