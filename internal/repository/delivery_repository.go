package repository

import (
	"database/sql"

	"delivery-service/internal/model"
)

// DeliveryRepository repository доставок
type DeliveryRepository struct {

	// подключение к PostgreSQL
	DB *sql.DB
}

// CreateDelivery сохраняет доставку
func (r *DeliveryRepository) CreateDelivery(
	delivery model.Delivery,
) error {

	// SQL запрос
	query := `
		INSERT INTO deliveries (
			address,
			status
		)
		VALUES ($1, $2)
	`

	// выполняем SQL
	_, err := r.DB.Exec(
		query,
		delivery.Address,
		delivery.Status,
	)

	return err
}

// GetAllDeliveries получает все доставки
func (r *DeliveryRepository) GetAllDeliveries() (
	[]model.Delivery,
	error,
) {

	// SQL запрос
	query := `
		SELECT id, address, status
		FROM deliveries
	`

	// выполняем SQL
	rows, err := r.DB.Query(query)

	if err != nil {
		return nil, err
	}

	// закрываем rows после работы
	defer rows.Close()

	// массив доставок
	var deliveries []model.Delivery

	// перебираем строки
	for rows.Next() {

		var delivery model.Delivery

		// читаем данные строки
		err := rows.Scan(
			&delivery.ID,
			&delivery.Address,
			&delivery.Status,
		)

		if err != nil {
			return nil, err
		}

		// добавляем delivery в массив
		deliveries = append(
			deliveries,
			delivery,
		)
	}

	return deliveries, nil
}

// UpdateDeliveryStatus обновляет статус доставки
func (r *DeliveryRepository) UpdateDeliveryStatus(
	id int,
	status string,
) error {

	// SQL запрос
	query := `
		UPDATE deliveries
		SET status = $1
		WHERE id = $2
	`

	// выполняем SQL
	_, err := r.DB.Exec(
		query,
		status,
		id,
	)

	return err
}
