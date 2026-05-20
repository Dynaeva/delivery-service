package service

import (
	"testing"

	"delivery-service/internal/model"

	"github.com/stretchr/testify/assert"
)

// fake repository
type MockDeliveryRepository struct {
}

// fake CreateDelivery
func (m *MockDeliveryRepository) CreateDelivery(
	delivery model.Delivery,
) error {

	return nil
}

// fake GetAllDeliveries
func (m *MockDeliveryRepository) GetAllDeliveries() (
	[]model.Delivery,
	error,
) {

	return []model.Delivery{}, nil
}

// fake UpdateDeliveryStatus
func (m *MockDeliveryRepository) UpdateDeliveryStatus(
	id int,
	status string,
) error {

	return nil
}

func TestCreateDelivery(t *testing.T) {

	// создаем mock repository
	mockRepo := MockDeliveryRepository{}

	// создаем service
	deliveryService := DeliveryService{
		Repo: &mockRepo,
	}

	// тестовая delivery
	delivery := model.Delivery{
		Address: "Paris",
	}

	// вызываем service
	err := deliveryService.CreateDelivery(
		delivery,
	)

	// проверяем ошибку
	assert.NoError(t, err)
}
