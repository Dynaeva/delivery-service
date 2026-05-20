package database

import (
	"database/sql"
	"delivery-service/internal/logger"

	_ "github.com/lib/pq"
)

func ConnectDB() (*sql.DB, error) {

	connStr := "host=localhost port=5432 user=postgres password=123456 dbname=plantshop sslmode=disable"

	db, err := sql.Open("postgres", connStr)

	if err != nil {
		return nil, err
	}

	err = db.Ping()

	if err != nil {
		return nil, err
	}

	logger.Log.Info("Delivery PostgreSQL connected")

	// migration
	query := `
	CREATE TABLE IF NOT EXISTS deliveries (

		id SERIAL PRIMARY KEY,

		address TEXT NOT NULL,

		status TEXT NOT NULL
	);
	`

	_, err = db.Exec(query)

	if err != nil {
		return nil, err
	}

	logger.Log.Info("Delivery migrations applied")

	return db, nil
}
