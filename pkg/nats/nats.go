package nats

import (
	"github.com/nats-io/nats.go"
)

func MustConnect(url string) *nats.Conn {
	nc, err := nats.Connect(url)
	if err != nil {
		// Classic “Step 0” style: just panic, no structure, no context.
		panic(err)
	}
	return nc
}
