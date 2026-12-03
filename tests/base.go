package tests

import (
	"fmt"
	"log"
	"time"

	"api-tests-template/internal/constants"
	"api-tests-template/internal/utils"
)

// SetupSuite действия перед запуском сьюта с тестами
func SetupSuite() {
	log.Println("Init environment variables")
	utils.LoadEnv()
}

// TearDownSuite действия после запуска сьюта с тестами
func TearDownSuite() {
	log.Println("Tear down suite")
}

// Precondition выводит текст подготовки данных в консоль с меткой [Precondition]
func Precondition(text string) {
	utils.LogWithLabelAndTimeStamp("Precondition", text)
}

// Step выводит описание шага сценария с меткой [Step]
func Step(text string) {
	utils.LogWithLabelAndTimeStamp("Step", text)
}

// Result выводит результат проверки с меткой [Result]
func Result(format string, args ...any) {
	utils.LogWithLabelAndTimeStamp("Result", fmt.Sprintf(format, args...))
}

// Throttle выдерживает общую паузу между тестами, чтобы не срабатывал rate limiting стенда
func Throttle() {
	time.Sleep(constants.ThrottlePause)
}
