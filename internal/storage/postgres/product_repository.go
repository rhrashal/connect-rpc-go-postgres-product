package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "connectRpcWithGo/internal/pb"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	id := uuid.New().String()
	now := time.Now()

	var expiryTime time.Time
	if req.ExpiryDate != nil {
		expiryTime = req.ExpiryDate.AsTime()
	}

	var product pb.Product
	var dbExpiry, dbCreated, dbUpdated time.Time

	err := r.db.QueryRow(ctx,
		`INSERT INTO products (id, name, expiry_date, price, image, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7)
         RETURNING id, name, expiry_date, price, image, created_at, updated_at`,
		id, req.Name, expiryTime, req.Price, req.Image, now, now,
	).Scan(
		&product.Id, &product.Name, &dbExpiry, &product.Price, &product.Image,
		&dbCreated, &dbUpdated,
	)
	if err != nil {
		return nil, err
	}

	// Convert back to proto Timestamp
	if !dbExpiry.IsZero() {
		product.ExpiryDate = timestamppb.New(dbExpiry)
	}
	product.CreatedAt = timestamppb.New(dbCreated)
	product.UpdatedAt = timestamppb.New(dbUpdated)

	return &product, nil
}
func (r *ProductRepository) GetByID(ctx context.Context, id string) (*pb.Product, error) {
	var product pb.Product
	var expiryDate, createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx,
		`SELECT id, name, expiry_date, price, image, created_at, updated_at
		 FROM products WHERE id = $1`,
		id,
	).Scan(
		&product.Id, &product.Name, &expiryDate, &product.Price, &product.Image,
		&createdAt, &updatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	product.ExpiryDate = timestamppb.New(expiryDate)
	product.CreatedAt = timestamppb.New(createdAt)
	product.UpdatedAt = timestamppb.New(updatedAt)
	return &product, nil
}

func (r *ProductRepository) Update(ctx context.Context, req *pb.UpdateProductRequest) (*pb.Product, error) {
	now := time.Now()
	args := []interface{}{req.Id, now}
	query := `UPDATE products SET updated_at = $2`
	var argIndex = 3

	if req.Name != nil {
		query += `, name = $` + string(rune('0'+argIndex))
		args = append(args, *req.Name)
		argIndex++
	}
	if req.ExpiryDate != nil {
		query += `, expiry_date = $` + string(rune('0'+argIndex))
		args = append(args, req.ExpiryDate.AsTime())
		argIndex++
	}
	if req.Price != nil {
		query += `, price = $` + string(rune('0'+argIndex))
		args = append(args, *req.Price)
		argIndex++
	}
	if req.Image != nil {
		query += `, image = $` + string(rune('0'+argIndex))
		args = append(args, *req.Image)
		argIndex++
	}
	query += ` WHERE id = $1 RETURNING id, name, expiry_date, price, image, created_at, updated_at`

	var product pb.Product
	var expiryDate, createdAt, updatedAt time.Time
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&product.Id, &product.Name, &expiryDate, &product.Price, &product.Image,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	product.ExpiryDate = timestamppb.New(expiryDate)
	product.CreatedAt = timestamppb.New(createdAt)
	product.UpdatedAt = timestamppb.New(updatedAt)
	return &product, nil
}

func (r *ProductRepository) Delete(ctx context.Context, id string) (bool, error) {
	res, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return res.RowsAffected() > 0, nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int32) ([]*pb.Product, int32, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, expiry_date, price, image, created_at, updated_at
		 FROM products
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []*pb.Product
	for rows.Next() {
		var p pb.Product
		var expiryDate, createdAt, updatedAt time.Time
		if err := rows.Scan(&p.Id, &p.Name, &expiryDate, &p.Price, &p.Image, &createdAt, &updatedAt); err != nil {
			return nil, 0, err
		}
		p.ExpiryDate = timestamppb.New(expiryDate)
		p.CreatedAt = timestamppb.New(createdAt)
		p.UpdatedAt = timestamppb.New(updatedAt)
		products = append(products, &p)
	}

	var total int32
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
