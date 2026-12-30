// Package notify posts short administrative notifications to external chats
// (currently a Discord webhook for new tickets and creator replies).
//
// Ticket messages are best-effort: a notification failure must never fail the
// request that triggered it, so errors are logged instead of returned.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/config"
)

const (
	// Discord embed limits (title 256, description 4096); we stay well under
	// the description limit to keep previews readable.
	maxTitleRunes       = 256
	maxDescriptionRunes = 1000

	// notifyTimeout caps a whole webhook round-trip (context and client both,
	// so the goroutine can never outlive the budget).
	notifyTimeout = 5 * time.Second

	colorNew   = 0x5865F2 // blurple
	colorReply = 0x57F287 // green
)

// TicketEvent is one ticket notification: Kind is "new" or "reply".
type TicketEvent struct {
	Kind     string
	TicketID uint
	Title    string
	Author   string
	Body     string
}

// discordPayload is the subset of the Discord webhook body we send.
type discordPayload struct {
	Embeds          []discordEmbed  `json:"embeds"`
	AllowedMentions discordMentions `json:"allowed_mentions"`
}

type discordEmbed struct {
	Title       string        `json:"title"`
	URL         string        `json:"url"`
	Author      discordAuthor `json:"author,omitzero"`
	Description string        `json:"description"`
	Color       int           `json:"color"`
}

type discordAuthor struct {
	Name string `json:"name"`
}

// discordMentions suppresses every mention so a ticket body containing
// @everyone cannot ping the channel.
type discordMentions struct {
	Parse []string `json:"parse"`
}

// NotifyTicket posts ev to the configured Discord webhook. It returns
// immediately; the request runs in the background and failures are logged.
func NotifyTicket(ev TicketEvent) {
	webhookURL := strings.TrimSpace(config.C.Notify.DiscordTicketWebhook)
	if webhookURL == "" {
		return
	}
	siteURL := config.C.App.SiteFullURL

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
		defer cancel()
		if err := postTicket(ctx, webhookURL, siteURL, ev); err != nil {
			log.Printf("notify: discord ticket %s #%d: %v", ev.Kind, ev.TicketID, err)
		}
	}()
}

// markdownEscaper keeps text of users from becoming links or formatting.
var markdownEscaper = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "`", "\\`", "|", `\|`,
	">", `\>`, "#", `\#`, "[", `\[`, "]", `\]`, "(", `\(`, ")", `\)`, "<", `\<`)

// PostNotice posts a message to the administrators to the channel of the tickets,
// and waits for the answer. Without a webhook it does nothing.
func PostNotice(heading, link string, lines []string) error {
	webhookURL := strings.TrimSpace(config.C.Notify.DiscordTicketWebhook)
	ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
	defer cancel()
	return post(ctx, webhookURL, discordPayload{
		Embeds: []discordEmbed{{
			Title:       truncate(markdownEscaper.Replace(heading), maxTitleRunes),
			URL:         link,
			Description: truncate(markdownEscaper.Replace(strings.Join(lines, "\n")), maxDescriptionRunes),
			Color:       colorNew,
		}},
		AllowedMentions: discordMentions{Parse: []string{}},
	})
}

// postTicket sends ev synchronously, so callers (and tests) can observe errors.
func postTicket(ctx context.Context, webhookURL, siteURL string, ev TicketEvent) error {
	return post(ctx, webhookURL, buildPayload(siteURL, ev))
}

// post sends the payload. Errors must never mention webhookURL: its path is the
// webhook token.
func post(ctx context.Context, webhookURL string, payload discordPayload) error {
	if webhookURL == "" {
		return nil
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", redactURL(err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", redactURL(err))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: notifyTimeout}).Do(req)
	if err != nil {
		return fmt.Errorf("post: %w", redactURL(err))
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("webhook returned %s", resp.Status)
	}
	return nil
}

// redactURL unwraps *url.Error down to its cause, because url.Error's message
// quotes the full URL and the webhook path carries the token.
func redactURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}

// buildPayload renders one embed for ev. The title prefix survives truncation
// because it is prepended after the ticket title is cut.
func buildPayload(siteURL string, ev TicketEvent) discordPayload {
	prefix, color := "New ticket", colorNew
	if ev.Kind == "reply" {
		prefix, color = "Reply on ticket", colorReply
	}

	// The prefix is at the front, so truncating the whole string keeps
	// "New ticket #12: …" readable.
	title := truncate(fmt.Sprintf("%s #%d: %s", prefix, ev.TicketID, ev.Title), maxTitleRunes)

	return discordPayload{
		Embeds: []discordEmbed{{
			Title:       title,
			URL:         strings.TrimRight(siteURL, "/") + fmt.Sprintf("/admin/tickets/%d", ev.TicketID),
			Author:      discordAuthor{Name: ev.Author},
			Description: truncate(ev.Body, maxDescriptionRunes),
			Color:       color,
		}},
		AllowedMentions: discordMentions{Parse: []string{}},
	}
}

// truncate cuts s to at most n runes, marking a cut with an ellipsis (so the
// result is at most n runes long, including the ellipsis).
func truncate(s string, n int) string {
	if n <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}
