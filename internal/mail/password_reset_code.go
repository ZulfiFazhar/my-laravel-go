package mail

import (
	"fmt"
	"html"

	laravelmail "go.laravel.com/mail"

	"laravel-go/internal/i18n"
)

type PasswordResetCode struct {
	Name   string
	Code   string
	Locale string
}

func (m PasswordResetCode) Build() laravelmail.Message {
	loc := i18n.Normalize(m.Locale)
	subject := i18n.T(loc, "mail.reset_code_subject")
	greeting := i18n.T(loc, "mail.reset_code_greeting", m.Name)
	intro := i18n.T(loc, "mail.reset_code_intro")
	expiry := i18n.T(loc, "mail.reset_code_expiry")
	ignore := i18n.T(loc, "mail.reset_code_ignore")

	htmlBody := fmt.Sprintf(
		`<div style="font-family:sans-serif;max-width:520px;margin:0 auto;padding:24px;color:#111827;">
<h2 style="margin:0 0 16px;font-size:20px;">%s</h2>
<p style="margin:0 0 12px;">%s</p>
<p style="margin:0 0 20px;">%s</p>
<div style="margin:0 0 20px;padding:16px;background:#f3f4f6;border-radius:8px;text-align:center;font-size:28px;font-weight:700;letter-spacing:6px;">%s</div>
<p style="margin:0 0 12px;color:#4b5563;font-size:14px;">%s</p>
<p style="margin:0;color:#6b7280;font-size:13px;">%s</p>
</div>`,
		html.EscapeString(subject),
		html.EscapeString(greeting),
		html.EscapeString(intro),
		html.EscapeString(m.Code),
		html.EscapeString(expiry),
		html.EscapeString(ignore),
	)

	textBody := fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s\n\n%s", greeting, intro, m.Code, expiry, ignore)

	return laravelmail.Message{
		Subject: subject,
		HTML:    htmlBody,
		Text:    textBody,
	}
}
