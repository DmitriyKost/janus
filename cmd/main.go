package main

import (
	"context"
	"errors"
	"fmt"
	"janus/internal/mymemory"
	"janus/internal/translate"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

func main() {
	text, err := parseArgs()
	if err != nil {
		fail(err)
	}

	mm, err := mymemory.New(&http.Client{}, "https://api.mymemory.translated.net/get")
	if err != nil {
		fail(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	translation, err := run(ctx, mm, text)
	if err != nil {
		fail(err)
	}

	fmt.Println(translation)
}

func parseArgs() (string, error) {
	if len(os.Args) < 2 {
		return "", errors.New("no arguments passed")
	}

	text := os.Args[1:]

	return strings.TrimSpace(strings.Join(text, " ")), nil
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
