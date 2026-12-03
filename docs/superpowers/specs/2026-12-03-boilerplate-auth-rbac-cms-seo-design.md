# Starter Boilerplate Design: Auth, RBAC, Simple Dashboard, shadcn/ui, and SEO-Friendly Blog CMS

**Date:** 2026-12-03
**Status:** Approved
**Stack:** Laravel for Go (`go.laravel.com v0.1.1`), PostgreSQL, Inertia v3 + React 19 + TypeScript, Tailwind CSS v4, `shadcn/ui`

---

## 1. Intent & Why

Membangun **starter boilerplate general** berbasis Laravel for Go + Inertia React yang langsung siap pakai sebagai fondasi untuk berbagai proyek web (portfolio, blog, CMS, atau aplikasi internal). Boilerplate ini menyediakan fondasi yang bersih untuk autentikasi lengkap (termasuk reset password via kode verifikasi Gmail), kontrol akses berbasis role (RBAC) sederhana, dashboard admin/editor berbasis `shadcn/ui`, dan sistem blog CMS yang teroptimasi SEO melalui Inertia SSR.

---

## 2. Goals, Non-Goals, & Anti-Goals

### Goals
- **Auth lengkap:** Login, Register (otomatis mendapat role `user`), Logout, Edit Profile, dan Forgot Password menggunakan kode verifikasi (OTP 6 digit) yang dikirim melalui SMTP Gmail.
- **RBAC sederhana (Opsi 1):** Kolom `role` pada tabel `users` (`admin`, `editor`, `user`) dengan proteksi `auth.Ability` policy di backend Go serta penyesuaian UI di frontend.
- **Simple Dashboard (`shadcn/ui`):** Layout dashboard responsif dengan sidebar untuk **Overview**, **Posts** (kelola artikel blog), **Users** (khusus `admin`, kelola daftar user dan ubah role), dan **Profile**.
- **SEO-Friendly Blog CMS & Main Page:** Halaman utama menampilkan daftar artikel berstatus `published`, halaman detail artikel dengan URL `/blog/{slug}`, komponen `<SeoHead>` untuk meta tags (title, description, canonical, OpenGraph, Twitter Card) yang dirender SSR, serta endpoint dinamis `/sitemap.xml` dan `/robots.txt`.

### Non-Goals
- Manajemen role & permission dinamis berbasis tabel pivot (`roles`, `permissions`) di UI.
- Rich text WYSIWYG editor kompleks dengan upload/crop media ke S3/cloud storage (cukup editor Markdown atau textarea terstruktur yang bersih untuk boilerplate awal; upload gambar/media diserahkan ke pengembangan lanjutan).
- Multi-tenancy, komentar publik, atau analytics tracking pihak ketiga.

### Anti-Goals
- Mengandalkan pengecekan role hanya di frontend React tanpa validasi `auth.Ability` / middleware di backend Go.
- Mengekspos field sensitif (`password`, `remember_token`, kode OTP) ke props Inertia atau JSON response.
- Membuat duplikasi REST API terpisah untuk operasi dashboard padahal Inertia sudah menangani form submission, validasi, dan redirect secara native.

---

## 3. Constraints

- Mengikuti konvensi `go.laravel.com` (`bootstrap/app.go`, `routes/web.go`, `handlers/`, `models/`, `database/migrations/`, `tests/feature/`).
- Menggunakan Tailwind CSS v4 di `resources/css/app.css` (`@import 'tailwindcss';` dan `@theme`) tanpa `tailwind.config.js`.
- Inertia SSR sudah dikonfigurasi dasar (`serverHead: true` di `resources/js/app.tsx`, `{{.Head}}` di `resources/views/app.html`), sehingga seluruh halaman publik dan dashboard harus aman dirender di server (hindari akses `window`/`document` langsung saat render awal).
- Pengiriman email OTP Gmail menggunakan konfigurasi SMTP standar melalui environment variables (`MAIL_MAILER=smtp`, `MAIL_HOST=smtp.gmail.com`, `MAIL_PORT=587`, dll.) agar kredensial tidak pernah hardcoded.

---

## 4. Approaches Considered

1. **Pendekatan A — Server-Driven Inertia Penuh (Dipilih)**
   - Seluruh alur Auth, RBAC, CRUD Posts/Users, dan Forgot Password OTP ditangani oleh handler Go (`handlers/`) dan dirender melalui Inertia React.
   - `shadcn/ui` dipasang di `resources/js/components/ui/` dengan dua layout utama: `PublicLayout` dan `DashboardLayout`.
   - `sitemap.xml` dan `robots.txt` disajikan langsung oleh route Go.
   - *Trade-off:* Paling ringkas, tanpa duplikasi API client atau state management tambahan, dan SEO SSR bekerja optimal secara default.
2. **Pendekatan B — Hybrid Inertia SSR + REST JSON API**
   - Halaman publik menggunakan Inertia SSR, sedangkan aksi dashboard memanggil endpoint JSON di `routes/api.go`.
   - *Trade-off:* Menambah kompleksitas duplikasi handler, penanganan CSRF/error manual di frontend, yang tidak diperlukan untuk starter boilerplate web-first.

