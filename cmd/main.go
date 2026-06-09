package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"janus/internal/config"
	"janus/internal/lara"
	"janus/internal/mymemory"
	"janus/internal/translate"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

const defaultProvider = "lara"

func main() {
	def := defaultProvider
	if env := os.Getenv("JANUS_PROVIDER"); env != "" {
		def = env
	}
	providerName := flag.String("provider", def, "translator: lara|mymemory")
	flag.Parse()

	text, err := parseArgs(flag.Args())
	if err != nil {
		fail(err)
	}

	t, err := newTranslator(*providerName)
	if err != nil {
		fail(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	translation, err := run(ctx, t, text)
	if err != nil {
		fail(err)
	}

	fmt.Println(translation)
}

func parseArgs(args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("no arguments passed")
	}
	return strings.TrimSpace(strings.Join(args, " ")), nil
}

func pickLangPair(text string) (src, dst string, err error) {
	for _, r := range text {
		if !unicode.IsLetter(r) {
			continue
		}
		if unicode.Is(unicode.Latin, r) {
			return "en", "ru", nil
		}
		return "ru", "en", nil
	}

	return "", "", errors.New("failed to determine language pair")
}

func newTranslator(name string) (translate.Translator, error) {
	switch name {
	case "lara":
		conf, err := config.LoadLara()
		if err != nil {
			return nil, err
		}
		return lara.New(conf), nil
	case "mymemory":
		conf, err := config.LoadMyMemory()
		if err != nil {
			return nil, err
		}
		return mymemory.New(&http.Client{}, conf)
	default:
		return nil, fmt.Errorf("unknown provider %q (want: lara, mymemory)", name)
	}
}

func run(ctx context.Context, t translate.Translator, text string) (string, error) {
	s, d, err := pickLangPair(text)
	if err != nil {
		return "", err
	}

	return t.Translate(ctx, text, s, d)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
