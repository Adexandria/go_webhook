package internal

import (
	"context"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

// to create multiple topics
type Topics struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// send multiple messages attached to a topic
type Messages struct {
	ID      int    `json:"id"`
	TopicID int    `json:"topic_id"`
	Payload []byte `json:"payload"`
}

// A subscriber to different topics
type Subscribers struct {
	ID       int    `json:"id"`
	TopicID  int    `json:"topic_id"`
	EndPoint string `json:"endpoint"`
}

type Deliveries struct {
	ID            int       `json:"id"`
	MessageID     int       `json:"message_id"`
	SubscriberID  int       `json:"subscriber_id"`
	NextAttemptAt time.Time `josn:"next_attempt_at"`
	Status        int       `json:"status"`
	ResponseId    int       `json:"response_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Response struct {
	ID         int       `json:"id"`
	Error      string    `json:"error"`
	StatusCode int       `json:"status_code"`
	DeliveryId int       `json:"delivery_id"`
	Timestamp  time.Time `json:"timestamp"`
	Attempt    int       `json:"attempt"`
}

type Status int

const (
	pending Status = iota
	delivered
	failed
	dead
)

var Statuses = map[Status]string{
	pending:   "pending",
	delivered: "delivered",
	failed:    "failed",
	dead:      "dead",
}

func Connect() (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), os.Getenv("POSTGRES_URL"))
	if err != nil {
		return nil, err
	}

	return conn, nil
}
