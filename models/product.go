package models

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

type Product struct {
	ID           int64      `db:"id"`
	Name         string     `db:"name"`
	Description  string     `db:"description"`
	Image        string     `db:"image"`
	Category     string     `db:"category"`
	Rating       int64      `db:"rating"`
	NumReviews   int64      `db:"num_reviews"`
	Price        int64      `db:"price"`
	CountInStock int64      `db:"count_in_stock"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    *time.Time `db:"updated_at"`
}
type ProductStore struct {
	db *sqlx.DB
}

func NewProductStore(db *sqlx.DB) *ProductStore {
	return &ProductStore{db: db}
}

func (p *ProductStore) Create(ctx context.Context, product *Product) (*Product, error) {
	query := "INSERT INTO products (name,image,category,description,rating,num_reviews,price,count_in_stock) values (:name,:image,:category,:description,:rating,:num_reviews,:price,:count_in_stock) RETURNING id"
	rows, err := p.db.NamedQueryContext(ctx, query, product)
	if err != nil {
		return nil, fmt.Errorf("failed to insert product: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&product.ID); err != nil {
			return nil, fmt.Errorf("failed to insert product: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to insert product: %w", err)
	}
	return product, nil
}
func (p *ProductStore) GetByID(ctx context.Context, id int64) (*Product, error) {
	product := &Product{}
	if err := p.db.GetContext(ctx, product, "SELECT * FROM products WHERE id = $1", id); err != nil {
		return nil, fmt.Errorf("failed to retrieve product: %w", err)
	}
	return product, nil
}
func (p *ProductStore) ListAll(ctx context.Context) ([]*Product, error) {
	var products []*Product
	if err := p.db.SelectContext(ctx, &products, "SELECT * FROM products"); err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	return products, nil
}
func (p *ProductStore) Update(ctx context.Context, product *Product) (*Product, error) {
	query := `UPDATE products
              SET name = :name, image = :image, category = :category,
                  description = :description, rating = :rating,
                  num_reviews = :num_reviews, price = :price,
                  count_in_stock = :count_in_stock, updated_at = now()
              WHERE id = :id`

	if _, err := p.db.NamedExecContext(ctx, query, product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	updated, err := p.GetByID(ctx, product.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve product: %w", err)
	}
	return updated, nil
}
func (p *ProductStore) Delete(ctx context.Context, id int64) error {
	_, err := p.db.NamedExecContext(ctx, "DELETE FROM products WHERE id=$1", id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}
