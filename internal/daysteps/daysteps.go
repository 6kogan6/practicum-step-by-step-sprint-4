package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {

	var err error
	listData := strings.Split(data, ",")

	if len(listData) != 2 {
		err = errors.New("the amount of data is not equal to 2")
		log.Println(err)
		return 0, 0, err
	}

	countStep, err := strconv.Atoi(listData[0])
	if err != nil {
		err = errors.New("it is not possible to convert a string to an int")
		log.Println(err)
		return 0, 0, err
	}

	if countStep <= 0 {
		err = errors.New("countSteps must be > 0")
		log.Println(err)
		return 0, 0, err
	}

	durationWalk, err := time.ParseDuration(listData[1])
	if err != nil {
		err = errors.New("it is not possible to convert a string to an time.Duration")
		log.Println(err)
		return 0, 0, err
	}

	if durationWalk.Minutes() <= 0 {
		err = errors.New("durationWalk must be > 0")
		log.Println(err)
		return 0, 0, err
	}

	return countStep, durationWalk, nil

}

// DayActionInfo получает на вход параметры: data(количество шагов и время прогулки), weight(вес пользователя кг), height(рост пользователя кг).
// Возвращает строку: количество шагов, дистанция и сжённые калории в заданном формате.
func DayActionInfo(data string, weight, height float64) string {

	countStep, durationWalk, err := parsePackage(data)
	if err != nil {
		fmt.Println(err.Error())
		return ""
	}

	if countStep <= 0 {
		return ""
	}

	distanceInKm := (float64(countStep) * stepLength) / mInKm

	countCalories, err := spentcalories.WalkingSpentCalories(countStep, weight, height, durationWalk)
	if err != nil {
		fmt.Println(err.Error())
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", countStep, distanceInKm, countCalories)

	return result
}
