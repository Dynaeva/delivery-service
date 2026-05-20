CREATE TABLE delivery_history (
    id SERIAL PRIMARY KEY,
    delivery_id INT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);