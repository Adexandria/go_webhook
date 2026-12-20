package internal

import (
	"strconv"
	"sync"
)

type Topic struct {
	ID   int
	Name string
	Type string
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
	db    *Database
}

func NewBroker(database *Database) *Broker {
	return &Broker{
		subs: make(map[string][]*Subscriber),
		jobs: make(chan Delivery),
		db:   database,
	}
}

func (b *Broker) AddTopic(topic *Topic) *WebhookResponse {
	id, err := b.db.CreateTopic(TopicDto{
		Name: topic.Name,
		Type: topic.Type})

	if err != nil {
		return FailedResponse(err.Error())

	}
	return SuccessResponse(id)
}

func (b *Broker) Subscribe(subscriber *Subscriber) *WebhookResponse {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	id, _ := strconv.Atoi(subscriber.TopicID)
	is_topic_exist, _ := b.db.IsTopicExists(id)
	if !is_topic_exist {
		return FailedResponse("Topic does not exist")
	}
	b.subs[subscriber.TopicID] = append(b.subs[subscriber.TopicID], subscriber)
	err := b.db.CreateSubscriber(SubscriberDto{
		TopicID:  id,
		EndPoint: subscriber.EndPoint,
	})
	if err != nil {
		return FailedResponse("Failed to create subscriber: " + err.Error())
	}
	return SuccessResponse()
}

func (b *Broker) Publish(message Message) *WebhookResponse {
	b.mutex.RLock()
	subscribers := b.subs[message.TopicID]
	b.mutex.RUnlock()
	for _, sub := range subscribers {
		subID, _ := strconv.Atoi(sub.ID)

		topicID, _ := strconv.Atoi(message.TopicID)

		messageId, err := b.db.PublishMessage(DeliveryDto{
			SubscriberID: subID,
			TopicID:      topicID,
			Payload:      message.Payload,
		})

		if err != nil {
			return FailedResponse("Failed to publish message: " + err.Error())
		}

		b.jobs <- Delivery{
			MessageID:    strconv.Itoa(messageId),
			SubscriberID: sub.ID,
			EndPoint:     sub.EndPoint,
			Attempt:      1,
		}

	}
	return SuccessResponse()
}

func (b *Broker) Jobs() <-chan Delivery { return b.jobs }
