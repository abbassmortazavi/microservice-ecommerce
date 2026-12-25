package repository

import (
	"context"
	"ecommerce/models"

	"github.com/jmoiron/sqlx"
)

type OrderItemInterface interface {
	Create(ctx context.Context, item *models.OrderItem) (*models.OrderItem, error)
}
type OrderItemStore struct {
	db *sqlx.DB
}

func NewOrderItemStore(db *sqlx.DB) *OrderItemStore {
	return &OrderItemStore{db: db}
}
