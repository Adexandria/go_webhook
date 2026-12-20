package internal

import (
	"context"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// to create multiple topics
type Topics struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type TopicDto struct {
	Name string
	Type string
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

type SubscriberDto struct {
	TopicID  int
	EndPoint string
}

type Deliveries struct {
	ID            int       `json:"id"`
	MessageID     int       `json:"message_id"`
	SubscriberID  int       `json:"subscriber_id"`
	NextAttemptAt time.Time `json:"next_attempt_at"`
	Status        int       `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type DeliveryDto struct {
	TopicID      int
	SubscriberID int
	Payload      []byte
}

type Response struct {
	ID         int       `json:"id"`
	Error      string    `json:"error"`
	StatusCode int       `json:"status_code"`
	DeliveryId int       `json:"delivery_id"`
	Timestamp  time.Time `json:"timestamp"`
	Attempt    int       `json:"attempt"`
}
type ResponseDto struct {
	Error      string
	StatusCode int
	DeliveryId int
	Attempt    int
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

func connect() (*pgxpool.Pool, error) {
	conn, err := pgxpool.New(context.Background(), os.Getenv("POSTGRES_URL"))
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func CreateTables(filename string) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()

	migrations, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	_, err = conn.Exec(context.Background(), string(migrations))
	return err
}

func CreateTopic(topic TopicDto) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL create_topic($1, $2)", topic.Name, topic.Type)
	return err
}

func UpdateTopic(topic TopicDto, id int) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL update_topic($1, $2, $3)", id, topic.Name, topic.Type)
	return err
}

func DeleteTopic(id int) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL delete_topic($1)", id)
	return err
}

func CreateSubscriber(subscriber SubscriberDto) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL create_subscriber($1, $2)", subscriber.TopicID, subscriber.EndPoint)
	return err
}

func UpdateSubscriber(subscriber SubscriberDto, id int) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL update_subscriber($1, $2, $3)", id, subscriber.TopicID, subscriber.EndPoint)
	return err
}

func DeleteSubscriber(id int) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL delete_subscriber($1)", id)
	return err
}

func PublishMessage(delivery DeliveryDto) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	var messageID int
	err = conn.QueryRow(context.Background(), "Call publish_message($1, $2, $3, NULL)", delivery.TopicID, delivery.Payload, delivery.SubscriberID).Scan(&messageID)
	return err
}

func CreateResponse(response ResponseDto) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL record_response($1, $2, $3, $4)", response.DeliveryId, response.StatusCode, response.Error, response.Attempt)
	return err
}

func UpdateDeliveryStatus(deliveryID int, status Status, nextAttemptAt time.Time) error {
	conn, err := connect()
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(context.Background(), "CALL update_delivery_status($1, $2, $3)", deliveryID, status, nextAttemptAt)
	return err
}
