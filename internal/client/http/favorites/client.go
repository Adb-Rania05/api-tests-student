package favorites

import (
	"net/http"
	"net/url"
	"testing"

	"api-tests-template/internal/constants/path"
	favModels "api-tests-template/internal/managers/favorites/models"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// HttpPostFavorite отправляет POST /favorites с телом добавления
func HttpPostFavorite(t *testing.T, token string, req favModels.AddFavoriteRequest) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().
		Post(path.FavoritesPath).
		ContentType("application/json").
		JSON(req).
		Expect(t).
		End().Response
}

// HttpGetFavorites отправляет GET /favorites без параметров
func HttpGetFavorites(t *testing.T, token string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().
		Get(path.FavoritesPath).
		Expect(t).
		End().Response
}

// HttpGetFavoritesWithParams отправляет GET /favorites с произвольными query-параметрами.
// Нужен для проверки пагинации и сортировки, в том числе недопустимых значений.
func HttpGetFavoritesWithParams(t *testing.T, token string, params url.Values) *http.Response {
	r := apiRunner.GetRunner().Auth(token).Create().Get(path.FavoritesPath)
	for k, vs := range params {
		for _, v := range vs {
			r = r.Query(k, v)
		}
	}
	return r.Expect(t).End().Response
}

// HttpDeleteFavorite отправляет DELETE /favorites/{ad_id}
func HttpDeleteFavorite(t *testing.T, token string, adID string) *http.Response {
	deletePath := "/favorites/" + adID
	return apiRunner.GetRunner().Auth(token).Create().
		Delete(deletePath).
		Expect(t).
		End().Response
}

// HttpPostFavoritesBulk отправляет POST /favorites/bulk с пакетом id объявлений
func HttpPostFavoritesBulk(t *testing.T, token string, req favModels.BulkAddFavoritesRequest) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().
		Post(path.FavoritesBulkPath).
		ContentType("application/json").
		JSON(req).
		Expect(t).
		End().Response
}
