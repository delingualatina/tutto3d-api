package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"tutto3d-api/internal/models"
)

var (
	ErrNotFound = errors.New("product not found")
	ErrConflict = errors.New("product with this id or slug already exists")
)

type ProductFilter struct {
	Category      string
	StockStatus   string
	Featured      *bool
	IncludePaused bool
	Search        string
}

type ProductRepository interface {
	List(ctx context.Context, filter ProductFilter) ([]models.Product, error)
	GetByIDOrSlug(ctx context.Context, idOrSlug string) (*models.Product, error)
	Create(ctx context.Context, p *models.Product) (*models.Product, error)
	Update(ctx context.Context, id string, p *models.Product) (*models.Product, error)
	Upsert(ctx context.Context, p *models.Product) (*models.Product, error)
	SetHero(ctx context.Context, id string) (*models.Product, error)
	TogglePause(ctx context.Context, id string) (*models.Product, error)
	Delete(ctx context.Context, id string) error
	Ping(ctx context.Context) error
}

type PostgresProductRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresProductRepo(pool *pgxpool.Pool) *PostgresProductRepo {
	return &PostgresProductRepo{pool: pool}
}

func (r *PostgresProductRepo) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

const productColumns = `
	id, slug, name, tagline, description,
	category, category_short, price, currency, installments_text,
	image, gallery_images, dimensions, specs, finishes,
	stock_status, stock_text, featured, is_hero, is_paused, rating, reviews_count,
	created_at, updated_at
`

func scanProduct(row pgx.Row) (*models.Product, error) {
	var p models.Product
	var galleryRaw, dimensionsRaw, specsRaw, finishesRaw []byte

	err := row.Scan(
		&p.ID, &p.Slug, &p.Name, &p.Tagline, &p.Description,
		&p.Category, &p.CategoryShort, &p.Price, &p.Currency, &p.InstallmentsText,
		&p.Image, &galleryRaw, &dimensionsRaw, &specsRaw, &finishesRaw,
		&p.StockStatus, &p.StockText, &p.Featured, &p.IsHero, &p.IsPaused, &p.Rating, &p.ReviewsCount,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if len(galleryRaw) > 0 {
		if err := json.Unmarshal(galleryRaw, &p.GalleryImages); err != nil {
			return nil, fmt.Errorf("unmarshal gallery_images: %w", err)
		}
	}
	if p.GalleryImages == nil {
		p.GalleryImages = []string{}
	}

	if len(dimensionsRaw) > 0 {
		if err := json.Unmarshal(dimensionsRaw, &p.Dimensions); err != nil {
			return nil, fmt.Errorf("unmarshal dimensions: %w", err)
		}
	}

	if len(specsRaw) > 0 {
		if err := json.Unmarshal(specsRaw, &p.Specs); err != nil {
			return nil, fmt.Errorf("unmarshal specs: %w", err)
		}
	}

	if len(finishesRaw) > 0 {
		if err := json.Unmarshal(finishesRaw, &p.Finishes); err != nil {
			return nil, fmt.Errorf("unmarshal finishes: %w", err)
		}
	}
	if p.Finishes == nil {
		p.Finishes = []models.MaterialFinish{}
	}

	return &p, nil
}

func marshalJSONFields(p *models.Product) (galleryJSON, dimensionsJSON, specsJSON, finishesJSON string, err error) {
	var b []byte
	if b, err = json.Marshal(p.GalleryImages); err != nil {
		return
	}
	galleryJSON = string(b)

	if b, err = json.Marshal(p.Dimensions); err != nil {
		return
	}
	dimensionsJSON = string(b)

	if b, err = json.Marshal(p.Specs); err != nil {
		return
	}
	specsJSON = string(b)

	if b, err = json.Marshal(p.Finishes); err != nil {
		return
	}
	finishesJSON = string(b)
	return
}

func (r *PostgresProductRepo) List(ctx context.Context, filter ProductFilter) ([]models.Product, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, filter.Category)
		argIdx++
	}
	if filter.StockStatus != "" {
		conditions = append(conditions, fmt.Sprintf("stock_status = $%d", argIdx))
		args = append(args, filter.StockStatus)
		argIdx++
	}
	if filter.Featured != nil {
		conditions = append(conditions, fmt.Sprintf("featured = $%d", argIdx))
		args = append(args, *filter.Featured)
		argIdx++
	}
	if !filter.IncludePaused {
		conditions = append(conditions, "is_paused = FALSE")
	}
	if filter.Search != "" {
		like := "%" + strings.TrimSpace(filter.Search) + "%"
		conditions = append(conditions, fmt.Sprintf(
			"(name ILIKE $%d OR tagline ILIKE $%d OR description ILIKE $%d OR category ILIKE $%d)",
			argIdx, argIdx, argIdx, argIdx,
		))
		args = append(args, like)
		argIdx++
	}

	query := "SELECT " + productColumns + " FROM products"
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY featured DESC, created_at ASC, name ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *PostgresProductRepo) GetByIDOrSlug(ctx context.Context, idOrSlug string) (*models.Product, error) {
	query := "SELECT " + productColumns + " FROM products WHERE id = $1 OR slug = $1 LIMIT 1"
	return scanProduct(r.pool.QueryRow(ctx, query, idOrSlug))
}

