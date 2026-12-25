package models

type OrderItem struct {
	ID        int64   `db:"id"`
	Name      string  `db:"name"`
	ProductID int64   `db:"product_id"`
	Quantity  int64   `db:"quantity"`
	Image     string  `db:"image"`
	Price     float64 `db:"price"`
	OrderID   int64   `db:"order_id"`
}
