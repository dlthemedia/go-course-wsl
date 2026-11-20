package repository

import (
	"context"

	"github.com/yourname/shortener/internal/domain"
)

// LinkRepository - интерфейс для работы с хранилищем ссылок.
// Service работает только с этим интерфейсом, не зная про PostgreSQL.
type LinkRepository interface {
	Save(ctx context.Context, link domain.Link) (domain.Link, error)
	FindByCode(ctx context.Context, code string) (domain.Link, error)
	IncrementClicks(ctx context.Context, code string) error
}

// TODO: создай структуру PostgresLinkRepository с полем db *pgxpool.Pool
// type PostgresLinkRepository struct {
//     db *pgxpool.Pool
// }

// TODO: создай конструктор NewLinkRepository(db *pgxpool.Pool) *PostgresLinkRepository

// TODO: реализуй метод Save - вставь ссылку в таблицу links и верни с заполненным ID и CreatedAt
// SQL: INSERT INTO links (short_code, long_url) VALUES ($1, $2) RETURNING id, created_at

// TODO: реализуй метод FindByCode - найди ссылку по короткому коду
// SQL: SELECT id, short_code, long_url, clicks, created_at FROM links WHERE short_code = $1

// TODO: реализуй метод IncrementClicks - увеличь счётчик кликов на 1
// SQL: UPDATE links SET clicks = clicks + 1 WHERE short_code = $1

// Заглушка чтобы файл компилировался
var _ LinkRepository = (*stubRepo)(nil)

type stubRepo struct{}

func (s *stubRepo) Save(_ context.Context, link domain.Link) (domain.Link, error) {
	return link, nil
}
func (s *stubRepo) FindByCode(_ context.Context, _ string) (domain.Link, error) {
	return domain.Link{}, nil
}
func (s *stubRepo) IncrementClicks(_ context.Context, _ string) error { return nil }
