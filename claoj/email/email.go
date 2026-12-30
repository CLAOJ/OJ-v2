package email

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/CLAOJ/claoj/config"
)

// EmailData holds common template data
type EmailData struct {
	SiteName  string
	SiteURL   string
	Username  string
	Email     string
	Subject   string
	Body      string
	Link      string
	LinkText  string
	ValidFor  string
	IPAddress string
	Year      int
	Intro     string
	Notice    string
	LogoURL   string
}

// SendEmail sends an email using SMTP configuration
func SendEmail(to, subject, bodyHTML, bodyText string) error {
	cfg := config.C.Email

	if cfg.NoReply {
		log.Printf("email: no-reply mode, would send to %s subject: %s", to, subject)
		return nil
	}

	if cfg.SMTPHost == "" {
		return fmt.Errorf("email: SMTP host not configured")
	}

	from := (&mail.Address{Name: cfg.FromName, Address: cfg.FromEmail}).String()
	msg := buildMessage(from, to, subject, bodyHTML, bodyText)

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)

	// Try TLS connection
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName: cfg.SMTPHost,
	})
	if err != nil {
		return fmt.Errorf("email: failed to connect to SMTP: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, cfg.SMTPHost)
	if err != nil {
		return fmt.Errorf("email: failed to create SMTP client: %w", err)
	}
	defer client.Close()

	// Auth if credentials provided
	if cfg.SMTPUser != "" {
		auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("email: failed to authenticate: %w", err)
		}
	}

	// Set sender and recipient
	if err := client.Mail(cfg.FromEmail); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}

	// Send email body. The server accepts the message only when the data
	// writer closes, so that error is the delivery result.
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(msg); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("email: server rejected message: %w", err)
	}
	return client.Quit()
}

// buildMessage renders a multipart/alternative UTF-8 mail: both parts
// quoted-printable, an RFC 2047 subject, and the Date/Message-ID headers mail
// providers expect.
func buildMessage(from, to, subject, bodyHTML, bodyText string) []byte {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	domain := "localhost"
	if a, err := mail.ParseAddress(from); err == nil {
		if i := strings.LastIndex(a.Address, "@"); i >= 0 {
			domain = a.Address[i+1:]
		}
	}
	id := make([]byte, 12)
	rand.Read(id)
	hdr := "From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
		"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n" +
		"Message-ID: <" + hex.EncodeToString(id) + "@" + domain + ">\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=\"" + mw.Boundary() + "\"\r\n\r\n"
	out := bytes.NewBufferString(hdr)
	for _, p := range []struct{ ct, body string }{{"text/plain", bodyText}, {"text/html", bodyHTML}} {
		w, _ := mw.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {p.ct + "; charset=UTF-8"},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		qp := quotedprintable.NewWriter(w)
		qp.Write([]byte(p.body))
		qp.Close()
	}
	mw.Close()
	out.Write(buf.Bytes())
	return out.Bytes()
}

// SendVerificationEmail sends email verification email
func SendVerificationEmail(to, username, verifyLink string) error {
	site := config.C.Email.FromName
	return sendAction(to, "Verify your email - "+site, EmailData{
		Username: username,
		Intro:    "Thanks for registering on " + site + "! Confirm your email address to activate your account.",
		Link:     verifyLink,
		LinkText: "Verify Email",
		ValidFor: "24 hours",
		Notice:   "Didn't create an account? You can safely ignore this email.",
	})
}

// SendEmailChangeEmail notifies one side of a pending email change. The new
// address receives the confirmation link; the old address only gets a notice
// (v1's email_change_notify template carries no link).
func SendEmailChangeEmail(to, username, newEmail, link string, toNewAddress bool) error {
	site := config.C.Email.FromName
	d := EmailData{
		Username: username,
		Intro:    "A change of the email on your " + site + " account to " + newEmail + " was requested.",
		Notice:   "Didn't request it? Ignore this email; your current address stays in place.",
	}
	subject := "Email change requested - " + site
	if toNewAddress {
		subject = "Confirm your new email - " + site
		d.Link, d.LinkText, d.ValidFor = link, "Confirm Email Change", "24 hours"
	} else {
		// v1 notice: no link, no action required from the old address.
		d.Intro += " If this was you, no further action is required."
	}
	return sendAction(to, subject, d)
}

// SendPasswordResetEmail sends password reset email
func SendPasswordResetEmail(to, username, resetLink string) error {
	return sendAction(to, "Password reset request - "+config.C.Email.FromName, EmailData{
		Username: username,
		Intro:    "We received a request to reset the password for your account. Click the button below to choose a new one.",
		Link:     resetLink,
		LinkText: "Reset Password",
		ValidFor: "1 hour",
		Notice:   "Didn't request a password reset? You can safely ignore this email. Your password will remain unchanged.",
	})
}

// SendContestQuestion tells the organizers' mailbox of a contestant's question.
// In Vietnamese, as its readers are.
func SendContestQuestion(to, contest, username, question, link string) error {
	d := struct{ Contest, Username, Question, Link string }{contest, username, question, link}
	var html, text bytes.Buffer
	if err := questionHTML.Execute(&html, d); err != nil {
		return err
	}
	if err := questionText.Execute(&text, d); err != nil {
		return err
	}
	return SendEmail(to, "Câu hỏi mới trong kỳ thi "+contest+" - "+config.C.Email.FromName, html.String(), text.String())
}

var questionText = texttemplate.Must(texttemplate.New("text").Parse(`{{.Username}} hỏi trong kỳ thi {{.Contest}}:

{{.Question}}

Trả lời tại: {{.Link}}
`))

