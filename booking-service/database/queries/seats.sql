SELECT event_id, seat_row, seat_col
FROM booking
WHERE event_id = ANY($1)