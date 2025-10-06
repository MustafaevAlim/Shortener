CREATE TABLE IF NOT EXISTS visit (
    visit_id SERIAL PRIMARY KEY,
    link_id INT NOT NULL,
    user_agent TEXT,
    visit_time TIMESTAMP WITH TIME ZONE NOT NULL,
    FOREIGN KEY (link_id) REFERENCES link (link_id) ON DELETE CASCADE
);