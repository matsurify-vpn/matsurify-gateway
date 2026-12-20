package main

import (
	"errors"
	"io"
	"os"
	"strings"
)

// Saved settings take precedence over first-start environment values.
func (o options) loadSettings() (settings, bool, error) {
	var saved settings
	err := o.read("settings.json", &saved)
	if !errors.Is(err, os.ErrNotExist) {
		return saved, false, err
	}
	s := settings{
		Policy: policy{Mode: env("MODE", "fastest"), Pinned: os.Getenv("PINNED")},
		Link:   os.Getenv("SUB_URL"), TelegramToken: os.Getenv("TELEGRAM_TOKEN"),
		ChatID: os.Getenv("TELEGRAM_CHAT_ID"), Webhook: os.Getenv("WEBHOOK_URL"),
	}
	if loc := os.Getenv("LOCATIONS"); loc != "" {
		s.Policy.Locations = strings.Split(loc, ",")
	}
	return s, true, nil
}

// The host helper stops the running gateway before an offline edit. Reading
// from stdin keeps subscription credentials out of argv and container metadata.
func (o options) editLink(in io.Reader, clear bool) error {
	var link string
	if !clear {
		b, err := io.ReadAll(io.LimitReader(in, maxSubscriptionURL+3))
		if err != nil || len(b) > maxSubscriptionURL+2 {
			return errors.New("cannot read subscription")
		}
		link = strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
		if !validSubscriptionURL(link) {
			return errors.New("expected a valid HTTPS subscription URL")
		}
	}
	if err := os.MkdirAll(o.Dir, 0700); err != nil {
		return err
	}
	s, _, err := o.loadSettings()
	if err != nil {
		return err
	}
	s.Link = link
	if err := s.validate(); err != nil {
		return err
	}
	return o.write("settings.json", s)
}