**Keputusan:** Menggunakan **Pendekatan A** karena paling selaras dengan arsitektur Laravel for Go + Inertia v3.

---

## 5. Architecture & Detailed Design

### 5.1 Database Schema & Migrations

1. **Extend `users` table (migration baru, forward-only):**
   - Tambah kolom `role` (`string`, default `'user'`, indexed). Nilai yang didukung: `admin`, `editor`, `user`.
2. **Tabel `password_reset_codes`:**
   - `id` (primary key)
   - `email` (string, indexed)
   - `code_hash` (string — menyimpan hash dari kode OTP 6 digit)
   - `expires_at` (timestamp — masa berlaku, misal 15 menit)
   - `attempts` (integer, default `0` — batas percobaan verifikasi, misal maks 5 kali)
   - `created_at` (timestamp)
3. **Tabel `posts`:**
   - `id` (primary key)
   - `user_id` (foreign key ke `users.id`, cascade/restrict sesuai konvensi)
   - `title` (string)
   - `slug` (string, unique)
   - `excerpt` (text, nullable)
   - `content` (text — konten artikel, misal Markdown/plain text)
   - `status` (string, default `'draft'` — `'draft'` | `'published'`)
   - `meta_title` (string, nullable — fallback ke `title`)
   - `meta_description` (string, nullable — fallback ke `excerpt`)
   - `published_at` (timestamp, nullable)
   - `created_at`, `updated_at` (timestamps)
4. **Seeder (`database/seeders/`):**
   - Membuat akun `admin` default (dan opsional contoh `editor` serta 1–2 contoh post `published`) agar boilerplate langsung bisa dicoba setelah migrasi.

### 5.2 Authentication & Forgot Password (Gmail OTP)

- **Routes (`routes/web.go`):**
  - Guest routes (redirect sesuai role jika sudah login: `admin`/`editor` ke `/dashboard`, `user` ke `/` — *keputusan desain*):
    - `GET /login`, `POST /login` (`.Name("login")`, rate-limited)
    - `GET /register`, `POST /register` (`.Name("register")`, rate-limited)
    - `GET /forgot-password`, `POST /forgot-password` (kirim kode OTP ke email, rate-limited)
    - `GET /reset-password`, `POST /reset-password` (verifikasi email + kode OTP 6 digit + password baru, rate-limited)
  - Authenticated routes (semua user login):
    - `POST /logout` (`.Name("logout")`)
    - `GET /profile`, `PATCH /profile` (ubah nama/email & password menggunakan `PublicLayout` — *keputusan desain*)
    - `POST /locale` (ganti preferensi bahasa session antara `en` dan `id`)
- **Alur Forgot Password via Gmail OTP:**
  1. User mengisi email di `/forgot-password`.
  2. Server selalu mengembalikan pesan sukses generik (mencegah user enumeration). Jika email terdaftar, server generate kode acak 6 digit, simpan hash-nya di `password_reset_codes` (hapus kode lama untuk email yang sama) dengan masa berlaku 15 menit, lalu kirim email via `mail` / queued job menggunakan konfigurasi SMTP Gmail.
  3. Di `/reset-password`, user memasukkan `email`, `code` (6 digit), `password`, dan `password_confirmation`.
  4. Server memvalidasi kode belum kedaluwarsa dan belum melebihi batas percobaan (`attempts < 5`). Jika valid, update password user (hashed), hapus record OTP, dan arahkan ke `/login` dengan flash status sukses.

### 5.3 RBAC & Authorization (`models/` & Middleware)

- **Model `User` (`models/user.go`):**
  - Field `Role string \`json:"role"\`` (konstanta: `RoleAdmin = "admin"`, `RoleEditor = "editor"`, `RoleUser = "user"`).
  - Policy functions (`auth.Ability[User]`):
    - `AccessDashboard(user *User)` → `admin` atau `editor`.
    - `ManageUsers(user *User)` → hanya `admin`.
    - `ManagePost(post *Post)` → `admin` boleh kelola semua post; `editor` boleh kelola post miliknya (atau semua post — ditetapkan di `models/post.go`: `admin` semua, `editor` miliknya sendiri sebagai default aman).
- **Inertia Shared Props (`bootstrap/app.go`):**
  - `share()` mengirim:
    - `auth.user`: `nil` untuk guest, atau struct ringkas `{ id, name, email, role }` untuk user login (tanpa `Password` / `RememberToken`).
    - `app.url` & `app.name` (untuk canonical URL & fallback SEO title).
    - `locale`: kode bahasa aktif (`"en"` default, atau `"id"` dari session/cookie).

### 5.4 Simple Dashboard & `shadcn/ui`

