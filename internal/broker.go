package internal

import (
	"sync"
)

type Topic struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// send multiple messages attached to a topic
type Message struct {
	ID      string
	TopicID string
	Payload []byte
}

// A subscriber to different topics
type Subscriber struct {
	ID       string
	TopicID  string
	EndPoint string
}

type Delivery struct {
	MessageID    string
	SubscriberID string
	EndPoint     string
	Attempt      int
}

type Broker struct {
	subs  map[string][]*Subscriber
	mutex sync.RWMutex // for multiple readers to hold lock simultaneously
	jobs  chan Delivery
}

func NewBroker() *Broker {
	return &Broker{
		subs: make(map[string][]*Subscriber),
		jobs: make(chan Delivery),
	}
}

func (b *Broker) Subscribe(subscriber *Subscriber) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	// check if topic exists
	b.subs[subscriber.TopicID] = append(b.subs[subscriber.TopicID], subscriber)
}

func (b *Broker) Publish(message Message) {
	b.mutex.RLock()
	subscribers := b.subs[message.TopicID]
	b.mutex.RUnlock()
	for _, sub := range subscribers {
		b.jobs <- Delivery{
			MessageID:    message.ID,
			SubscriberID: sub.ID,
			EndPoint:     sub.EndPoint,
			Attempt:      1,
		}
	}
}

func (b *Broker) Jobs() <-chan Delivery { return b.jobs }
