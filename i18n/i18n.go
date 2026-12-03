package i18n

import (
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/web"
)

const DefaultLocale = "en"

var SupportedLocales = []string{"en", "id"}

var translations = map[string]map[string]string{
	"en": {
		"locale.updated":           "Language updated.",
		"auth.failed":              "These credentials do not match our records.",
		"auth.throttle":            "Too many login attempts. Please try again in %d seconds.",
		"auth.password_updated":    "Your password has been updated.",
		"auth.reset_sent":          "If an account exists for that email, we have sent a reset code.",
		"auth.reset_invalid":       "The verification code is invalid or has expired.",
		"auth.unverified":          "Please verify your email address before continuing.",
		"mail.reset_code_subject":  "Your Password Reset Code",
		"mail.reset_code_greeting": "Hello %s,",
		"mail.reset_code_intro":    "Use the following 6-digit verification code to reset your password:",
		"mail.reset_code_expiry":   "This code will expire in 15 minutes.",
		"mail.reset_code_ignore":   "If you did not request a password reset, you can safely ignore this email.",
		"posts.created":            "Post created.",
		"posts.updated":            "Post updated.",
		"posts.deleted":            "Post deleted.",
		"users.updated":            "User role updated.",
		"users.cannot_demote_self": "You cannot demote your own role.",
	},
	"id": {
		"locale.updated":           "Bahasa berhasil diperbarui.",
		"auth.failed":              "Email atau kata sandi tidak cocok dengan data kami.",
		"auth.throttle":            "Terlalu banyak percobaan masuk. Silakan coba lagi dalam %d detik.",
		"auth.password_updated":    "Kata sandi Anda telah diperbarui.",
		"auth.reset_sent":          "Jika akun dengan email tersebut terdaftar, kami telah mengirimkan kode reset.",
		"auth.reset_invalid":       "Kode verifikasi tidak valid atau telah kedaluwarsa.",
		"auth.unverified":          "Silakan verifikasi alamat email Anda sebelum melanjutkan.",
		"mail.reset_code_subject":  "Kode Reset Kata Sandi Anda",
		"mail.reset_code_greeting": "Halo %s,",
		"mail.reset_code_intro":    "Gunakan kode verifikasi 6 digit berikut untuk mereset kata sandi Anda:",
		"mail.reset_code_expiry":   "Kode ini berlaku selama 15 menit.",
		"mail.reset_code_ignore":   "Jika Anda tidak meminta reset kata sandi, abaikan email ini.",
		"posts.created":            "Artikel berhasil dibuat.",
		"posts.updated":            "Artikel berhasil diperbarui.",
		"posts.deleted":            "Artikel berhasil dihapus.",
		"users.updated":            "Peran pengguna berhasil diperbarui.",
		"users.cannot_demote_self": "Anda tidak dapat menurunkan peran Anda sendiri.",
	},
}

func Normalize(loc string) string {
	normalized := strings.ToLower(strings.TrimSpace(loc))
	if slices.Contains(SupportedLocales, normalized) {
		return normalized
	}
	return DefaultLocale
}

func FromRequest(r *web.Request) string {
	if r != nil && r.HasSession() {
		if loc, ok := r.Session().Value[string]("locale"); ok {
			return Normalize(loc)
		}
	}
	return DefaultLocale
}

func T(locale, key string, args ...any) string {
	loc := Normalize(locale)

	msg, ok := translations[loc][key]
	if !ok {
		msg, ok = translations[DefaultLocale][key]
		if !ok {
			return key
		}
	}

	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}
