package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/auth"
	"api-tests-template/internal/constants"
	"api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/utils"
)

// Login авторизует пользователя и возвращает токен с данными профиля.
// Креды приходят из переменных окружения TEST_LOGIN и TEST_PASSWORD.
func Login(t *testing.T, username, password string) models.LoginOkResponse {
	t.Helper()

	require.NotEmpty(t, username, "Отсутствует логин пользователя")
	require.NotEmpty(t, password, "Отсутствует пароль пользователя")

	request := models.LoginRequest{Email: username, Password: password}
	loginRawResponse := auth.HttpPostAuthLogin(t, request)
	defer loginRawResponse.Body.Close()

	require.Equal(t, http.StatusOK, loginRawResponse.StatusCode,
		"Логин должен вернуть 200, получили %d", loginRawResponse.StatusCode)

	body, err := io.ReadAll(loginRawResponse.Body)
	require.NoError(t, err)

	var resp models.LoginOkResponse
	require.NoError(t, json.Unmarshal(body, &resp))
	return resp
}

// Register регистрирует пользователя, проверяет ожидаемый статус и возвращает
// разобранный ответ (для 201) вместе с сырым телом — оно нужно негативным сценариям.
func Register(t *testing.T, req models.RegisterRequest, expectedStatus int) (models.RegisterOkResponse, []byte) {
	t.Helper()

	resp := auth.HttpPostAuthRegister(t, req)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode,
		"Регистрация должна вернуть %d, получили %d", expectedStatus, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	if expectedStatus != http.StatusCreated {
		return models.RegisterOkResponse{}, body
	}
	var out models.RegisterOkResponse
	require.NoError(t, json.Unmarshal(body, &out))
	return out, body
}

// RegisterUniqueUser регистрирует одноразового пользователя со случайным email
// и общим тестовым паролем. Нужен сценариям, где требуется «чужой» владелец объявления.
// Заменяет копипасту регистрации второго пользователя в нескольких тестах.
func RegisterUniqueUser(t *testing.T, prefix, firstName string) models.RegisterOkResponse {
	t.Helper()

	email := utils.UniqueEmail(prefix)
	utils.LogWithLabelAndTimeStamp("Precondition", "Регистрация пользователя "+email)

	user, _ := Register(t, models.RegisterRequest{
		Email:     email,
		Password:  constants.TestUserPassword,
		FirstName: firstName,
	}, http.StatusCreated)

	require.NotEmpty(t, user.Token, "токен зарегистрированного пользователя пустой")
	require.NotEmpty(t, user.User.Id, "id зарегистрированного пользователя пустой")
	return user
}
