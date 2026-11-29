package email

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
)

// The message must parse as a standard multipart/alternative mail whose parts
// decode back to exactly what was passed in (UTF-8 included), with the headers
// mail providers require (Date, Message-ID) and an RFC 2047 subject.
func TestBuildMessage_ParsesBack(t *testing.T) {
	html := "<p>Xin chào <b>bạn</b> = 100%</p>"
	text := "Xin chào bạn,\nLink: https://claoj.edu.vn/verify-email?token=a=b"
	raw := buildMessage("CLAOJ <noreply@claoj.edu.vn>", "u@example.com", "Xác minh email - CLAOJ", html, text)

	msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"Date", "Message-Id", "From", "To", "Mime-Version"} {
		if msg.Header.Get(h) == "" {
			t.Errorf("missing header %s", h)
		}
	}
	if subj, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); err != nil || subj != "Xác minh email - CLAOJ" {
		t.Errorf("subject = %q, %v", subj, err)
	}
	mt, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/alternative" {
		t.Fatalf("content-type %q %v", mt, err)
	}
	mr := multipart.NewReader(msg.Body, params["boundary"])
	want := map[string]string{"text/plain": text, "text/html": html}
	for {
		p, err := mr.NextPart() // decodes quoted-printable transparently
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		ct, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		body, _ := io.ReadAll(p)
		// Mail line breaks are CRLF on the wire.
		if got := strings.ReplaceAll(string(body), "\r\n", "\n"); got != want[ct] {
			t.Errorf("%s body = %q, want %q", ct, got, want[ct])
		}
		delete(want, ct)
	}
	if len(want) != 0 {
		t.Errorf("missing parts: %v", want)
	}
}

func TestActionHTML_LinkLogoAndInlineButton(t *testing.T) {
	var buf bytes.Buffer
	d := EmailData{SiteName: "CLAOJ", SiteURL: "https://claoj.edu.vn", LogoURL: "https://claoj.edu.vn/static/claoj-logo-light.png",
		Username: "u", Intro: "i", Link: "https://claoj.edu.vn/reset-password?token=ab", LinkText: "Reset Password", ValidFor: "1 hour", Notice: "n"}
	if err := actionHTML.Execute(&buf, d); err != nil {
		t.Fatal(err)
	}
	h := buf.String()
	for _, want := range []string{`src="https://claoj.edu.vn/static/claoj-logo-light.png"`, `>https://claoj.edu.vn/reset-password?token=ab</a>`, `color:#ffffff;text-decoration:none`} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %q", want)
		}
	}
}
