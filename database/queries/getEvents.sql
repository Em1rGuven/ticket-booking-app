SELECT event_id, event_title, event_description, row_count, col_count, expires_at_ms
FROM events
WHERE expires_at_ms > $1