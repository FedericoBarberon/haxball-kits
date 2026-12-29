package postgres

import (
	"context"
	"io/fs"
	"math"
	"strconv"
	"testing"
)

func TestList_ZeroPageSizeReturnsNonNilEmptySlice(t *testing.T) {
	shirts, err := NewShirtRepository(nil).List(context.Background(), 1, 0)
	if err != nil {
		t.Fatalf("List() error = %v, want nil", err)
	}
	if shirts == nil {
		t.Fatal("List() returned nil, want non-nil empty slice")
	}
	if len(shirts) != 0 {
		t.Errorf("len(List()) = %d, want 0", len(shirts))
	}
}

func TestList_OffsetOverflowReturnsNonNilEmptySlice(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("int64 pagination overflow is not reachable with 32-bit int values")
	}

	shirts, err := NewShirtRepository(nil).List(context.Background(), math.MaxInt, math.MaxInt)
	if err != nil {
		t.Fatalf("List() error = %v, want nil", err)
	}
	if shirts == nil {
		t.Fatal("List() returned nil, want non-nil empty slice")
	}
	if len(shirts) != 0 {
		t.Errorf("len(List()) = %d, want 0", len(shirts))
	}
}

func TestLoadMigrations_ReturnsOrderedMigrations(t *testing.T) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		t.Fatalf("read embedded migrations: %v", err)
	}

	migrations, err := loadMigrations(entries)
	if err != nil {
		t.Fatalf("loadMigrations() error = %v", err)
	}
	if len(migrations) != 2 {
		t.Fatalf("len(migrations) = %d, want 2", len(migrations))
	}
	if migrations[0].version != 1 || migrations[1].version != 2 {
		t.Errorf("migration versions = %d, %d; want 1, 2", migrations[0].version, migrations[1].version)
	}
}
