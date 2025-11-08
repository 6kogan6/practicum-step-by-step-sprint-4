package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {

	var err error
	listData := strings.Split(data, ",")

	if len(listData) != 3 {
		err = errors.New("it is not possible to convert a string to an int")
		log.Println(err)
		return 0, "", 0, err
	}

	name := listData[1]

	countStep, err := strconv.Atoi(listData[0])
	if err != nil {
		err = errors.New("the amount of data is not equal to 3")
		log.Println(err)
		return 0, "", 0, err
	}

	if countStep <= 0 {
		err = errors.New("countSteps must be > 0")
		log.Println(err)
		return 0, "", 0, err
	}

	durationWalk, err := time.ParseDuration(listData[2])
	if err != nil {
		err = errors.New("it is not possible to convert a string to an time.Duration")
		log.Println(err)
		return 0, "", 0, err
	}

	if durationWalk.Minutes() <= 0 {
		err = errors.New("durationWalk must be > 0")
		log.Println(err)
		return 0, "", 0, err
	}

	return countStep, name, durationWalk, nil

}

func distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient

	distanceInKm := stepLength * float64(steps) / mInKm

	return distanceInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 {
		err := errors.New("steps must be > 0")
		log.Println(err)
		return 0
	}

	if (duration.Hours() <= 0) && (duration.Minutes() <= 0) {
		err := errors.New("time your trainig equal zero")
		log.Println(err)
		return 0
	}

	dist := distance(steps, height)

	durationInH := duration.Hours()

	speed := dist / durationInH

	return speed

}

func TrainingInfo(data string, weight, height float64) (string, error) {

	var result string

	countStep, name, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	dist := distance(countStep, height)
	durationInH := duration.Hours()
	speed := meanSpeed(countStep, height, duration)

	switch name {
	case "Бег":
		calories, _ := RunningSpentCalories(countStep, weight, height, duration)
		result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			name, durationInH, dist, speed, calories)
	case "Ходьба":
		calories, _ := WalkingSpentCalories(countStep, weight, height, duration)
		result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			name, durationInH, dist, speed, calories)
	default:
		err = errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	var err error

	if steps <= 0 {
		err = errors.New("steps must be > 0")
		log.Println(err)
		return 0, err
	}

	if weight <= 0 {
		err = errors.New("weight must be > 0")
		log.Println(err)
		return 0, err
	}

	if height <= 0 {
		err = errors.New("height must be > 0")
		log.Println(err)
		return 0, err
	}

	if (duration.Hours() <= 0) && (duration.Minutes() <= 0) {
		err = errors.New("time your trainig equal zero")
		log.Println(err)
		return 0, err
	}

	speed := meanSpeed(steps, height, duration)
	durationInMin := duration.Minutes()
	calories := (speed * durationInMin * weight) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	result, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return 0, err
	}

	return result * walkingCaloriesCoefficient, nil
}
