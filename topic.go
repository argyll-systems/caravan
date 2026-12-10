package caravan

import (
	_topic "github.com/argyll-systems/caravan/internal/topic"
	"github.com/argyll-systems/caravan/topic"
)

// NewTopic returns an empty Topic
func NewTopic[Msg any]() topic.Topic[Msg] {
	return _topic.New[Msg]()
}
