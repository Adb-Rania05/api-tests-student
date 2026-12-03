package advertisement

import (
	"net/http"
	"strconv"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/constants"
	"api-tests-template/internal/managers/myAdvertisements"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

// TestMyAdvertisements покрывает ручку GET /my/advertisements:
// список своих объявлений (200), отказ с невалидным токеном (401) и валидацию limit (400)
func (s *AdvertisementSuite) TestMyAdvertisements() {
	base.Step("Список своих объявлений: позитив и негативные проверки")

	ad := s.createAd(utils.UniqueTitle("MyList"), "desc", nil, nil, []string{s.photo1})
	limit := constants.MaxListLimit

	s.Run("Своё объявление присутствует в списке GET /my/advertisements", func() {
		body := myAdvertisements.GetMyAdvertisements(s.T(), s.token, http.StatusOK, limit)
		found := false
		for _, it := range gjson.Get(body, "items").Array() {
			if it.Get("id").String() == ad.ID {
				found = true
				require.Equal(s.T(), s.userID, it.Get("user_id").String(),
					"user_id в списке своих объявлений должен совпадать с нашим")
				break
			}
		}
		require.True(s.T(), found, "объявление %s не найдено в списке своих", ad.ID)
	})

	s.Run("Список своих объявлений с невалидным токеном возвращает 401", func() {
		body := myAdvertisements.GetMyAdvertisements(s.T(), "incorrect_token", http.StatusUnauthorized, limit)
		require.Equal(s.T(), constants.ErrUnauthorized, gjson.Get(body, "error").String(), "ожидали error=unauthorized")
		require.Equal(s.T(), constants.MsgInvalidOrExpiredAuth, gjson.Get(body, "message").String(),
			"ожидали точное сообщение о невалидном токене")
	})

	s.Run("limit выше максимального возвращает 400", func() {
		body := myAdvertisements.GetMyAdvertisements(s.T(), s.token, http.StatusBadRequest, constants.TooBigListLimit)
		require.Equal(s.T(), constants.ErrInvalidRequest, gjson.Get(body, "error").String(),
			"ожидали error=invalid_request для limit="+strconv.Itoa(constants.TooBigListLimit))
	})
}
