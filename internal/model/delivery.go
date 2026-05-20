package model

// Delivery модель доставки
type Delivery struct {

	// id доставки
	ID int `json:"id"`

	// адрес доставки
	Address string `json:"address"`

	// статус доставки
	Status string `json:"status"`
}
