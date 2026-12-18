package requestid

import (
	"context"
	"crypto/rand"
)

const Header = "X-Request-ID"

type key struct{}

func New(ctx context.Context) context.Context {
	return context.WithValue(ctx, key{}, rand.Text())
}

func From(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}
