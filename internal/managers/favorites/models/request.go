package models

// AddFavoriteRequest тело запроса добавления объявления в избранное
type AddFavoriteRequest struct {
	AdvertisementID string `json:"advertisement_id"`
}

// BulkAddFavoritesRequest тело запроса пакетного добавления в избранное (от 1 до 50 id)
type BulkAddFavoritesRequest struct {
	AdvertisementIDs []string `json:"advertisement_ids"`
}
