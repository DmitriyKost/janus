package config

import (
	"errors"
	"os"
)

type Lara struct {
	KeyID     string
	KeySecret string
}

func LoadLara() (Lara, error) {
	id := os.Getenv("LARA_ACCESS_KEY_ID")
	secret := os.Getenv("LARA_ACCESS_KEY_SECRET")
	if id == "" || secret == "" {
		return Lara{}, errors.New("LARA_ACCESS_KEY_ID and LARA_ACCESS_KEY_SECRET must be set")
	}
	return Lara{KeyID: id, KeySecret: secret}, nil
}

const defaultMyMemoryBaseURL = "https://api.mymemory.translated.net/get"

type MyMemory struct {
	BaseURL string
	APIKey  string // optional; empty = anonymous request
}

func LoadMyMemory() (MyMemory, error) {
	base := os.Getenv("MYMEMORY_BASE_URL")
	if base == "" {
		base = defaultMyMemoryBaseURL
	}
	return MyMemory{
		BaseURL: base,
		APIKey:  os.Getenv("MYMEMORY_API_KEY"),
	}, nil
}
