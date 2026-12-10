package message_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/argyll-systems/caravan"
	"github.com/argyll-systems/caravan/message"
)

func TestMustSend(t *testing.T) {
	as := assert.New(t)
	top := caravan.NewTopic[any]()
	p := top.NewProducer()
	message.MustSend(p, "hello")
	p.Close()

	defer func() {
		as.ErrorIs(recover().(error), message.ErrSenderClosed)
	}()
	message.MustSend(p, "explode")
}
