package service

import (
	"context"
	"fmt"

	"github.com/yourname/shortener/internal/domain"
	"github.com/yourname/shortener/internal/repository"
)

// LinkService - бизнес-логика сервиса сокращения ссылок.
type LinkService struct {
	repo repository.LinkRepository
	// TODO: добавь поле cache для Redis и передавай его в NewLinkService вторым параметром
}

// NewLinkService создаёт сервис с внедрёнными зависимостями.
func NewLinkService(repo repository.LinkRepository) *LinkService {
	return &LinkService{repo: repo}
}

// Shorten создаёт короткую ссылку для длинного URL.
func (s *LinkService) Shorten(ctx context.Context, longURL string) (domain.Link, error) {
	link := domain.Link{LongURL: longURL}

	if err := link.Validate(); err != nil {
		return domain.Link{}, fmt.Errorf("невалидный URL: %w", err)
	}

	// TODO: генерируй короткий код через domain.GenerateCode(6)
	// TODO: проверяй что код уникален (попробуй найти в репозитории, если нашёл - генерируй снова)
	link.ShortCode = domain.GenerateCode(6)

	return s.repo.Save(ctx, link)
}

// Resolve находит длинную ссылку по короткому коду.
// Сначала проверяет кеш, потом базу данных.
func (s *LinkService) Resolve(ctx context.Context, code string) (domain.Link, error) {
	// TODO: проверь кеш Redis сначала
	// cached, err := s.cache.Get(ctx, code)
	// if err == nil { return cached, nil }

	link, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		return domain.Link{}, fmt.Errorf("ссылка не найдена: %w", err)
	}

	// TODO: сохрани в кеш на 1 час
	// s.cache.Set(ctx, code, link, time.Hour)

	// Увеличиваем счётчик в фоне (не блокируем ответ)
	go func() {
		_ = s.repo.IncrementClicks(context.Background(), code)
	}()

	return link, nil
}

// Stats возвращает статистику по ссылке.
func (s *LinkService) Stats(ctx context.Context, code string) (domain.Link, error) {
	return s.repo.FindByCode(ctx, code)
}
