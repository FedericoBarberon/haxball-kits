package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"haxball-kits/internal/repository/postgres"
	"haxball-kits/internal/repositorycontract"
)

func TestShirtRepository_Contract(t *testing.T) {
	dsn, adminDB := openTestAdminDatabase(t)
	var schemas []string
	var databases []*sql.DB
	t.Cleanup(func() {
		for _, db := range databases {
			if err := db.Close(); err != nil {
				t.Errorf("close contract database: %v", err)
			}
		}
		for _, schema := range schemas {
			if _, err := adminDB.ExecContext(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
				t.Errorf("drop isolated contract schema: %v", err)
			}
		}
		if err := adminDB.Close(); err != nil {
			t.Errorf("close admin database: %v", err)
		}
	})

	schemaNumber := 0
	newRepository := func() repository.ShirtRepository {
		schemaNumber++
		schema := fmt.Sprintf("hk_repo_contract_%d_%d", time.Now().UnixNano(), schemaNumber)
		if _, err := adminDB.ExecContext(context.Background(), "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
			t.Fatalf("create isolated contract schema: %v", err)
		}
		schemas = append(schemas, schema)

		config, err := pgx.ParseConfig(dsn)
		if err != nil {
			t.Fatal("TEST_DATABASE_URL is invalid; connection details are redacted")
		}
		config.RuntimeParams["search_path"] = schema
		db := stdlib.OpenDB(*config)
		db.SetMaxOpenConns(2)
		databases = append(databases, db)
		if err := db.PingContext(context.Background()); err != nil {
			t.Fatalf("connect to isolated contract schema: %v", err)
		}
		if err := postgres.Migrate(context.Background(), db); err != nil {
			t.Fatalf("migrate isolated contract schema: %v", err)
		}
		return postgres.NewShirtRepository(db)
	}

	repositorycontract.RunShirtRepositoryContract(t, newRepository)
}

func TestShirtRepository_PersistsAcrossConnections(t *testing.T) {
	dsn, adminDB := openTestAdminDatabase(t)
	schema := fmt.Sprintf("hk_repo_restart_%d", time.Now().UnixNano())
	if _, err := adminDB.ExecContext(context.Background(), "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatalf("create isolated persistence schema: %v", err)
	}

	var databases []*sql.DB
	t.Cleanup(func() {
		for _, db := range databases {
			if err := db.Close(); err != nil {
				t.Errorf("close persistence test database: %v", err)
			}
		}
		if _, err := adminDB.ExecContext(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
			t.Errorf("drop isolated persistence schema: %v", err)
		}
		if err := adminDB.Close(); err != nil {
			t.Errorf("close persistence admin database: %v", err)
		}
	})

	openSchemaConnection := func() *sql.DB {
		config, err := pgx.ParseConfig(dsn)
		if err != nil {
			t.Fatal("TEST_DATABASE_URL is invalid; connection details are redacted")
		}
		config.RuntimeParams["search_path"] = schema
		db := stdlib.OpenDB(*config)
		db.SetMaxOpenConns(2)
		databases = append(databases, db)
		if err := db.PingContext(context.Background()); err != nil {
			t.Fatalf("connect to isolated persistence schema: %v", err)
		}
		return db
	}

	firstDB := openSchemaConnection()
	if err := postgres.Migrate(context.Background(), firstDB); err != nil {
		t.Fatalf("migrate isolated persistence schema: %v", err)
	}
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	want := domain.Shirt{
		ID:             "persist-across-connections",
		Name:           "Persistent",
		Angle:          180,
		TextColor:      "#abcdef",
		Colors:         []string{"#123456", "#fedcba"},
		CreatedAt:      createdAt,
		OwnerTokenHash: "owner-token-hash",
	}
	if err := postgres.NewShirtRepository(firstDB).Create(context.Background(), want); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := firstDB.Close(); err != nil {
		t.Fatalf("close first database connection pool: %v", err)
	}

	secondDB := openSchemaConnection()
	got, err := postgres.NewShirtRepository(secondDB).Get(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("Get() after reopening database: %v", err)
	}
	if got.ID != want.ID || got.Name != want.Name || got.Angle != want.Angle || got.TextColor != want.TextColor || !got.CreatedAt.Equal(want.CreatedAt) || got.OwnerTokenHash != want.OwnerTokenHash {
		t.Errorf("Get() after reopening = %#v, want %#v", got, want)
	}
	if !slices.Equal(got.Colors, want.Colors) {
		t.Errorf("colors after reopening = %#v, want %#v", got.Colors, want.Colors)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	db := newIsolatedSchemaDatabase(t)
	for attempt := 0; attempt < 2; attempt++ {
		if err := postgres.Migrate(context.Background(), db); err != nil {
			t.Fatalf("Migrate() attempt %d: %v", attempt+1, err)
		}
	}

	var count int
	if err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	if count != 2 {
		t.Errorf("applied migration count = %d, want 2", count)
	}
}

func TestShirtRepository_CapacityLimit(t *testing.T) {
	db := newIsolatedSchemaDatabase(t)
	ctx := context.Background()
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate isolated capacity schema: %v", err)
	}
	repo := postgres.NewShirtRepositoryWithMaxShirts(db, 2)
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	makeShirt := func(id string) domain.Shirt {
		return domain.Shirt{
			ID:             id,
			Name:           "Classic",
			Angle:          180,
			TextColor:      "#abcdef",
			Colors:         []string{"#123456"},
			CreatedAt:      createdAt,
			OwnerTokenHash: "owner-token-hash",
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

	if err := repo.DeleteOwned(ctx, "1", "owner-token-hash"); err != nil {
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

func openTestAdminDatabase(t *testing.T) (string, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests against a dedicated test database")
	}

	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is invalid; connection details are redacted")
	}
	db := stdlib.OpenDB(*config)
	db.SetMaxOpenConns(2)
	if err := db.PingContext(context.Background()); err != nil {
		_ = db.Close()
		t.Fatalf("cannot connect to TEST_DATABASE_URL: %v", err)
	}
	return dsn, db
}

func newIsolatedSchemaDatabase(t *testing.T) *sql.DB {
	t.Helper()
	dsn, adminDB := openTestAdminDatabase(t)
	schema := fmt.Sprintf("hk_repo_migration_%d", time.Now().UnixNano())
	if _, err := adminDB.ExecContext(context.Background(), "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatalf("create isolated migration schema: %v", err)
	}

	var db *sql.DB
	t.Cleanup(func() {
		if db != nil {
			if err := db.Close(); err != nil {
				t.Errorf("close isolated migration database: %v", err)
			}
		}
		if _, err := adminDB.ExecContext(context.Background(), "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
			t.Errorf("drop isolated migration schema: %v", err)
		}
		if err := adminDB.Close(); err != nil {
			t.Errorf("close migration admin database: %v", err)
		}
	})

	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is invalid; connection details are redacted")
	}
	config.RuntimeParams["search_path"] = schema
	db = stdlib.OpenDB(*config)
	db.SetMaxOpenConns(2)
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("connect to isolated migration schema: %v", err)
	}
	return db
}
