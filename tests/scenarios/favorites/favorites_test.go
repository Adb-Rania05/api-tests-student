package favorites

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/constants"
	"api-tests-template/internal/managers/advertisements"
	advModels "api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

type FavoritesSuite struct {
	suite.Suite
	mainToken   string
	ownerToken  string
	ownerUserID string
	photo1      string
	created     []string
}

func TestFavoritesSuite(t *testing.T) {
	suite.Run(t, new(FavoritesSuite))
}

func (s *FavoritesSuite) SetupSuite() {
	base.SetupSuite()
	base.Precondition("Авторизация основного пользователя из env")
	mainLogin := auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
	s.mainToken = mainLogin.Token

	owner := auth.RegisterUniqueUser(s.T(), "ownerfav", "Owner")
	s.ownerToken = owner.Token
	s.ownerUserID = owner.User.Id

	s.photo1 = utils.MustTestPhoto(s.T(), "photo1.png")
}

func (s *FavoritesSuite) TearDownSuite() {
	for _, id := range s.created {
		if id == "" {
			continue
		}
		advertisements.DeleteAdvertisementIfExists(s.T(), s.ownerToken, id)
	}
	base.TearDownSuite()
}

// TearDownTest выдерживает общую паузу между тестами сьюта
func (s *FavoritesSuite) TearDownTest() {
	base.Throttle()
}

// ownerCreatesAd создаёт объявление от имени второго пользователя и регистрирует его в cleanup
func (s *FavoritesSuite) ownerCreatesAd(title string) string {
	ad, _ := advertisements.CreateAdvertisement(s.T(), s.ownerToken, advModels.CreateAdvertisementRequest{
		Title:       title,
		Description: "desc for " + title,
		PhotoPaths:  []string{s.photo1},
	}, http.StatusCreated)
	s.created = append(s.created, ad.ID)
	return ad.ID
}

// removeFromCreated снимает объявление с учёта в cleanup, когда тест удалил его сам
func (s *FavoritesSuite) removeFromCreated(id string) {
	s.created = utils.RemoveString(s.created, id)
}

// favoriteAdIDs возвращает id объявлений из списка избранного
func favoriteAdIDs(body []byte) []string {
	ids := make([]string, 0)
	for _, it := range gjson.GetBytes(body, "items").Array() {
		ids = append(ids, it.Get("advertisement.id").String())
	}
	return ids
}

// jsonStrings разбирает массив строк из JSON-поля в срез
func jsonStrings(body []byte, path string) []string {
	values := make([]string, 0)
	for _, v := range gjson.GetBytes(body, path).Array() {
		values = append(values, v.String())
	}
	return values
}

func (s *FavoritesSuite) TestAddToFavoriteAndList() {
	base.Step("Полный цикл избранного: добавление, список, удаление, список")

	adID := s.ownerCreatesAd(utils.UniqueTitle("FavAdd"))

	s.Run("Добавляем объявление в избранное", func() {
		body := favorites.AddFavorite(s.T(), s.mainToken, adID, http.StatusCreated)
		require.NotEmpty(s.T(), gjson.GetBytes(body, "favorite_id").String(), "ответ должен содержать favorite_id")
		require.Equal(s.T(), adID, gjson.GetBytes(body, "advertisement.id").String(), "в избранном должно быть наше объявление")
		require.Equal(s.T(), s.ownerUserID, gjson.GetBytes(body, "advertisement.user_id").String(),
			"владельцем объявления должен быть второй пользователь")
	})

	s.Run("Объявление появилось в GET /favorites", func() {
		body := favorites.GetFavorites(s.T(), s.mainToken, http.StatusOK)
		require.Contains(s.T(), favoriteAdIDs(body), adID, "объявление %s не найдено в избранном", adID)
	})

	s.Run("Удаляем из избранного", func() {
		favorites.DeleteFavorite(s.T(), s.mainToken, adID, http.StatusNoContent)
	})

	s.Run("Объявление больше не в списке избранного", func() {
		body := favorites.GetFavorites(s.T(), s.mainToken, http.StatusOK)
		require.NotContains(s.T(), favoriteAdIDs(body), adID, "объявление %s осталось в избранном после удаления", adID)
	})

	base.Result("Объявление %s добавлено и удалено, список избранного подтверждает оба состояния", adID)
}

