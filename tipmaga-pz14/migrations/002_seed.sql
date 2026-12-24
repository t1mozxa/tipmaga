INSERT INTO notes (title, content, created_at)
SELECT
    'Note ' || i || CASE WHEN i % 97 = 0 THEN ' redis caching' ELSE '' END,
    'Content for note ' || i,
    now() - (i * interval '1 minute')
FROM generate_series(1, 100000) AS i;