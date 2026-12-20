CREATE OR REPLACE PROCEDURE create_subscriber(
    topic_id INTEGER, endpoint TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    INSERT INTO subscribers(topic_id, endpoint) VALUES (topic_id, endpoint);
END;
$$;

CREATE OR REPLACE PROCEDURE update_subscriber(
    subscriber_id INTEGER, id_topic INTEGER, endpoint_url TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE subscribers SET topic_id = id_topic, endpoint = endpoint_url WHERE id = subscriber_id;
END;
$$;

CREATE OR REPLACE PROCEDURE delete_subscriber(
    subscriber_id INTEGER
    )
LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM subscribers WHERE id = subscriber_id;
END;
$$;

CREATE OR REPLACE PROCEDURE get_subscriber(
    subscriber_id INTEGER, OUT topic_id INTEGER, OUT endpoint TEXT
    )
LANGUAGE plpgsql
AS $$
BEGIN
    SELECT topic_id, endpoint INTO topic_id, endpoint FROM subscribers WHERE id = subscriber_id;
END;
$$;