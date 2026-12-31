package memory_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"haxball-kits/internal/repository/memory"
)

func TestShirtRepository_CapacityLimit(t *testing.T) {
	repo := memory.NewShirtRepositoryWithMaxShirts(2)
	ctx := context.Background()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	makeShirt := func(id string) domain.Shirt {
		return domain.Shirt{
			ID:             id,
			Name:           "Classic",
			Angle:          180,
			TextColor:      "#abcdef",
			Colors:         []string{"#123456"},
			CreatedAt:      now,
			OwnerTokenHash: "hash",
		}
	}

	if err := repo.Create(ctx, makeShirt("1")); err != nil {
		t.Fatalf("Create(1) unexpected error: %v", err)
	}
	if err := repo.Create(ctx, makeShirt("2")); err != nil {
		t.Fatalf("Create(2) unexpected error: %v", err)
	}
	if err := repo.Create(ctx, makeShirt("3")); !errors.Is(err, repository.ErrCapacityExceeded) {
		t.Fatalf("Create(3) error = %v, want ErrCapacityExceeded", err)
	}
	if err := repo.Create(ctx, makeShirt("2")); !errors.Is(err, repository.ErrAlreadyExists) {
		t.Fatalf("Create(duplicate at capacity) error = %v, want ErrAlreadyExists", err)
	}

	if err := repo.DeleteOwned(ctx, "1", "hash"); err != nil {
		t.Fatalf("DeleteOwned(1) unexpected error: %v", err)
	}
	if err := repo.Create(ctx, makeShirt("3")); err != nil {
		t.Fatalf("Create(3) after delete unexpected error: %v", err)
	}
	total, err := repo.Total(ctx)
	if err != nil {
		t.Fatalf("Total() unexpected error: %v", err)
	}
	if total != 2 {
		t.Errorf("Total() = %d, want 2", total)
	}
}
