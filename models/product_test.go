package models

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestCreateProduct(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	db := sqlx.NewDb(mockDB, "postgres")
	st := NewProductStore(db)
	product := &Product{
		Name:         "Test Product",
		Image:        "http://example.com/image.jpg",
		Category:     "Test Category",
		Description:  "Test Description",
		Rating:       45,
		NumReviews:   20,
		Price:        10.00,
		CountInStock: 100,
	}
	mock.ExpectQuery(`INSERT INTO products`).WithArgs(
		product.Name,
		product.Image,
		product.Category,
		product.Description,
		product.Rating,
		product.NumReviews,
		product.Price,
		product.CountInStock,
	).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	cp, err := st.Create(context.Background(), product)
	require.NoError(t, err)
	require.Equal(t, product.ID, cp.ID)
	err = mock.ExpectationsWereMet()
	require.NoError(t, err)
}
