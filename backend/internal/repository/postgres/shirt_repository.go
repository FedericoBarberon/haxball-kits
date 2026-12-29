package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
)

type ShirtRepository struct {
	db *sql.DB
}

// NewShirtRepository returns a PostgreSQL-backed implementation of ShirtRepository.
func NewShirtRepository(db *sql.DB) *ShirtRepository {
	return &ShirtRepository{db: db}
}

func (r *ShirtRepository) List(ctx context.Context, page, pageSize int) ([]domain.Shirt, error) {
	if page < 1 || pageSize < 0 {
		return nil, fmt.Errorf("invalid pagination values: page=%d pageSize=%d", page, pageSize)
	}
	if pageSize == 0 {
		return []domain.Shirt{}, nil
	}

	pageOffset := int64(page - 1)
	pageLimit := int64(pageSize)
	if pageOffset > math.MaxInt64/pageLimit {
		return []domain.Shirt{}, nil
	}
	offset := pageOffset * pageLimit

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, angle, text_color, colors, created_at, owner_token_hash
		FROM shirts
		ORDER BY created_at DESC, name COLLATE "C" ASC, id COLLATE "C" ASC
		LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, unknownError("list shirts", err)
	}
	defer rows.Close()

	shirts := make([]domain.Shirt, 0)
	for rows.Next() {
		shirt, err := scanShirt(rows)
		if err != nil {
			return nil, unknownError("scan listed shirt", err)
		}
		shirts = append(shirts, shirt)
	}
	if err := rows.Err(); err != nil {
		return nil, unknownError("iterate shirts", err)
	}
	return shirts, nil
}

func (r *ShirtRepository) Create(ctx context.Context, shirt domain.Shirt) error {
	colors, err := json.Marshal(shirt.Colors)
	if err != nil {
		return unknownError("encode shirt colors", err)
	}

	result, err := r.db.ExecContext(ctx, `
		INSERT INTO shirts (id, name, angle, text_color, colors, created_at, owner_token_hash)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7)
		ON CONFLICT (id) DO NOTHING`,
		shirt.ID,
		shirt.Name,
		shirt.Angle,
		shirt.TextColor,
		string(colors),
		shirt.CreatedAt,
		shirt.OwnerTokenHash,
	)
	if err != nil {
		return unknownError("create shirt", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return unknownError("check created shirt", err)
	}
	if rowsAffected == 0 {
		return repository.ErrAlreadyExists
	}
	return nil
}

func (r *ShirtRepository) Total(ctx context.Context) (int, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM shirts").Scan(&total); err != nil {
		return 0, unknownError("count shirts", err)
	}
	if total > int64(math.MaxInt) {
		return 0, unknownError("count shirts", errors.New("count exceeds platform int range"))
	}
	return int(total), nil
}

func (r *ShirtRepository) Get(ctx context.Context, id string) (domain.Shirt, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, angle, text_color, colors, created_at, owner_token_hash
		FROM shirts
		WHERE id = $1`, id)

	shirt, err := scanShirt(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Shirt{}, repository.ErrNotFound
	}
	if err != nil {
		return domain.Shirt{}, unknownError("get shirt", err)
	}
	return shirt, nil
}

func (r *ShirtRepository) DeleteOwned(ctx context.Context, id, ownerTokenHash string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM shirts WHERE id = $1 AND owner_token_hash = $2", id, ownerTokenHash)
	if err != nil {
		return unknownError("delete shirt", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return unknownError("check deleted shirt", err)
	}
	if rowsAffected > 0 {
		return nil
	}

	var exists bool
	if err := r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM shirts WHERE id = $1)", id).Scan(&exists); err != nil {
		return unknownError("check shirt existence for deletion", err)
	}
	if exists {
		return repository.ErrNotOwner
	}
	return repository.ErrNotFound
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanShirt(row rowScanner) (domain.Shirt, error) {
	var shirt domain.Shirt
	var colors []byte
	if err := row.Scan(
		&shirt.ID,
		&shirt.Name,
		&shirt.Angle,
		&shirt.TextColor,
		&colors,
		&shirt.CreatedAt,
		&shirt.OwnerTokenHash,
	); err != nil {
		return domain.Shirt{}, err
	}
	if err := json.Unmarshal(colors, &shirt.Colors); err != nil {
		return domain.Shirt{}, err
	}
	if shirt.Colors == nil {
		shirt.Colors = []string{}
	}
	return shirt, nil
}

func unknownError(operation string, err error) error {
	return repository.UnknownError{Err: fmt.Errorf("postgres %s: %w", operation, err)}
}

var _ repository.ShirtRepository = (*ShirtRepository)(nil)
