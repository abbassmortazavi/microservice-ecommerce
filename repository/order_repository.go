package repository

import (
	"context"
	"database/sql"
	"ecommerce/db"
	"ecommerce/models"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type OrderRepositoryInterface interface {
	Create(ctx context.Context, order *models.Order)
	Get(ctx context.Context, id int64) (*models.Order, error)
	Lists(ctx context.Context) ([]*models.Order, error)
}
type OrderStore struct {
	db        *db.Database
	orderRepo OrderItemRepoInterface
}

func NewOrderStore(db *db.Database, orderRepo OrderItemRepoInterface) *OrderStore {
	return &OrderStore{db: db, orderRepo: orderRepo}
}
func (o *OrderStore) Create(ctx context.Context, order *models.Order) (*models.Order, error) {
	err := o.db.ExecTx(ctx, func(tx *sqlx.Tx) error {
		order, err := createOrder(ctx, tx, order)
		if err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		for _, oi := range order.Items {
			oi.OrderID = order.ID
			err = o.orderRepo.Create(ctx, tx, &oi)
			if err != nil {
				return fmt.Errorf("create order item: %w", err)
			}
			return nil
		}
		return nil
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
func (o *OrderStore) Get(ctx context.Context, id int64) (*models.Order, error) {
	var order models.Order
	err := o.db.GetDB().GetContext(ctx, &order, `SELECT * FROM orders WHERE id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf(`order with id %d not found`, id)
		}
		return nil, fmt.Errorf("get order: %w", err)
	}
	err = o.db.GetDB().GetContext(ctx, &order.Items, `SELECT * FROM order_items WHERE order_id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf(`order items %d not found`, id)
		}
		return nil, fmt.Errorf("get order_items: %w", err)
	}
	return &order, nil
}
func (o *OrderStore) Lists(ctx context.Context) ([]*models.Order, error) {
	var orders []*models.Order
	err := o.db.GetDB().GetContext(ctx, &orders, `SELECT * FROM orders`)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []*models.Order{}, nil
		}
		return nil, fmt.Errorf("list orders: %w", err)
	}
	for i := range orders {
		var items []models.OrderItem
		err := o.db.GetDB().SelectContext(ctx, &items, `SELECT * FROM order_items WHERE id = $1`, orders[i].ID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return []*models.Order{}, nil
			}
			return nil, fmt.Errorf("list order_items: %w", err)
		}
		orders[i].Items = items
	}
	return orders, nil
}
