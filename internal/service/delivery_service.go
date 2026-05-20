package service

import (
	"delivery-service/internal/model"
)

type DeliveryRepositoryInterface interface {

	// создание доставки
	CreateDelivery(
		delivery model.Delivery,
	) error

	// получение всех доставок
	GetAllDeliveries() (
		[]model.Delivery,
		error,
	)

	// обновление статуса
	UpdateDeliveryStatus(
		id int,
		status string,
	) error
}

type DeliveryService struct {
	Repo DeliveryRepositoryInterface
}

// CreateDelivery создание доставки
func (s *DeliveryService) CreateDelivery(
	delivery model.Delivery,
) error {

	// статус по умолчанию
	delivery.Status = "created"

	// сохраняем delivery
	return s.Repo.CreateDelivery(delivery)
}

// GetAllDeliveries получение всех доставок
func (s *DeliveryService) GetAllDeliveries() (
	[]model.Delivery,
	error,
) {

	return s.Repo.GetAllDeliveries()
}

// UpdateDeliveryStatus обновление статуса
func (s *DeliveryService) UpdateDeliveryStatus(
	id int,
	status string,
) error {

	return s.Repo.UpdateDeliveryStatus(
		id,
		status,
	)
}
