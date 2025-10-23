package util

import "context"

type RequestIDCtxKey string

func (reqIDCtxKey RequestIDCtxKey) String() string {
	return string(reqIDCtxKey)
}

const (
	XRequestID RequestIDCtxKey = "X-Request-Id"
)

func AddRequestIdValue(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, XRequestID, id)
}
