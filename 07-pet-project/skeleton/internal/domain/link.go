package domain

import (
	"errors"
	"math/rand"
	"time"
)

// Link представляет сокращённую ссылку.
type Link struct {
	ID        int
	ShortCode string // короткий код, например "x7k2mN"
	LongURL   string // оригинальная длинная ссылка
	Clicks    int    // счётчик переходов
	CreatedAt time.Time
}

// Validate проверяет что ссылка заполнена корректно.
func (l Link) Validate() error {
	if l.LongURL == "" {
		return errors.New("URL не может быть пустым")
	}
	// TODO: добавь проверку что LongURL начинается с http:// или https://
	// Подсказка: используй strings.HasPrefix
	return nil
}

// GenerateCode создаёт случайный короткий код длиной n символов.
func GenerateCode(n int) string {
	// TODO: реализуй генерацию случайного кода из букв и цифр
	// Используй: const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	// Пример: "x7k2mN"

	// Временная реализация - замени её
	_ = rand.New(rand.NewSource(time.Now().UnixNano()))
	return "TODO_CODE"
}