func (r *PostgresProductRepo) Create(ctx context.Context, p *models.Product) (*models.Product, error) {
	galleryJSON, dimensionsJSON, specsJSON, finishesJSON, err := marshalJSONFields(p)
	if err != nil {
		return nil, err
	}

	if p.IsPaused {
		p.IsHero = false
	}
	if p.IsHero {
		if _, err := r.pool.Exec(ctx, "UPDATE products SET is_hero = FALSE WHERE is_hero = TRUE"); err != nil {
			return nil, err
		}
	}

	query := `
		INSERT INTO products (
			id, slug, name, tagline, description,
			category, category_short, price, currency, installments_text,
			image, gallery_images, dimensions, specs, finishes,
			stock_status, stock_text, featured, is_hero, is_paused, rating, reviews_count
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12::jsonb, $13::jsonb, $14::jsonb, $15::jsonb,
			$16, $17, $18, $19, $20, $21, $22
		)
		RETURNING ` + productColumns

	created, err := scanProduct(r.pool.QueryRow(ctx, query,
		p.ID, p.Slug, p.Name, p.Tagline, p.Description,
		p.Category, p.CategoryShort, p.Price, p.Currency, p.InstallmentsText,
		p.Image, galleryJSON, dimensionsJSON, specsJSON, finishesJSON,
		p.StockStatus, p.StockText, p.Featured, p.IsHero, p.IsPaused, p.Rating, p.ReviewsCount,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, err
	}
	return created, nil
}

func (r *PostgresProductRepo) Update(ctx context.Context, id string, p *models.Product) (*models.Product, error) {
	galleryJSON, dimensionsJSON, specsJSON, finishesJSON, err := marshalJSONFields(p)
	if err != nil {
		return nil, err
	}

	if p.IsPaused {
		p.IsHero = false
	}
	if p.IsHero {
		if _, err := r.pool.Exec(ctx, "UPDATE products SET is_hero = FALSE WHERE is_hero = TRUE AND id <> $1 AND slug <> $1", id); err != nil {
			return nil, err
		}
	}

	query := `
		UPDATE products SET
			slug = $2,
			name = $3,
			tagline = $4,
			description = $5,
			category = $6,
			category_short = $7,
			price = $8,
			currency = $9,
			installments_text = $10,
			image = $11,
			gallery_images = $12::jsonb,
			dimensions = $13::jsonb,
			specs = $14::jsonb,
			finishes = $15::jsonb,
			stock_status = $16,
			stock_text = $17,
			featured = $18,
			is_hero = $19,
			is_paused = $20,
			rating = $21,
			reviews_count = $22
		WHERE id = $1 OR slug = $1
		RETURNING ` + productColumns

	updated, err := scanProduct(r.pool.QueryRow(ctx, query,
		id, p.Slug, p.Name, p.Tagline, p.Description,
		p.Category, p.CategoryShort, p.Price, p.Currency, p.InstallmentsText,
		p.Image, galleryJSON, dimensionsJSON, specsJSON, finishesJSON,
		p.StockStatus, p.StockText, p.Featured, p.IsHero, p.IsPaused, p.Rating, p.ReviewsCount,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, err
	}
	return updated, nil
}

func (r *PostgresProductRepo) SetHero(ctx context.Context, id string) (*models.Product, error) {
	if _, err := r.pool.Exec(ctx, "UPDATE products SET is_hero = FALSE WHERE is_hero = TRUE AND id <> $1 AND slug <> $1", id); err != nil {
		return nil, err
	}
	query := `UPDATE products SET is_hero = TRUE, is_paused = FALSE WHERE id = $1 OR slug = $1 RETURNING ` + productColumns
	return scanProduct(r.pool.QueryRow(ctx, query, id))
}

func (r *PostgresProductRepo) TogglePause(ctx context.Context, id string) (*models.Product, error) {
	query := `
		UPDATE products
		SET is_paused = NOT is_paused,
			is_hero = CASE WHEN NOT is_paused THEN FALSE ELSE is_hero END
		WHERE id = $1 OR slug = $1
		RETURNING ` + productColumns
	return scanProduct(r.pool.QueryRow(ctx, query, id))
}

func (r *PostgresProductRepo) Upsert(ctx context.Context, p *models.Product) (*models.Product, error) {
	galleryJSON, dimensionsJSON, specsJSON, finishesJSON, err := marshalJSONFields(p)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO products (
			id, slug, name, tagline, description,
			category, category_short, price, currency, installments_text,
			image, gallery_images, dimensions, specs, finishes,
			stock_status, stock_text, featured, rating, reviews_count
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12::jsonb, $13::jsonb, $14::jsonb, $15::jsonb,
			$16, $17, $18, $19, $20
		)
		ON CONFLICT (id) DO UPDATE SET
			slug = EXCLUDED.slug,
			name = EXCLUDED.name,
			tagline = EXCLUDED.tagline,
			description = EXCLUDED.description,
			category = EXCLUDED.category,
			category_short = EXCLUDED.category_short,
			price = EXCLUDED.price,
			currency = EXCLUDED.currency,
			installments_text = EXCLUDED.installments_text,
			image = EXCLUDED.image,
			gallery_images = EXCLUDED.gallery_images,
			dimensions = EXCLUDED.dimensions,
			specs = EXCLUDED.specs,
			finishes = EXCLUDED.finishes,
			stock_status = EXCLUDED.stock_status,
			stock_text = EXCLUDED.stock_text,
			featured = EXCLUDED.featured,
			rating = EXCLUDED.rating,
			reviews_count = EXCLUDED.reviews_count
		RETURNING ` + productColumns

	return scanProduct(r.pool.QueryRow(ctx, query,
		p.ID, p.Slug, p.Name, p.Tagline, p.Description,
		p.Category, p.CategoryShort, p.Price, p.Currency, p.InstallmentsText,
		p.Image, galleryJSON, dimensionsJSON, specsJSON, finishesJSON,
		p.StockStatus, p.StockText, p.Featured, p.Rating, p.ReviewsCount,
	))
}

func (r *PostgresProductRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM products WHERE id = $1 OR slug = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
