package model

// UpdateStatusRequest запрос обновления статуса
type UpdateStatusRequest struct {

	// id доставки
	ID int `json:"id"`

	// новый статус
	Status string `json:"status"`
}
