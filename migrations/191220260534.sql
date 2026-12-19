CREATE TABLE topics(
    id integer PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT
);

CREATE TABLE messages(
    id integer PRIMARY KEY,
    topic_id integer REFERENCES topics NOT NULL,
    payload  bytea  NOT NULL
);

CREATE TABLE subscribers (
    id integer PRIMARY KEY,
    topic_id integer REFERENCES topics NOT NULL,
    endpoint TEXT,
    UNIQUE DISTINCT (topic_id, endpoint)
);

CREATE TABLE responses(
    id integer PRIMARY KEY,
    error TEXT,
    status_code int,
    delivery_id integer REFERENCES deliveries NOT NULL,
    timestamp TIMESTAMPTZ DEFAULT now(),
);

CREATE TABLE deliveries(
    id integer PRIMARY KEY,
    message_id integer REFERENCES messages NOT NULL,
    subscriber_id integer  REFERENCES subscribers NOT NULL,
    status integer,
    created_at TIMESTAMPTZ DEFAULT now(),
    next_attempt_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ DEFAULT now()

);


CREATE INDEX gg_topic_message ON messages(topic_id);
CREATE INDEX gg_topic_subscriber ON subscribers(topic_id)
CREATE INDEX gg_message_delivery ON deliveries(message_id)
CREATE INDEX gg_subscriber_delivery ON deliveries(subscriber_id)
CREATE INDEX gg_delivery_response ON responses(delivery_id)
CREATE INDEX gg_status ON deliveries(status)
CREATE INDEX gg_next_attempt_at ON deliveries(next_attempt_at)