func (s *FavoritesSuite) TestFavoriteRemovedWhenAdDeleted() {
	base.Step("Каскад: владелец удаляет объявление — оно пропадает из чужого избранного")

	adID := s.ownerCreatesAd(utils.UniqueTitle("FavDelAd"))
	favorites.AddFavorite(s.T(), s.mainToken, adID, http.StatusCreated)

	s.Run("Владелец удаляет объявление", func() {
		advertisements.DeleteAdvertisement(s.T(), s.ownerToken, adID, http.StatusNoContent)
		s.removeFromCreated(adID)
	})

	s.Run("Объявление пропало из избранного", func() {
		body := favorites.GetFavorites(s.T(), s.mainToken, http.StatusOK)
		require.NotContains(s.T(), favoriteAdIDs(body), adID,
			"объявление %s осталось в избранном после удаления владельцем", adID)
	})
}

func (s *FavoritesSuite) TestFavoriteNegative_Nonexistent() {
	fakeID := uuid.NewString()

	s.Run("Добавление несуществующего объявления в избранное возвращает 404", func() {
		body := favorites.AddFavorite(s.T(), s.mainToken, fakeID, http.StatusNotFound)
		require.Equal(s.T(), constants.ErrNotFound, gjson.GetBytes(body, "error").String(), "ожидали error=not_found")
		require.Equal(s.T(), constants.MsgAdvertisementNotFound, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение 'Advertisement not found'")
	})

	s.Run("Удаление несуществующего из избранного возвращает 404", func() {
		body := favorites.DeleteFavorite(s.T(), s.mainToken, fakeID, http.StatusNotFound)
		require.Equal(s.T(), constants.ErrNotFound, gjson.GetBytes(body, "error").String(), "ожидали error=not_found")
		require.Equal(s.T(), constants.MsgFavoriteNotFound, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение 'Favorite entry not found'")
	})
}

func (s *FavoritesSuite) TestFavoriteNegative_OwnAd() {
	ad, _ := advertisements.CreateAdvertisement(s.T(), s.mainToken, advModels.CreateAdvertisementRequest{
		Title:       utils.UniqueTitle("MyOwn"),
		Description: "desc",
		PhotoPaths:  []string{s.photo1},
	}, http.StatusCreated)
	defer advertisements.DeleteAdvertisementIfExists(s.T(), s.mainToken, ad.ID)

	s.Run("Нельзя добавить своё объявление в избранное", func() {
		body := favorites.AddFavorite(s.T(), s.mainToken, ad.ID, http.StatusForbidden)
		// TB-02: favorites отдаёт код forbidden, а advertisement — access_denied
		require.Equal(s.T(), constants.ErrForbidden, gjson.GetBytes(body, "error").String(), "ожидали error=forbidden")
		require.Equal(s.T(), constants.MsgOwnAdInFavorites, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о запрете добавления своего объявления")
	})
}

func (s *FavoritesSuite) TestFavoriteNegative_Duplicate() {
	adID := s.ownerCreatesAd(utils.UniqueTitle("FavDup"))
	favorites.AddFavorite(s.T(), s.mainToken, adID, http.StatusCreated)
	defer favorites.DeleteFavorite(s.T(), s.mainToken, adID, http.StatusNoContent)

	s.Run("Повторное добавление возвращает 409", func() {
		body := favorites.AddFavorite(s.T(), s.mainToken, adID, http.StatusConflict)
		require.Equal(s.T(), constants.ErrAlreadyExists, gjson.GetBytes(body, "error").String(), "ожидали error=already_exists")
		require.Equal(s.T(), constants.MsgAlreadyInFavorites, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о конфликте")
	})
}

func (s *FavoritesSuite) TestFavoriteNegative_NoAuth() {
	adID := s.ownerCreatesAd(utils.UniqueTitle("FavNoAuth"))

	s.Run("Получение избранного без токена возвращает 401", func() {
		body := favorites.GetFavorites(s.T(), "", http.StatusUnauthorized)
		require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgAuthHeaderRequired, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение об отсутствии заголовка авторизации")
	})

	s.Run("Удаление из избранного без токена возвращает 401", func() {
		body := favorites.DeleteFavorite(s.T(), "", adID, http.StatusUnauthorized)
		require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgAuthHeaderRequired, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение об отсутствии заголовка авторизации")
	})

	s.Run("Добавление в избранное без токена возвращает 401", func() {
		body := favorites.AddFavorite(s.T(), "", adID, http.StatusUnauthorized)
		require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgAuthHeaderRequired, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение об отсутствии заголовка авторизации")
	})
}

func (s *FavoritesSuite) TestFavoriteNegative_EmptyAdID() {
	s.Run("Пустой advertisement_id возвращает 400", func() {
		body := favorites.AddFavorite(s.T(), s.mainToken, "", http.StatusBadRequest)
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(), "ожидали error=invalid_request")
		// TB-07: сервер отдаёт сырой текст uuid-библиотеки, поэтому проверяем только смысл,
		// чтобы тест не сломался после починки сообщений на бэкенде
		require.Contains(s.T(), strings.ToLower(gjson.GetBytes(body, "message").String()), "uuid",
			"сообщение должно указывать на проблему с UUID")
	})
}

func (s *FavoritesSuite) TestDeleteFavoriteNegativeInvalidID() {
	s.Run("Удаление с невалидным форматом id возвращает 400", func() {
		body := favorites.DeleteFavorite(s.T(), s.mainToken, constants.InvalidUUID, http.StatusBadRequest)
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(), "ожидали error=invalid_request")
		require.Equal(s.T(), constants.MsgInvalidAdvertisementID, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение о невалидном идентификаторе")
	})
}

func (s *FavoritesSuite) TestGetFavoritesNegativeValidation() {
	base.Step("Валидация page_size в GET /favorites: enum [10,15,20,30,50] из swagger")

	s.Run("page_size вне enum возвращает 400", func() {
		for _, size := range []string{"7", "25"} {
			body := favorites.GetFavoritesWithParams(s.T(), s.mainToken,
				url.Values{"page_size": {size}}, http.StatusBadRequest)
			require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(),
				"page_size=%s вне enum должен отклоняться с error=invalid_request", size)
		}
	})

	s.Run("page_size из enum возвращает 200", func() {
		for _, size := range []string{"10", "15", "20", "30", "50"} {
			body := favorites.GetFavoritesWithParams(s.T(), s.mainToken,
				url.Values{"page_size": {size}}, http.StatusOK)
			require.Equal(s.T(), size, gjson.GetBytes(body, "page_size").String(),
				"ответ должен отражать запрошенный page_size=%s", size)
		}
	})
}

// TestFavoritesBulk покрывает POST /favorites/bulk: разбор added/skipped/not_found,
// границы размера пакета и отказ без токена
func (s *FavoritesSuite) TestFavoritesBulk() {
	ad1 := s.ownerCreatesAd(utils.UniqueTitle("Bulk1"))
	ad2 := s.ownerCreatesAd(utils.UniqueTitle("Bulk2"))
	defer favorites.DeleteFavorite(s.T(), s.mainToken, ad1, http.StatusNoContent)
	defer favorites.DeleteFavorite(s.T(), s.mainToken, ad2, http.StatusNoContent)

	s.Run("Пакетное добавление возвращает 200 и список added", func() {
		body := favorites.BulkAddFavorites(s.T(), s.mainToken, []string{ad1, ad2}, http.StatusOK)
		require.ElementsMatch(s.T(), []string{ad1, ad2}, jsonStrings(body, "added"), "оба объявления должны попасть в added")
		require.Empty(s.T(), jsonStrings(body, "skipped"), "skipped должен быть пустым")
		require.Empty(s.T(), jsonStrings(body, "not_found"), "not_found должен быть пустым")
		require.False(s.T(), gjson.GetBytes(body, "limit_reached").Bool(), "limit_reached должен быть false")
	})

	s.Run("Повторный и несуществующий id разносятся по skipped и not_found", func() {
		body := favorites.BulkAddFavorites(s.T(), s.mainToken, []string{ad1, constants.NonexistentUUID}, http.StatusOK)
		require.Contains(s.T(), jsonStrings(body, "skipped"), ad1, "уже добавленное объявление должно попасть в skipped")
		require.Contains(s.T(), jsonStrings(body, "not_found"), constants.NonexistentUUID, "несуществующий id должен попасть в not_found")
		require.Empty(s.T(), jsonStrings(body, "added"), "ничего нового добавиться не должно")
	})

	s.Run("Пустой пакет возвращает 400", func() {
		body := favorites.BulkAddFavorites(s.T(), s.mainToken, []string{}, http.StatusBadRequest)
		// TB-07: message содержит сырой текст валидатора, проверяем только код ошибки
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(), "ожидали error=invalid_request")
	})

	s.Run("Пакет больше максимального размера возвращает 400", func() {
		ids := make([]string, 0, constants.BulkMaxItems+1)
		for i := 0; i <= constants.BulkMaxItems; i++ {
			ids = append(ids, uuid.NewString())
		}
		body := favorites.BulkAddFavorites(s.T(), s.mainToken, ids, http.StatusBadRequest)
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.GetBytes(body, "error").String(),
			"пакет из %d id превышает maxItems=%d и должен отклоняться", len(ids), constants.BulkMaxItems)
	})

	s.Run("Пакетное добавление без токена возвращает 401", func() {
		body := favorites.BulkAddFavorites(s.T(), "", []string{ad1}, http.StatusUnauthorized)
		require.Equal(s.T(), constants.ErrUnauthorized, gjson.GetBytes(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgAuthHeaderRequired, gjson.GetBytes(body, "message").String(),
			"ожидали точное сообщение об отсутствии заголовка авторизации")
	})
}
