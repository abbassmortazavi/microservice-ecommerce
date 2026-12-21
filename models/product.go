package models

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

type Product struct {
	ID           int64      `json:"id" db:"id"`
	Name         string     `json:"name" db:"name"`
	Description  string     `json:"description" db:"description"`
	Image        string     `json:"image" db:"image"`
	Category     string     `json:"category" db:"category"`
	Rating       int64      `json:"rating" db:"rating"`
	NumReviews   int64      `json:"num_reviews" db:"num_reviews"`
	Price        int64      `json:"price" db:"price"`
	CountInStock int64      `json:"count_in_stock" db:"count_in_stock"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at" db:"updated_at"`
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
	_, err := p.db.NamedExecContext(ctx, "UPDATE products set name=:name, image=:image,category=:cartegory,description=:desription, rating=:rating, num_reviews=:num_reviews, price,count_in_stock=:num_reviews where id=:id", product)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}
	product, err = p.GetByID(ctx, product.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve product: %w", err)
	}
	return product, nil
}
func (p *ProductStore) Delete(ctx context.Context, id int64) error {
	_, err := p.db.NamedExecContext(ctx, "DELETE FROM products WHERE id=$1", id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}
