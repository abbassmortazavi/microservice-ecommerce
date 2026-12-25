package tests

import (
	"context"
	"database/sql"
	"ecommerce/models"
	"errors"
	_ "regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

var productColumns = []string{
	"id", "name", "image", "category", "description",
	"rating", "num_reviews", "price", "count_in_stock",
	"created_at", "updated_at",
}

func GetTestDB(t *testing.T) (*models.ProductStore, sqlmock.Sqlmock) {
	t.Helper()
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		mockDB.Close()
	})
	db := sqlx.NewDb(mockDB, "postgres")
	return models.NewProductStore(db), mock
}

//func TestCreateProduct(t *testing.T) {
//	store, mock := GetTestDB(t)
//	product := &models.Product{
//		Name:         "Test Product",
//		Image:        "http://example.com/image.jpg",
//		Category:     "Test Category",
//		Description:  "Test Description",
//		Rating:       45,
//		NumReviews:   20,
//		Price:        10.00,
//		CountInStock: 100,
//	}
//	mock.ExpectQuery(`INSERT INTO products`).WithArgs(
//		product.Name,
//		product.Image,
//		product.Category,
//		product.Description,
//		product.Rating,
//		product.NumReviews,
//		product.Price,
//		product.CountInStock,
//	).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
//	cp, err := store.Create(context.Background(), product)
//	require.NoError(t, err)
//	require.Equal(t, product.ID, cp.ID)
//	err = mock.ExpectationsWereMet()
//	require.NoError(t, err)
//}

//	func TestProductStore_GetByID(t *testing.T) {
//		store, mock := GetTestDB(t)
//		now := time.Now()
//		rows := sqlmock.NewRows([]string{"id", "name", "image", "category", "description",
//			"rating", "num_reviews", "price", "count_in_stock",
//			"created_at", "updated_at"}).AddRow(int64(1),
//			"Test Product", "http://example.com/image.jpg",
//			"Test Category", "Test Description", 45, 20, 1.00, 100, now, nil)
//		mock.ExpectQuery(`SELECT .* FROM products WHERE id = \$1`).WithArgs(int64(1)).WillReturnRows(rows)
//		cp, err := store.GetByID(context.Background(), int64(1))
//		require.NoError(t, err)
//		require.Equal(t, int64(1), cp.ID)
//		require.Equal(t, "Test Product", cp.Name)
//		require.Equal(t, "http://example.com/image.jpg", cp.Image)
//		require.Equal(t, "Test Category", cp.Category)
//		err = mock.ExpectationsWereMet()
//		require.NoError(t, err)
//	}

