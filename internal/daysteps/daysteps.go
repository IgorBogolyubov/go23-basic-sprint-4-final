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
	// TODO: реализовать функцию
	inputData := strings.Split(data, ",")

	if len(inputData) != 2 {
		return 0, 0, errors.New("не верные входные данные")
	}

	steps, err := strconv.Atoi(inputData[0])

	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, errors.New("не верное количество шагов")
	}
	timeSteps, err := time.ParseDuration(inputData[1])

	if err != nil {
		return 0, 0, err
	}

	if timeSteps <= 0 {
		return 0, 0, errors.New("не верное время тренировки")
	}

	return steps, timeSteps, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, timeSteps, err := parsePackage(data)

	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		log.Println("не верное количество шагов")
		return ""
	}
	dist := float32(steps) * stepLength / mInKm

	kalories, err := spentcalories.WalkingSpentCalories(steps, weight, height, timeSteps)

	if err != nil || kalories <= 0 {
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %0.2f км.\nВы сожгли %0.2f ккал.\n", steps, dist, kalories)
}
