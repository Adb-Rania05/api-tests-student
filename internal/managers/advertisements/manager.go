package advertisements

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisements"
	advModels "api-tests-template/internal/managers/advertisements/models"
)

// CreateAdvertisement создаёт объявление, проверяет ожидаемый статус и возвращает
// разобранную модель (для 201) вместе с сырым телом для негативных сценариев.
func CreateAdvertisement(t *testing.T, token string, req advModels.CreateAdvertisementRequest, expectedStatus int) (advModels.AdvertisementCreateResponse, []byte) {
	t.Helper()

	resp := advertisements.HttpPostAdvertisement(t, token, req)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Создание объявления: ожидали %d, получили %d", expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	if expectedStatus != http.StatusCreated {
		return advModels.AdvertisementCreateResponse{}, body
	}
	var out advModels.AdvertisementCreateResponse
	require.NoError(t, json.Unmarshal(body, &out))
	return out, body
}

// CreateAdvertisementRaw создаёт объявление из произвольных строковых полей формы.
// Используется для негативных проверок типов полей, например quantity="abc".
func CreateAdvertisementRaw(t *testing.T, token string, fields map[string]string, photos []string, expectedStatus int) []byte {
	t.Helper()

	resp := advertisements.HttpPostAdvertisementRaw(t, token, fields, photos)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Создание объявления из сырых полей: ожидали %d, получили %d", expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// GetAdvertisement читает объявление по id и проверяет ожидаемый статус.
// Пустой токен означает запрос без авторизации.
func GetAdvertisement(t *testing.T, token string, id string, expectedStatus int) []byte {
	t.Helper()

	resp := advertisements.HttpGetAdvertisement(t, token, id)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Получение объявления id=%s: ожидали %d, получили %d", id, expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// UpdateAdvertisement обновляет объявление и проверяет ожидаемый статус, возвращая сырое тело
func UpdateAdvertisement(t *testing.T, token string, id string, req advModels.UpdateAdvertisementRequest, expectedStatus int) []byte {
	t.Helper()

	resp := advertisements.HttpPutAdvertisement(t, token, id, req)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Обновление объявления id=%s: ожидали %d, получили %d", id, expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// DeleteAdvertisement удаляет объявление и проверяет ожидаемый статус.
// Для 204 тело пустое, для негативных кейсов содержит error и message.
func DeleteAdvertisement(t *testing.T, token string, id string, expectedStatus int) []byte {
	t.Helper()

	resp := advertisements.HttpDeleteAdvertisement(t, token, id)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Удаление объявления id=%s: ожидали %d, получили %d", id, expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// DeleteAdvertisementIfExists удаляет объявление при уборке тестовых данных.
// Статусы 403 и 404 считаются нормой (объект уже удалён), неожиданные статусы только логируются:
// очистка не должна ронять зелёный прогон.
func DeleteAdvertisementIfExists(t *testing.T, token string, id string) {
	t.Helper()

	resp := advertisements.HttpDeleteAdvertisement(t, token, id)
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusForbidden, http.StatusNotFound:
		return
	default:
		t.Logf("Cleanup: объявление %s не удалено, неожиданный статус %d", id, resp.StatusCode)
	}
}

// GetAdvertisements запрашивает список объявлений с query-параметрами и проверяет ожидаемый статус
func GetAdvertisements(t *testing.T, params url.Values, expectedStatus int) []byte {
	t.Helper()

	resp := advertisements.HttpGetAdvertisements(t, params)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Список объявлений: ожидали %d, получили %d", expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// GetAdvertisementPhotos возвращает список фото объявления и проверяет ожидаемый статус
func GetAdvertisementPhotos(t *testing.T, token string, adID string, expectedStatus int) []byte {
	t.Helper()

	resp := advertisements.HttpGetAdvertisementPhotos(t, token, adID)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Получение фото объявления id=%s: ожидали %d, получили %d", adID, expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return body
}

// PtrFloat возвращает указатель на переданное значение float64.
// Используется для полей с опциональным значением (например, price).
func PtrFloat(f float64) *float64 {
	return &f
}

// PtrInt возвращает указатель на переданное значение int.
// Используется для полей с опциональным значением (например, quantity).
func PtrInt(i int) *int {
	return &i
}

// PtrString возвращает указатель на переданное значение string.
// Используется для опциональных полей обновления (title, description).
func PtrString(s string) *string {
	return &s
}
