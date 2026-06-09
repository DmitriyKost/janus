package lara

import (
	"context"
	"janus/internal/config"

	"github.com/translated/lara-go/lara"
)

type Client struct {
	translator *lara.Translator
}

func New(conf config.Lara) *Client {
	return &Client{translator: lara.NewTranslator(lara.NewAccessKey(conf.KeyID, conf.KeySecret), nil)}
}

// Translate translates text from src to dst using the Lara SDK.
//
// NOTE: ctx is accepted to satisfy the Translator interface but is NOT
// honored — Lara's Go SDK exposes no context-aware method and manages its
// own HTTP client, so the call cannot be cancelled or timed out mid-flight.
func (c *Client) Translate(_ context.Context, text, src, dst string) (string, error) {
	result, err := c.translator.Translate(
		text,
		toLaraLang(src),
		toLaraLang(dst),
		lara.TranslateOptions{}, // TODO: handle proper configuration
	)
	if err != nil {
		return "", err
	}
	return *result.Translation.String, nil
}

// toLaraLang maps canonical ISO 639-1 codes to the BCP47-with-region codes
// Lara expects. Codes already containing a region pass through.
func toLaraLang(code string) string {
	switch code {
	case "en":
		return "en-US"
	case "ru":
		return "ru-RU"
	default:
		return code
	}
}
