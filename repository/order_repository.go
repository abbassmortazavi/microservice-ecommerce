package repository

import (
	"context"
	"ecommerce/db"
	"ecommerce/models"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type OrderRepositoryInterface interface {
	Create(ctx context.Context, order *models.Order)
}
type OrderStore struct {
	db *sqlx.DB
}

func NewOrderStore(db *sqlx.DB) *OrderStore {
	return &OrderStore{db: db}
}
func (o *OrderStore) Create(ctx context.Context, order *models.Order) (*models.Order, error) {
	err := db.ExecTx(ctx, func(tx *sqlx.Tx) error {

	})
	if err != nil {
		return nil, err
	}
	return nil, nil
}
func createOrder(ctx context.Context, tx *sqlx.Tx, order *models.Order) (*models.Order, error) {
	q := `INSERT INTO orders(payment_method,tax_price, shipping_price,total_price) VALUES(:payment_method,:tax_price,:shipping_price,:total_price) retun id`
	smt, err := tx.PrepareNamedContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer smt.Close()
	if err := smt.QueryRowContext(ctx, order.ID).Scan(&order.ID); err != nil {
		return nil, err
	}

	return order, nil
}
