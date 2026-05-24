package nats

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/micro"
	"github.com/whicu/ai-canvas-helper/internal/infra/codec"
)

func MicroHandlerFunc[IN, OUT any](
	subject string,
	reg *codec.Registry,
	endpoint codec.Endpoint[IN, OUT],
) micro.HandlerFunc {
	serde, err := codec.Get[IN, OUT](reg, subject)
	if err != nil {
		panic(fmt.Sprintf("failed to init handler for %s: %v", subject, err))
	}

	return func(r micro.Request) {
		data := r.Data()

		req, err := serde.Decode(data)
		if err != nil {
			r.Error("400", "bad request", fmt.Appendf(nil, "Failed to decode request: %v", err))
			return
		}

		resp, err := endpoint(context.Background(), req)
		if err != nil {
			r.Error("500", "internal error", fmt.Appendf(nil, "Endpoint error: %v", err))
			return
		}

		respData, err := serde.Encode(resp)
		if err != nil {
			r.Error("500", "internal error", fmt.Appendf(nil, "Failed to encode response: %v", err))
			return
		}

		r.Respond(respData)
	}
}

func MicroHandler[IN, OUT any](
	subject string,
	reg *codec.Registry,
	endpoint codec.Endpoint[IN, OUT],
) (string, micro.HandlerFunc) {
	return subject, MicroHandlerFunc(subject, reg, endpoint)
}
