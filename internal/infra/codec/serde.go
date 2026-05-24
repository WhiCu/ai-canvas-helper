package codec

import (
	"context"
	"fmt"
	"sync"
)

type Endpoint[IN, OUT any] func(ctx context.Context, req IN) (OUT, error)

type Decoder[IN any] func([]byte) (IN, error)

type Encoder[OUT any] func(OUT) ([]byte, error)

type Serde[IN, OUT any] struct {
	Decode Decoder[IN]
	Encode Encoder[OUT]
}
type Registry struct {
	mu    sync.RWMutex
	store map[string]any // Храним *Serde[IN, OUT]
}

func NewRegistry() *Registry {
	return &Registry{
		store: make(map[string]any),
	}
}

func Register[IN, OUT any](
	r *Registry,
	key string,
	dec Decoder[IN],
	enc Encoder[OUT],
) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.store[key] = &Serde[IN, OUT]{
		Decode: dec,
		Encode: enc,
	}
}
func Get[IN, OUT any](r *Registry, key string) (*Serde[IN, OUT], error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	v, ok := r.store[key]
	if !ok {
		return nil, fmt.Errorf("codec not registered for key: %s", key)
	}
	typed, ok := v.(*Serde[IN, OUT])
	if !ok {
		return nil, fmt.Errorf("type mismatch for key %s: expected *Serde[%T, %T], got %T",
			key, *new(IN), *new(OUT), v)
	}

	return typed, nil
}
