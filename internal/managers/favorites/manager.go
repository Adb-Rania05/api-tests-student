package favorites

import (
	"io"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/favorites"
	favModels "api-tests-template/internal/managers/favorites/models"
)

// AddFavorite добавляет объявление в избранное и проверяет ожидаемый статус
func AddFavorite(t *testing.T, token string, adID string, expectedStatus int) []byte {
	t.Helper()

	req := favModels.AddFavoriteRequest{AdvertisementID: adID}
	resp := favorites.HttpPostFavorite(t, token, req)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Добавление в избранное ad=%s: ожидали %d, получили %d", adID, expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// GetFavorites возвращает список избранного и проверяет ожидаемый статус
func GetFavorites(t *testing.T, token string, expectedStatus int) []byte {
	t.Helper()

	resp := favorites.HttpGetFavorites(t, token)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Получение избранного: ожидали %d, получили %d", expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// GetFavoritesWithParams возвращает список избранного с query-параметрами
// (page, page_size, sort_by, sort_order) и проверяет ожидаемый статус
func GetFavoritesWithParams(t *testing.T, token string, params url.Values, expectedStatus int) []byte {
	t.Helper()

	resp := favorites.HttpGetFavoritesWithParams(t, token, params)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Получение избранного с параметрами %s: ожидали %d, получили %d", params.Encode(), expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// DeleteFavorite удаляет объявление из избранного и проверяет ожидаемый статус
func DeleteFavorite(t *testing.T, token string, adID string, expectedStatus int) []byte {
	t.Helper()

	resp := favorites.HttpDeleteFavorite(t, token, adID)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Удаление из избранного ad=%s: ожидали %d, получили %d", adID, expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// BulkAddFavorites добавляет пакет объявлений в избранное и проверяет ожидаемый статус
func BulkAddFavorites(t *testing.T, token string, ids []string, expectedStatus int) []byte {
	t.Helper()

	req := favModels.BulkAddFavoritesRequest{AdvertisementIDs: ids}
	resp := favorites.HttpPostFavoritesBulk(t, token, req)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Пакетное добавление в избранное: ожидали %d, получили %d", expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}
