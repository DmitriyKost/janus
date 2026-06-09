package translate

import "context"

type Translator interface {
	Translate(ctx context.Context, text, src, dst string) (string, error)
}
