package advertisements

import (
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"testing"

	"api-tests-template/internal/constants/path"
	advModels "api-tests-template/internal/managers/advertisements/models"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// HttpPostAdvertisement отправляет multipart-форму создания объявления из типизированной модели
func HttpPostAdvertisement(t *testing.T, token string, req advModels.CreateAdvertisementRequest) *http.Response {
	builder := apiRunner.GetRunner().Auth(token).Create().
		Post(path.AdvertisementPath).
		MultipartFormData("title", req.Title).
		MultipartFormData("description", req.Description)

	if req.Price != nil {
		builder = builder.MultipartFormData("price", strconv.FormatFloat(*req.Price, 'f', -1, 64))
	}
	if req.Quantity != nil {
		builder = builder.MultipartFormData("quantity", strconv.Itoa(*req.Quantity))
	}
	for _, p := range req.PhotoPaths {
		builder = builder.MultipartFile("photos", p)
	}

	return builder.Expect(t).End().Response
}

// HttpPostAdvertisementRaw отправляет multipart-форму с произвольными строковыми значениями полей.
// Нужен для негативных проверок типов (например, quantity="abc"), которые нельзя выразить
// типизированной моделью CreateAdvertisementRequest. Поля отправляются в отсортированном порядке.
func HttpPostAdvertisementRaw(t *testing.T, token string, fields map[string]string, photoPaths []string) *http.Response {
	builder := apiRunner.GetRunner().Auth(token).Create().Post(path.AdvertisementPath)

	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		builder = builder.MultipartFormData(k, fields[k])
	}
	for _, p := range photoPaths {
		builder = builder.MultipartFile("photos", p)
	}

	return builder.Expect(t).End().Response
}

// HttpGetAdvertisement отправляет GET /advertisement?id=... (пустой токен — запрос без авторизации)
func HttpGetAdvertisement(t *testing.T, token string, id string) *http.Response {
	if token != "" {
		return apiRunner.GetRunner().Auth(token).Create().Get(path.AdvertisementPath).
			Query("id", id).Expect(t).End().Response
	}
	return apiRunner.GetRunner().Create().Get(path.AdvertisementPath).
		Query("id", id).Expect(t).End().Response
}

// HttpPutAdvertisement отправляет PUT /advertisement?id=... с JSON-телом обновления
func HttpPutAdvertisement(t *testing.T, token string, id string, req advModels.UpdateAdvertisementRequest) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().
		Put(path.AdvertisementPath).
		Query("id", id).
		ContentType("application/json").
		JSON(req).
		Expect(t).
		End().Response
}

// HttpDeleteAdvertisement отправляет DELETE /advertisement?id=...
func HttpDeleteAdvertisement(t *testing.T, token string, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().
		Delete(path.AdvertisementPath).
		Query("id", id).
		Expect(t).
		End().Response
}

// HttpGetAdvertisements отправляет GET /advertisements с произвольными query-параметрами
func HttpGetAdvertisements(t *testing.T, params url.Values) *http.Response {
	r := apiRunner.GetRunner().Create().Get(path.AdvertisementsPath)
	for k, vs := range params {
		for _, v := range vs {
			r = r.Query(k, v)
		}
	}
	return r.Expect(t).End().Response
}

// HttpGetAdvertisementPhotos отправляет GET /advertisements/{id}/photos
func HttpGetAdvertisementPhotos(t *testing.T, token string, adID string) *http.Response {
	photosPath := "/advertisements/" + adID + "/photos"
	return apiRunner.GetRunner().Auth(token).Create().
		Get(photosPath).
		Expect(t).End().Response
}