- **Setup `shadcn/ui`:**
  - Tambah `components.json`, utilitas `resources/js/lib/utils.ts` (`cn`), dependensi (`clsx`, `tailwind-merge`, `class-variance-authority`, `lucide-react`, `radix-ui` / `@radix-ui/*` sesuai komponen yang dipakai), serta CSS theme tokens `shadcn/ui` (mendukung light/dark mode) di `resources/css/app.css`.
  - Pasang komponen inti di `resources/js/components/ui/`: `button`, `input`, `label`, `card`, `badge`, `table`, `dialog`, `dropdown-menu`, `select`, `textarea`, `separator`, `avatar`, `alert` / `sonner` (toast).
- **Layouts (`resources/js/layouts/`):**
  - `PublicLayout.tsx`: Navbar bersih (logo/nama app, link ke Home/Blog, language switcher `EN/ID`, tombol Login/Register atau link ke Dashboard/Profile sesuai status auth) + Footer.
  - `DashboardLayout.tsx`: Sidebar responsif (mobile drawer + desktop sidebar, khusus `admin` & `editor`) yang memfilter menu berdasarkan `auth.user.role`:
    - **Overview** (`/dashboard`) — `admin`, `editor`
    - **Posts** (`/dashboard/posts`) — `admin`, `editor`
    - **Users** (`/dashboard/users`) — `admin` saja
    - **Profile** (`/profile`) — link ke halaman profil bersama
- **Halaman Dashboard (`resources/js/pages/Dashboard/`):**
  - `Index.tsx` (Overview): Ringkasan jumlah post (published/draft), total user (untuk admin), dan shortcut aksi cepat.
  - `Posts/Index.tsx`, `Posts/Create.tsx`, `Posts/Edit.tsx`: Tabel daftar artikel, filter status, form buat/edit artikel lengkap dengan tab/section SEO (`meta_title`, `meta_description`, `slug` otomatis dari judul dengan opsi edit manual, status `draft`/`published`).
  - `Users/Index.tsx`: Tabel user dengan kontrol ubah role (`admin`, `editor`, `user`) khusus `admin` (dengan proteksi agar admin tidak menurunkan role dirinya sendiri secara tidak sengaja).
- **Halaman Profile (`resources/js/pages/Profile/Edit.tsx`):**
  - Form update profil dan ganti password menggunakan `PublicLayout` (dapat diakses oleh semua role termasuk `user`).

### 5.6 Internationalization (i18n)

- **Bahasa Default & Didukung:** Default **English (`en`)**, dengan dukungan **Indonesian (`id`)** dan language switcher di navbar/layout (`POST /locale` menyimpan pilihan di session).
- **Cakupan Terjemahan:**
  - Frontend React: kamus terjemahan terstruktur (misal `resources/js/locales/en.ts` & `id.ts` + helper hook `useTranslations()`) yang membaca `locale` dari Inertia shared props (aman untuk SSR).
  - Backend Go: pesan flash, error validasi/otorisasi, dan template email OTP Gmail menggunakan `locale` aktif dari request/session.

### 5.5 Main Page, Blog Publik, & SEO Friendly

- **Public Routes (`routes/web.go`):**
  - `GET /` — Main page: hero section ringkas + daftar artikel `published` terbaru (pagination/limit).
  - `GET /blog/{slug}` — Halaman detail artikel `published` (return `404` jika tidak ditemukan atau masih `draft`, kecuali preview oleh author/admin jika diperlukan).
  - `GET /sitemap.xml` — XML sitemap dinamis berisi URL `/` dan seluruh `/blog/{slug}` yang `published` beserta `lastmod`.
  - `GET /robots.txt` — Mengizinkan indexing halaman publik, melarang `/dashboard`, `/login`, `/register`, `/forgot-password`, `/reset-password`, dan menunjuk ke `/sitemap.xml`.
- **Komponen `<SeoHead>` (`resources/js/components/SeoHead.tsx`):**
  - Menggunakan `<Head>` dari `@inertiajs/react` (terintegrasi dengan `serverHead: true` untuk SSR).
  - Mengatur `<title>`, `<meta name="description">`, `<link rel="canonical">`, OpenGraph (`og:title`, `og:description`, `og:type`, `og:url`), dan Twitter Card (`twitter:card`, `twitter:title`, `twitter:description`).
  - Halaman detail artikel dapat menyertakan JSON-LD `Article` schema secara bersih.

---

## 6. What's Left to the Builder

- Penentuan detail styling/copywriting pada halaman `Welcome` / Main Page dan template email HTML untuk kode OTP Gmail.
- Penentuan apakah rendering konten artikel di `/blog/{slug}` menggunakan parser Markdown ringan (misal `marked`/`react-markdown` atau server-side Go) atau HTML/prose terstruktur.
- Pengaturan nama paket handler spesifik di bawah `handlers/` (misal `handlers/auth/`, `handlers/dashboard/`, `handlers/posts/`, `handlers/users/`, `handlers/blog/`) sesuai konvensi resource-oriented `go.laravel.com`.
- Penulisan feature tests di `tests/feature/` untuk seluruh alur kritis: Auth, Forgot Password OTP (dengan mail fake), RBAC policy enforcement, CRUD Posts, dan endpoint `sitemap.xml`/`robots.txt`.
