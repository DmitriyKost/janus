package mymemory

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"janus/internal/config"
)

func TestTranslate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("langpair"); got != "en|ru" {
			t.Errorf("langpair = %q, want en|ru", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"responseData":{"translatedText":"привет"}}`)
	}))
	defer ts.Close()

	c, err := New(ts.Client(), config.MyMemory{BaseURL: ts.URL})
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.Translate(context.Background(), "hello", "en", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if got != "привет" {
		t.Errorf("got %q, want %q", got, "привет")
	}
}
