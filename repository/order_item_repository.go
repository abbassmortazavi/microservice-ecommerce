package repository

import (
	"context"
	"ecommerce/db"
	"ecommerce/models"

	"github.com/jmoiron/sqlx"
)

type OrderItemRepoInterface interface {
	Create(ctx context.Context, tx *sqlx.Tx, item *models.OrderItem) error
}
type OrderItemStore struct {
	db *db.Database
}

func NewOrderItemStore(db *db.Database) *OrderItemStore {
	return &OrderItemStore{db: db}
}
func (s *OrderItemStore) Create(ctx context.Context, tx *sqlx.Tx, item *models.OrderItem) error {
	q := `INSERT INTO order_items(name,produt_id, quantity,image, price, order_id) VALUES(:name,:produt_id,:quantity,:image, :price, :order_id) retun id`
	smt, err := tx.PrepareNamedContext(ctx, q)
	if err != nil {
		return err
	}
	defer smt.Close()
	if err := smt.QueryRowContext(ctx, item.ID).Scan(&item.ID); err != nil {
		return err
	}
	return nil
}
