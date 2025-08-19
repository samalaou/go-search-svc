package storage

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/samalaou/go-search-svc/internal/search"
)

type PostgresStore struct {
    db *pgxpool.Pool
}

func NewPostgresStore(connString string) (*PostgresStore, error) {
    pool, err := pgxpool.New(context.Background(), connString)
    if err != nil {
        return nil, err
    }
    return &PostgresStore{db: pool}, nil
}

func (s *PostgresStore) Items(ctx context.Context) ([]search.Item, error) {
    rows, err := s.db.Query(ctx, `SELECT id, title, tags FROM items`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var items []search.Item
    for rows.Next() {
        var it search.Item
        if err := rows.Scan(&it.ID, &it.Title, &it.Tags); err != nil {
            return nil, err
        }
        items = append(items, it)
    }
    return items, rows.Err()
}

func (s *PostgresStore) AddItem(ctx context.Context, item search.Item) error {
    _, err := s.db.Exec(ctx,
        `INSERT INTO items (id, title, tags) VALUES ($1, $2, $3)`,
        item.ID, item.Title, item.Tags)
    return err
}
