package models

import advModels "api-tests-template/internal/managers/advertisements/models"

// FavoriteResponse ответ при добавлении объявления в избранное
type FavoriteResponse struct {
	FavoriteID    string                          `json:"favorite_id"`
	AddedAt       string                          `json:"added_at"`
	Advertisement advModels.AdvertisementResponse `json:"advertisement"`
}

// FavoriteItem элемент списка избранного
type FavoriteItem = FavoriteResponse

// FavoriteListResponse постраничный список избранного
type FavoriteListResponse struct {
	Items      []FavoriteItem `json:"items"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	Total      int            `json:"total"`
	TotalPages int            `json:"total_pages"`
}

// BulkAddFavoritesResult результат пакетного слияния избранного:
// какие id добавлены, пропущены, не найдены и достигнут ли лимит
type BulkAddFavoritesResult struct {
	Added        []string `json:"added"`
	Skipped      []string `json:"skipped"`
	NotFound     []string `json:"not_found"`
	LimitReached bool     `json:"limit_reached"`
}
