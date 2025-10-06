CREATE TABLE IF NOT EXISTS link (
    link_id SERIAL PRIMARY KEY,
    origin_link VARCHAR(100) NOT NULL,
    short_link VARCHAR(50) UNIQUE NOT NULL,
    count_visit INT
);