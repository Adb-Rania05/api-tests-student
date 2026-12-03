package advertisement

import (
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/constants"
	"api-tests-template/internal/managers/advertisements"
	advModels "api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

type AdvertisementSuite struct {
	suite.Suite
	token   string
	userID  string
	photo1  string
	photo2  string
	created []string
}

func TestAdvertisementSuite(t *testing.T) {
	suite.Run(t, new(AdvertisementSuite))
}

func (s *AdvertisementSuite) SetupSuite() {
	base.SetupSuite()
	base.Precondition("Авторизация пользователя с кредами из переменных окружения")
	loginData := auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
	s.token = loginData.Token
	s.userID = loginData.User.Id

	s.photo1 = utils.MustTestPhoto(s.T(), "photo1.png")
	s.photo2 = utils.MustTestPhoto(s.T(), "photo2.png")
}

func (s *AdvertisementSuite) TearDownSuite() {
	for _, id := range s.created {
		if id == "" {
			continue
		}
		advertisements.DeleteAdvertisementIfExists(s.T(), s.token, id)
	}
	base.TearDownSuite()
}

// TearDownTest выдерживает общую паузу между тестами сьюта
func (s *AdvertisementSuite) TearDownTest() {
	base.Throttle()
}

// createAd создаёт объявление от имени основного пользователя и регистрирует его в cleanup
func (s *AdvertisementSuite) createAd(title, description string, price *float64, qty *int, photos []string) advModels.AdvertisementCreateResponse {
	ad, _ := advertisements.CreateAdvertisement(s.T(), s.token, advModels.CreateAdvertisementRequest{
		Title:       title,
		Description: description,
		Price:       price,
		Quantity:    qty,
		PhotoPaths:  photos,
	}, http.StatusCreated)
	s.created = append(s.created, ad.ID)
	return ad
}

// removeFromCreated снимает объявление с учёта в cleanup, когда тест удалил его сам
func (s *AdvertisementSuite) removeFromCreated(id string) {
	s.created = utils.RemoveString(s.created, id)
}

func (s *AdvertisementSuite) TestCreateAndGet() {
	base.Step("Создание объявления со всеми полями и чтение его разными ручками")

	title := utils.UniqueTitle("CreateAndGet")
	description := "Описание " + title
	price := advertisements.PtrFloat(999.99)
	qty := advertisements.PtrInt(5)

	var adID string

	s.Run("Создаём объявление со всеми параметрами и фото", func() {
		ad := s.createAd(title, description, price, qty, []string{s.photo1, s.photo2})
		adID = ad.ID

		require.NotEmpty(s.T(), adID, "id должен быть непустым")
		require.NotEmpty(s.T(), ad.CreatedAt, "created_at должен быть непустым")
		require.NotEmpty(s.T(), ad.UpdatedAt, "updated_at должен быть непустым")
	})

	s.Run("GET /advertisement возвращает те же поля", func() {
		body := advertisements.GetAdvertisement(s.T(), "", adID, http.StatusOK)
		require.Equal(s.T(), title, gjson.GetBytes(body, "title").String(), "title должен совпадать с созданным")
		require.Equal(s.T(), description, gjson.GetBytes(body, "description").String(), "description должен совпадать с созданным")
		require.InDelta(s.T(), 999.99, gjson.GetBytes(body, "price").Float(), 0.001, "price должен совпадать с созданным")
		require.Equal(s.T(), int64(5), gjson.GetBytes(body, "quantity").Int(), "quantity должен совпадать с созданным")
		require.Equal(s.T(), s.userID, gjson.GetBytes(body, "user_id").String(), "владельцем должен быть основной пользователь")
	})

	s.Run("Объявление находится в поиске по title", func() {
		params := url.Values{"search": {title}, "limit": {"50"}}
		body := advertisements.GetAdvertisements(s.T(), params, http.StatusOK)
		found := false
		for _, it := range gjson.GetBytes(body, "items").Array() {
			if it.Get("id").String() == adID {
				found = true
				break
			}
		}
		require.True(s.T(), found, "объявление %s не найдено в поиске по title %q", adID, title)
	})

	s.Run("Фото доступны через GET /advertisements/{id}/photos", func() {
		body := advertisements.GetAdvertisementPhotos(s.T(), s.token, adID, http.StatusOK)
		arr := gjson.ParseBytes(body).Array()
		require.Len(s.T(), arr, 2, "ожидали ровно 2 загруженных фото, тело: %s", string(body))
		for _, p := range arr {
			require.NotEmpty(s.T(), p.Get("url").String(), "url фото пустой")
		}
	})

	base.Result("Объявление %s создано, прочитано, найдено поиском, фото доступны", adID)
}

func (s *AdvertisementSuite) TestCreateNegative_NoAuth() {
	base.Step("Создание объявления с невалидным токеном")

	_, body := advertisements.CreateAdvertisement(s.T(), "incorrect_token_xyz", advModels.CreateAdvertisementRequest{
		Title:       utils.UniqueTitle("NoAuth"),
		Description: "desc",
		PhotoPaths:  []string{s.photo1},
	}, http.StatusUnauthorized)

	require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
	require.Equal(s.T(), constants.MsgInvalidOrExpiredAuth, gjson.GetBytes(body, "message").String(), "ожидали точное сообщение о невалидном токене")
}

func (s *AdvertisementSuite) TestCreateNegative_Validation() {
	base.Step("Валидация полей POST /advertisement")

	badPhoto := utils.CreateTempFile(s.T(), "invalid_*.txt", "not an image")
	p3 := utils.CreateTempPNG("photo3")
	p4 := utils.CreateTempPNG("photo4")
	s.T().Cleanup(func() {
		_ = os.Remove(p3)
		_ = os.Remove(p4)
	})

	cases := []struct {
		name          string
		req           advModels.CreateAdvertisementRequest
		expectedError string
		expectedMsg   string
	}{
		{
			name: "пустой title",
			req: advModels.CreateAdvertisementRequest{
				Title:       "",
				Description: "desc",
				PhotoPaths:  []string{s.photo1},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "title is required",
		},
		{
			name: "отсутствует description",
			req: advModels.CreateAdvertisementRequest{
				Title:       utils.UniqueTitle("NDesc"),
				Description: "",
				PhotoPaths:  []string{s.photo1},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "description is required",
		},
		{
			name: "без фото",
			req: advModels.CreateAdvertisementRequest{
				Title:       utils.UniqueTitle("NoPhoto"),
				Description: "desc",
				PhotoPaths:  []string{},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "at least 1 photo is required",
		},
		{
			name: "title длиннее допустимого",
			req: advModels.CreateAdvertisementRequest{
				Title:       utils.RandomString(constants.MaxTitleLength + 1),
				Description: "desc",
				PhotoPaths:  []string{s.photo1},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "title must not exceed 50 characters",
		},
		{
			name: "отрицательная цена",
			req: advModels.CreateAdvertisementRequest{
				Title:       utils.UniqueTitle("NegPrice"),
				Description: "desc",
				Price:       advertisements.PtrFloat(-1),
				PhotoPaths:  []string{s.photo1},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "price must be between 0 and 1000000 inclusive",
		},
		{
			name: "неверный формат фото",
			req: advModels.CreateAdvertisementRequest{
				Title:       utils.UniqueTitle("BadFormat"),
				Description: "desc",
				PhotoPaths:  []string{badPhoto},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "file type not allowed",
		},
		{
			name: "больше допустимого числа фото",
			req: advModels.CreateAdvertisementRequest{
				Title:       utils.UniqueTitle("FourPhotos"),
				Description: "desc",
				PhotoPaths:  []string{s.photo1, s.photo2, p3, p4},
			},
			expectedError: constants.ErrInvalidRequest,
			expectedMsg:   "maximum 3 photos allowed",
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			_, body := advertisements.CreateAdvertisement(s.T(), s.token, tc.req, http.StatusBadRequest)
			actualError := gjson.GetBytes(body, "error").String()
			actualMsg := gjson.GetBytes(body, "message").String()
			require.Equal(s.T(), tc.expectedError, actualError,
				"неверное значение error: ожидали %q, получили %q", tc.expectedError, actualError)
			require.Contains(s.T(), actualMsg, tc.expectedMsg,
				"сообщение не содержит ожидаемый текст: ожидали %q, получили %q", tc.expectedMsg, actualMsg)
		})
	}

	// Количество — целое число: строковое значение типизированной моделью не выразить,
	// поэтому отправляем сырую multipart-форму через отдельный метод менеджера.
	s.Run("Количество строкой возвращает 400", func() {
		body := advertisements.CreateAdvertisementRaw(s.T(), s.token, map[string]string{
			"title":       utils.UniqueTitle("StrQty"),
			"description": "desc",
			"quantity":    "abc",
		}, []string{s.photo1}, http.StatusBadRequest)

		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(),
			"quantity=\"abc\" должен отклоняться с error=invalid_request")
		require.NotEmpty(s.T(), gjson.GetBytes(body, "message").String(),
			"тело ошибки должно объяснять причину отказа")
	})
}

func (s *AdvertisementSuite) TestUpdateAdvertisement() {
	base.Step("Обновление своего объявления и проверка сохранённых значений")

	ad := s.createAd(utils.UniqueTitle("Upd"), "desc", nil, nil, []string{s.photo1})
	newTitle := utils.UniqueTitle("UpdNew")
	newDesc := "new description"

	req := advModels.UpdateAdvertisementRequest{
		Title:       &newTitle,
		Description: &newDesc,
		Price:       advertisements.PtrFloat(123.45),
		Quantity:    advertisements.PtrInt(7),
	}

	s.Run("Обновляем объявление", func() {
		body := advertisements.UpdateAdvertisement(s.T(), s.token, ad.ID, req, http.StatusOK)

		require.Equal(s.T(), newTitle, gjson.GetBytes(body, "title").String(), "title не обновился")
		require.Equal(s.T(), newDesc, gjson.GetBytes(body, "description").String(), "description не обновился")
		require.InDelta(s.T(), 123.45, gjson.GetBytes(body, "price").Float(), 0.001, "price не обновился")
		require.Equal(s.T(), int64(7), gjson.GetBytes(body, "quantity").Int(), "quantity не обновился")
		require.NotEqual(s.T(), ad.UpdatedAt, gjson.GetBytes(body, "updated_at").String(), "updated_at должен был измениться")
		// TB-03: ответ PUT отдаёт photos: [] и без объекта user — расхождение со swagger,
		// поэтому содержимое фото здесь не проверяем.
	})

	s.Run("Изменения сохранились: GET возвращает новые значения", func() {
		body := advertisements.GetAdvertisement(s.T(), "", ad.ID, http.StatusOK)

		require.Equal(s.T(), newTitle, gjson.GetBytes(body, "title").String(), "новый title не сохранился")
		require.Equal(s.T(), newDesc, gjson.GetBytes(body, "description").String(), "новый description не сохранился")
		require.InDelta(s.T(), 123.45, gjson.GetBytes(body, "price").Float(), 0.001, "новый price не сохранился")
		require.Equal(s.T(), int64(7), gjson.GetBytes(body, "quantity").Int(), "новый quantity не сохранился")
	})

	base.Result("Объявление %s обновлено, изменения подтверждены через GET", ad.ID)
}

func (s *AdvertisementSuite) TestUpdateNegative_Validation() {
	base.Step("Валидация тела PUT /advertisement")

	ad := s.createAd(utils.UniqueTitle("UpdNeg"), "desc", nil, nil, []string{s.photo1})

	s.Run("Отрицательная цена при обновлении возвращает 400", func() {
		body := advertisements.UpdateAdvertisement(s.T(), s.token, ad.ID,
			advModels.UpdateAdvertisementRequest{Price: advertisements.PtrFloat(-1)}, http.StatusBadRequest)

		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(), "ожидали error=invalid_request")
		// TB-06: PUT отдаёт общую заглушку вместо точного сообщения, как POST
		require.Equal(s.T(), "Invalid request body", gjson.GetBytes(body, "message").String(),
			"ожидали фактическое сообщение про невалидное тело")
	})

	s.Run("Пустой title при обновлении игнорируется и возвращает 200", func() {
		body := advertisements.UpdateAdvertisement(s.T(), s.token, ad.ID,
			advModels.UpdateAdvertisementRequest{Title: advertisements.PtrString("")}, http.StatusOK)

		// TB-05: swagger требует minLength=1, но сервер молча оставляет старое значение
		require.Equal(s.T(), ad.Title, gjson.GetBytes(body, "title").String(),
			"пустой title не должен был перезаписать старое значение")
	})
}

func (s *AdvertisementSuite) TestUpdateNegative_Ownership() {
	second := auth.RegisterUniqueUser(s.T(), "updOwner", "UpdOwner")
	owned, _ := advertisements.CreateAdvertisement(s.T(), second.Token, advModels.CreateAdvertisementRequest{
		Title:       utils.UniqueTitle("UpdOwned"),
		Description: "d",
		PhotoPaths:  []string{s.photo1},
	}, http.StatusCreated)
	defer advertisements.DeleteAdvertisementIfExists(s.T(), second.Token, owned.ID)

	s.Run("Обновление чужого объявления запрещено", func() {
		body := advertisements.UpdateAdvertisement(s.T(), s.token, owned.ID,
			advModels.UpdateAdvertisementRequest{Title: advertisements.PtrString("x")}, http.StatusForbidden)

		require.Equal(s.T(), constants.ErrAccessDenied, gjson.GetBytes(body, "error").String(), "ожидали error=access_denied")
		require.Equal(s.T(), constants.MsgUpdateOwnOnly, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о запрете обновления чужого объявления")
	})

	s.Run("Обновление несуществующего объявления возвращает 404", func() {
		body := advertisements.UpdateAdvertisement(s.T(), s.token, constants.NonexistentUUID,
			advModels.UpdateAdvertisementRequest{Title: advertisements.PtrString("x")}, http.StatusNotFound)

		require.Equal(s.T(), constants.ErrNotFound, gjson.GetBytes(body, "error").String(), "ожидали error=not_found")
		require.Equal(s.T(), constants.MsgAdvertisementNotFound, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение 'Advertisement not found'")
	})

	s.Run("Обновление с невалидным токеном возвращает 401", func() {
		body := advertisements.UpdateAdvertisement(s.T(), "bad_token", owned.ID,
			advModels.UpdateAdvertisementRequest{Title: advertisements.PtrString("x")}, http.StatusUnauthorized)

		require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgInvalidOrExpiredAuth, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о невалидном токене")
	})
}

func (s *AdvertisementSuite) TestDeleteAdvertisement() {
	base.Step("Удаление своего объявления")

	ad := s.createAd(utils.UniqueTitle("Del"), "desc", nil, nil, []string{s.photo1})
	s.removeFromCreated(ad.ID)

	s.Run("Удаляем своё объявление", func() {
		advertisements.DeleteAdvertisement(s.T(), s.token, ad.ID, http.StatusNoContent)
	})

	s.Run("Повторное получение возвращает 404", func() {
		body := advertisements.GetAdvertisement(s.T(), "", ad.ID, http.StatusNotFound)
		require.Equal(s.T(), constants.ErrNotFound, gjson.GetBytes(body, "error").String(), "ожидали error=not_found")
		require.Equal(s.T(), constants.MsgAdvertisementNotFound, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение 'Advertisement not found'")
	})

	base.Result("Объявление %s удалено, повторный GET отдаёт 404", ad.ID)
}

// TestDeleteAdvertisementNegativeAuthAndRepeat закрывает 401 и 403 ручки DELETE /advertisement.
// TB-01: ownership проверяется раньше существования записи, поэтому DELETE несуществующего
// (в том числе уже удалённого) объявления отдаёт 403 access_denied, хотя swagger обещает 404.
func (s *AdvertisementSuite) TestDeleteAdvertisementNegativeAuthAndRepeat() {
	base.Step("Негативные проверки DELETE /advertisement: авторизация и повторное удаление")

	s.Run("Удаление без токена возвращает 401", func() {
		body := advertisements.DeleteAdvertisement(s.T(), "", constants.NonexistentUUID, http.StatusUnauthorized)
		require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgAuthHeaderRequired, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение об отсутствии заголовка авторизации")
	})

	s.Run("Повторное удаление своего объявления возвращает 403", func() {
		ad := s.createAd(utils.UniqueTitle("DelTwice"), "desc", nil, nil, []string{s.photo1})
		s.removeFromCreated(ad.ID)
		advertisements.DeleteAdvertisement(s.T(), s.token, ad.ID, http.StatusNoContent)

		body := advertisements.DeleteAdvertisement(s.T(), s.token, ad.ID, http.StatusForbidden)
		require.Equal(s.T(), constants.ErrAccessDenied, gjson.GetBytes(body, "error").String(), "ожидали error=access_denied")
		require.Equal(s.T(), constants.MsgDeleteOwnOnly, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о запрете удаления чужого объявления")

		// Контроль, что объявление реально удалено, а не просто запрещено к удалению
		getBody := advertisements.GetAdvertisement(s.T(), "", ad.ID, http.StatusNotFound)
		require.Equal(s.T(), constants.ErrNotFound, gjson.GetBytes(getBody, "error").String(),
			"после удаления GET должен отдавать not_found")
	})
}

func (s *AdvertisementSuite) TestDeleteNegative() {
	second := auth.RegisterUniqueUser(s.T(), "owner", "Second")
	ownedAd, _ := advertisements.CreateAdvertisement(s.T(), second.Token, advModels.CreateAdvertisementRequest{
		Title:       utils.UniqueTitle("OwnedBySecond"),
		Description: "desc",
		PhotoPaths:  []string{s.photo1},
	}, http.StatusCreated)
	defer advertisements.DeleteAdvertisementIfExists(s.T(), second.Token, ownedAd.ID)

	s.Run("Удаление чужого объявления возвращает 403", func() {
		body := advertisements.DeleteAdvertisement(s.T(), s.token, ownedAd.ID, http.StatusForbidden)
		require.Equal(s.T(), constants.ErrAccessDenied, gjson.GetBytes(body, "error").String(), "ожидали error=access_denied")
		require.Equal(s.T(), constants.MsgDeleteOwnOnly, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о запрете удаления чужого объявления")
	})

	s.Run("Удаление несуществующего id возвращает 403", func() {
		body := advertisements.DeleteAdvertisement(s.T(), s.token, constants.NonexistentUUID, http.StatusForbidden)
		require.Equal(s.T(), constants.ErrAccessDenied, gjson.GetBytes(body, "error").String(), "ожидали error=access_denied")
		require.Equal(s.T(), constants.MsgDeleteOwnOnly, gjson.GetBytes(body, "message").String(),
			"TB-01: ownership проверяется раньше существования записи")
	})

	s.Run("Удаление невалидного id возвращает 400", func() {
		body := advertisements.DeleteAdvertisement(s.T(), s.token, constants.InvalidUUID, http.StatusBadRequest)
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(), "ожидали error=invalid_request")
		require.Equal(s.T(), constants.MsgInvalidAdvertisementID, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о невалидном идентификаторе")
	})
}

func (s *AdvertisementSuite) TestListAdvertisementsNegative() {
	s.Run("limit выше максимального возвращает 400", func() {
		params := url.Values{"limit": {strconv.Itoa(constants.TooBigListLimit)}}
		body := advertisements.GetAdvertisements(s.T(), params, http.StatusBadRequest)
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(),
			"ожидали error=invalid_request для недопустимого limit")
		require.NotEmpty(s.T(), gjson.GetBytes(body, "message").String(), "тело ошибки должно объяснять причину")
	})
}
