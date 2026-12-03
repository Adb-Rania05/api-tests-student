package utils

import (
	"fmt"
	"sync/atomic"
	"time"
)

var counter uint64

// UniqueSuffix возвращает короткий уникальный суффикс (последние 6 цифр времени + счётчик)
func UniqueSuffix() string {
	n := atomic.AddUint64(&counter, 1)
	ts := time.Now().UnixNano() % 1000000 // последние 6 цифр
	return fmt.Sprintf("%d_%d", ts, n)
}

// UniqueTitle генерирует уникальное название объявления
func UniqueTitle(prefix string) string {
	return fmt.Sprintf("%s_%s", prefix, UniqueSuffix())
}

// UniqueEmail генерирует уникальный email (гарантированно <= 100 символов)
func UniqueEmail(prefix string) string {
	// Ограничиваем префикс 20 символами, суффикс ~15 символов, итого ~50
	if len(prefix) > 20 {
		prefix = prefix[:20]
	}
	// Используем .com вместо .loc для валидации email
	return fmt.Sprintf("%s_%s@test.com", prefix, UniqueSuffix())
}