var questionHTML = template.Must(template.New("html").Parse(`<!DOCTYPE html>
<html lang="vi"><head><meta charset="UTF-8"></head>
<body style="font-family:Arial,sans-serif;font-size:15px;line-height:1.6;color:#212121;">
<p><strong>{{.Username}}</strong> hỏi trong kỳ thi <strong>{{.Contest}}</strong>:</p>
<p style="white-space:pre-wrap;padding:12px 14px;background:#f5f5f5;border-left:3px solid #009688;">{{.Question}}</p>
<p><a href="{{.Link}}">Trả lời câu hỏi</a></p>
</body></html>
`))

// SendNotice tells the administrators' mailbox that something waits for them. In
// Vietnamese, as its readers are.
func SendNotice(to, heading, link string, lines []string) error {
	d := struct {
		Heading, Link string
		Lines         []string
	}{heading, link, lines}
	var html, text bytes.Buffer
	if err := noticeHTML.Execute(&html, d); err != nil {
		return err
	}
	if err := noticeText.Execute(&text, d); err != nil {
		return err
	}
	return SendEmail(to, heading+" - "+config.C.Email.FromName, html.String(), text.String())
}

var noticeText = texttemplate.Must(texttemplate.New("text").Parse(`{{.Heading}}
{{range .Lines}}
{{.}}{{end}}

Xử lí tại: {{.Link}}
`))

var noticeHTML = template.Must(template.New("html").Parse(`<!DOCTYPE html>
<html lang="vi"><head><meta charset="UTF-8"></head>
<body style="font-family:Arial,sans-serif;font-size:15px;line-height:1.6;color:#212121;">
<p><strong>{{.Heading}}</strong></p>
{{range .Lines}}<p style="margin:4px 0;">{{.}}</p>
{{end}}<p><a href="{{.Link}}">Mở để xử lí</a></p>
</body></html>
`))

// sendAction fills the site fields, renders both parts and sends.
func sendAction(to, subject string, d EmailData) error {
	d.SiteName = config.C.Email.FromName
	d.SiteURL = strings.TrimRight(config.C.App.SiteFullURL, "/")
	d.LogoURL = d.SiteURL + "/static/claoj-logo-light.png"
	d.Year = time.Now().Year()

	var html, text bytes.Buffer
	if err := actionHTML.Execute(&html, d); err != nil {
		return err
	}
	if err := actionText.Execute(&text, d); err != nil {
		return err
	}
	return SendEmail(to, subject, html.String(), text.String())
}

var actionText = texttemplate.Must(texttemplate.New("text").Parse(`Hello {{.Username}},

{{.Intro}}
{{if .Link}}
{{.LinkText}}: {{.Link}}

This link expires in {{.ValidFor}}.
{{end}}
{{.Notice}}

- {{.SiteName}}
{{.SiteURL}}
`))

// Table layout + inline styles: Gmail/Outlook ignore <style> blocks, which
// is why the old template's button text rendered blue on teal.
var actionHTML = template.Must(template.New("html").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light">
<title>{{.SiteName}}</title>
</head>
<body style="margin:0;padding:0;background:#eceff1;">
<div style="display:none;max-height:0;overflow:hidden;opacity:0;">{{.Intro}}</div>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#eceff1;">
<tr><td align="center" style="padding:32px 12px;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="max-width:560px;background:#ffffff;border-radius:10px;overflow:hidden;border:1px solid #c8ccd0;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#212121;">
    <tr><td align="center" style="background:#263238;padding:26px 24px;">
      <a href="{{.SiteURL}}" style="text-decoration:none;"><img src="{{.LogoURL}}" width="150" alt="{{.SiteName}}" style="display:block;border:0;width:150px;height:auto;color:#ffffff;font-size:26px;font-weight:700;"></a>
    </td></tr>
    <tr><td style="padding:36px 36px 8px;">
      <h1 style="margin:0 0 16px;font-size:20px;line-height:1.3;font-weight:600;color:#212121;">Hello {{.Username}},</h1>
      <p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#37474f;">{{.Intro}}</p>
      {{if .Link}}
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center" style="margin:0 auto 24px;">
        <tr><td align="center" bgcolor="#009688" style="border-radius:6px;">
          <a href="{{.Link}}" target="_blank" style="display:inline-block;padding:13px 32px;font-size:15px;font-weight:600;color:#ffffff;text-decoration:none;border-radius:6px;">{{.LinkText}}</a>
        </td></tr>
      </table>
      <p style="margin:0 0 8px;font-size:13px;line-height:1.5;color:#546e7a;">Button not working? Copy and paste this link into your browser:</p>
      <p style="margin:0 0 20px;padding:10px 12px;background:#f5f5f5;border:1px solid #c8ccd0;border-radius:6px;font-family:Consolas,Menlo,monospace;font-size:12px;line-height:1.5;word-break:break-all;"><a href="{{.Link}}" style="color:#0288d1;text-decoration:none;">{{.Link}}</a></p>
      <p style="margin:0 0 24px;font-size:13px;color:#546e7a;">This link expires in <strong>{{.ValidFor}}</strong>.</p>
      {{end}}
      <p style="margin:0 0 28px;padding:12px 14px;background:#fff8e1;border-left:3px solid #ffa000;border-radius:4px;font-size:13px;line-height:1.5;color:#5d4037;">{{.Notice}}</p>
    </td></tr>
    <tr><td align="center" style="padding:20px 24px;background:#f5f5f5;border-top:1px solid #c8ccd0;font-size:12px;line-height:1.6;color:#78909c;">
      &copy; {{.Year}} {{.SiteName}} &middot; <a href="{{.SiteURL}}" style="color:#0288d1;text-decoration:none;">{{.SiteURL}}</a><br>
      This is an automated message, please do not reply.
    </td></tr>
  </table>
</td></tr>
</table>
</body>
</html>
`))
