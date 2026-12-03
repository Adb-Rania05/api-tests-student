// Package constants хранит общие значения тестовых сценариев: тестовые данные,
// границы из контракта API и повторяющиеся тексты ответов стенда.
package constants

import "time"

// Тестовые данные и режимы запуска.
const (
	// NonexistentUUID — валидный по формату UUID, которого заведомо нет в системе.
	NonexistentUUID = "11111111-2222-3333-4444-555555555555"
	// InvalidUUID — строка, не проходящая парсинг UUID (ожидается 400).
	InvalidUUID = "not-an-uuid"
	// TestUserPassword — пароль одноразовых пользователей, которых создают тесты.
	TestUserPassword = "TestPass123!" // #nosec G101 -- не секрет: одноразовый тестовый аккаунт
	// ThrottlePause — пауза между тестами, чтобы не срабатывал rate limiting стенда.
	ThrottlePause = 5 * time.Second
)

// Границы из swagger, подтверждённые ответами стенда.
const (
	// MaxListLimit — максимальный limit для GET /advertisements и GET /my/advertisements.
	MaxListLimit = 50
	// TooBigListLimit — заведомо недопустимый limit (ожидается 400).
	TooBigListLimit = 100
	// MaxTitleLength — максимальная длина title при создании объявления.
	MaxTitleLength = 50
	// MaxPhotos — максимальное число фото при создании объявления.
	MaxPhotos = 3
	// BulkMaxItems — максимальный размер пакета POST /favorites/bulk.
	BulkMaxItems = 50
)

// Коды ошибок: поле error в ответах стенда.
const (
	ErrInvalidRequest = "invalid_request"
	ErrUnauthorized   = "unauthorized"
	ErrNotFound       = "not_found"
	ErrAccessDenied   = "access_denied"
	ErrForbidden      = "forbidden"
	ErrAlreadyExists  = "already_exists"
)

// Повторяющиеся тексты ошибок: поле message в ответах стенда.
const (
	MsgAdvertisementNotFound  = "Advertisement not found"
	MsgFavoriteNotFound       = "Favorite entry not found"
	MsgInvalidOrExpiredAuth   = "Invalid or expired token"
	MsgAuthHeaderRequired     = "Authorization header required"
	MsgDeleteOwnOnly          = "You can only delete your own advertisements"
	MsgUpdateOwnOnly          = "You can only update your own advertisements"
	MsgOwnAdInFavorites       = "Cannot add own advertisement to favorites"
	MsgAlreadyInFavorites     = "Advertisement is already in favorites"
	MsgInvalidAdvertisementID = "Invalid advertisement ID"
)
