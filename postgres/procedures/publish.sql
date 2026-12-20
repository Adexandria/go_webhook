CREATE OR REPLACE PROCEDURE  publish_message(
    topic_id INTEGER, payload bytea, subscriber_id INTEGER,
     INOUT message_id INTEGER DEFAULT NULL 
    )
LANGUAGE plpgsql
AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM topics WHERE id = topic_id) THEN
        RAISE EXCEPTION 'topic % does not exist', topic_id;
    END IF;

    INSERT INTO messages(topic_id, payload) 
    VALUES (topic_id, payload)
    RETURNING id INTO message_id;

    INSERT INTO deliveries(message_id, subscriber_id, next_attempt_at, status, created_at, updated_at)
    SELECT message_id, subscriber_id, now(), 0, now(), now();
END;
$$;

CREATE OR REPLACE PROCEDURE update_delivery_status(
    delivery_id INTEGER, s INTEGER, attempt_at TIMESTAMPTZ
    )
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE deliveries SET status = s, next_attempt_at = attempt_at, updated_at = now() WHERE id = delivery_id;
END;
$$;

CREATE OR REPLACE PROCEDURE record_response(
    delivery_id INTEGER, status_code INTEGER, error TEXT, attempt INTEGER, OUT response_id INTEGER DEFAULT NULL
    )
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO responses(delivery_id, status_code, error, attempt)
    VALUES (delivery_id, status_code, error, attempt);
    SELECT id INTO response_id FROM responses WHERE delivery_id = delivery_id AND attempt = attempt;
END;