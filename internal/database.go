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

func Connect() (*pgxpool.Pool, error) {
	conn, err := pgxpool.New(context.Background(), os.Getenv("POSTGRES_URL"))
	if err != nil {
		return nil, err
	}

	return conn, nil
}

type Database struct {
	Conn *pgxpool.Pool
}

func NewDatabase(pool *pgxpool.Pool) *Database {
	return &Database{Conn: pool}
}

func (d *Database) CreateTables(filename string) error {

	migrations, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	_, err = d.Conn.Exec(context.Background(), string(migrations))
	return err
}

func (d *Database) CreateTopic(topic TopicDto) (int, error) {
	var topicID int
	err := d.Conn.QueryRow(context.Background(), "CALL create_topic($1, $2, NULL)", topic.Name, topic.Type).Scan(&topicID)
	return topicID, err
}

func (d *Database) UpdateTopic(topic TopicDto, id int) error {
	_, err := d.Conn.Exec(context.Background(), "CALL update_topic($1, $2, $3)", id, topic.Name, topic.Type)
	return err
}

func (d *Database) DeleteTopic(id int) error {
	_, err := d.Conn.Exec(context.Background(), "CALL delete_topic($1)", id)
	return err
}
func (d *Database) GetTopic(id int) (TopicDto, error) {
	var topic TopicDto
	err := d.Conn.QueryRow(context.Background(), "CALL get_topic($1, NULL, NULL)", id).Scan(&topic.Name, &topic.Type)
	return topic, err
}
func (d *Database) GetTopics() ([]TopicDto, error) {
	rows, err := d.Conn.Query(context.Background(), "CALL get_topic(NULL, NULL, NULL)")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var topics []TopicDto
	for rows.Next() {
		var topic TopicDto
		err := rows.Scan(&topic.Name, &topic.Type)
		if err != nil {
			return nil, err
		}
		topics = append(topics, topic)
	}
	return topics, nil
}

func (d *Database) IsTopicExists(topicID int) (bool, error) {
	var exists bool
	err := d.Conn.QueryRow(context.Background(), "CALL is_topic_exists($1, NULL)", topicID).Scan(&exists)
	return exists, err
}

func (d *Database) CreateSubscriber(subscriber SubscriberDto) error {
	_, err := d.Conn.Exec(context.Background(), "CALL create_subscriber($1, $2)", subscriber.TopicID, subscriber.EndPoint)
	return err
}

func (d *Database) UpdateSubscriber(subscriber SubscriberDto, id int) error {
	_, err := d.Conn.Exec(context.Background(), "CALL update_subscriber($1, $2, $3)", id, subscriber.TopicID, subscriber.EndPoint)
	return err
}

func (d *Database) DeleteSubscriber(id int) error {
	_, err := d.Conn.Exec(context.Background(), "CALL delete_subscriber($1)", id)
	return err
}

func (d *Database) GetSubscriber(id int) (SubscriberDto, error) {
	var subscriber SubscriberDto
	err := d.Conn.QueryRow(context.Background(), "CALL get_subscriber($1, NULL, NULL)", id).Scan(&subscriber.TopicID, &subscriber.EndPoint)
	return subscriber, err
}

func (d *Database) PublishMessage(delivery DeliveryDto) (int, error) {
	var messageID int
	err := d.Conn.QueryRow(context.Background(), "CALL publish_message($1, $2, $3, NULL)", delivery.TopicID, delivery.Payload, delivery.SubscriberID).Scan(&messageID)
	return messageID, err
}

func (d *Database) CreateResponse(response ResponseDto) (int, error) {
	var responseID int
	err := d.Conn.QueryRow(context.Background(), "CALL record_response($1, $2, $3, $4, NULL)", response.DeliveryId, response.StatusCode, response.Error, response.Attempt).Scan(&responseID)
	return responseID, err
}

func (d *Database) UpdateDeliveryStatus(deliveryID int, status Status, nextAttemptAt time.Time) error {
	_, err := d.Conn.Exec(context.Background(), "CALL update_delivery_status($1, $2, $3)", deliveryID, status, nextAttemptAt)
	return err
}
