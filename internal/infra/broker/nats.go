package broker

import (
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"
)

func NewNatsConnection(cfg ConnConfig) (*nats.Conn, error) {
	return nats.Connect(cfg.URL,
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.MaxReconnects(cfg.MaxReconnects),
	)
}

func NewMicroService(nc *nats.Conn, cfg MicroConfig) (micro.Service, error) {
	return micro.AddService(
		nc,
		micro.Config{
			Name:        cfg.Name,
			Version:     cfg.Version,
			Description: cfg.Description,
			QueueGroup:  cfg.QueueGroup,
		},
	)
}