func TestProductStore_GetByID(t *testing.T) {
	const query = `SELECT .* FROM products WHERE id = \$1`
	tcs := []struct {
		name string
		id   int64
		// mock را برای این کیس تنظیم می‌کند
		setup func(mock sqlmock.Sqlmock)
		// نتیجه را بررسی می‌کند
		check func(t *testing.T, p *models.Product, err error)
	}{
		{
			name: "success",
			id:   1,
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(productColumns).AddRow(
					int64(1), "Test Product", "http://example.com/image.jpg",
					"Test Category", "Test Description", 45, 20, 10.00, 100,
					time.Now(), nil,
				)
				mock.ExpectQuery(query).WithArgs(int64(1)).WillReturnRows(rows)
			},
			check: func(t *testing.T, p *models.Product, err error) {
				require.NoError(t, err)
				require.Equal(t, int64(1), p.ID)
				require.Equal(t, "Test Product", p.Name)
				require.Equal(t, "Test Category", p.Category)
			},
		},
		{
			name: "not found",
			id:   99,
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WithArgs(int64(99)).
					WillReturnRows(sqlmock.NewRows(productColumns)) // بدون ردیف
			},
			check: func(t *testing.T, p *models.Product, err error) {
				require.ErrorIs(t, err, sql.ErrNoRows)
				require.Nil(t, p)
			},
		},
		{
			name: "database error",
			id:   1,
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WithArgs(int64(1)).
					WillReturnError(sql.ErrConnDone)
			},
			check: func(t *testing.T, p *models.Product, err error) {
				require.ErrorIs(t, err, sql.ErrConnDone)
				require.Nil(t, p)
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			store, mock := GetTestDB(t) // برای هر کیس تازه

			tc.setup(mock)
			p, err := store.GetByID(context.Background(), tc.id)
			tc.check(t, p, err)

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
func TestCreateProduct(t *testing.T) {
	tcs := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock, p *models.Product)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock, p *models.Product) {
				mock.ExpectQuery(`INSERT INTO products`).
					WithArgs(p.Name, p.Image, p.Category, p.Description,
						p.Rating, p.NumReviews, p.Price, p.CountInStock).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))
			},
		},
		{
			name: "insert fails",
			setup: func(mock sqlmock.Sqlmock, p *models.Product) {
				mock.ExpectQuery(`INSERT INTO products`).
					WillReturnError(errors.New("insert failed"))
			},
			wantErr: true,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			store, mock := GetTestDB(t)
			product := &models.Product{
				Name: "Test Product", Image: "http://example.com/image.jpg",
				Category: "Test Category", Description: "Test Description",
				Rating: 45, NumReviews: 20, Price: 10.00, CountInStock: 100,
			}
			tc.setup(mock, product)

			cp, err := store.Create(context.Background(), product)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, int64(1), cp.ID)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
func TestProductStore_Update(t *testing.T) {
	const (
		updateQuery = `UPDATE products SET`
		selectQuery = `SELECT .* FROM products WHERE id = \$1`
	)

	tcs := []struct {
		name  string
		setup func(mock sqlmock.Sqlmock, p *models.Product)
		check func(t *testing.T, got *models.Product, err error)
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock, p *models.Product) {
				mock.ExpectExec(updateQuery).
					WithArgs(p.Name, p.Image, p.Category, p.Description,
						p.Rating, p.NumReviews, p.Price, p.CountInStock, p.ID).
					WillReturnResult(sqlmock.NewResult(0, 1))

				rows := sqlmock.NewRows(productColumns).AddRow(
					p.ID, p.Name, p.Image, p.Category, p.Description,
					p.Rating, p.NumReviews, p.Price, p.CountInStock,
					time.Now(), time.Now(),
				)
				mock.ExpectQuery(selectQuery).WithArgs(p.ID).WillReturnRows(rows)
			},
			check: func(t *testing.T, got *models.Product, err error) {
				require.NoError(t, err)
				require.Equal(t, "Updated Product", got.Name)
				require.Equal(t, 50, got.CountInStock)
			},
		},
		{
			name: "update fails",
			setup: func(mock sqlmock.Sqlmock, p *models.Product) {
				mock.ExpectExec(updateQuery).
					WillReturnError(errors.New("update failed"))
			},
			check: func(t *testing.T, got *models.Product, err error) {
				require.ErrorContains(t, err, "update failed")
				require.Nil(t, got)
			},
		},
		{
			name: "product not found",
			setup: func(mock sqlmock.Sqlmock, p *models.Product) {
				mock.ExpectExec(updateQuery).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectQuery).WithArgs(p.ID).
					WillReturnRows(sqlmock.NewRows(productColumns))
			},
			check: func(t *testing.T, got *models.Product, err error) {
				require.ErrorIs(t, err, sql.ErrNoRows)
				require.Nil(t, got)
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			store, mock := GetTestDB(t)

			product := &models.Product{
				ID:           1,
				Name:         "Updated Product",
				Image:        "http://example.com/image.jpg",
				Category:     "Test Category",
				Description:  "Updated Description",
				Rating:       45,
				NumReviews:   20,
				Price:        15.00,
				CountInStock: 50,
			}

			tc.setup(mock, product)
			got, err := store.Update(context.Background(), product)
			tc.check(t, got, err)

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

//17:23==>2
