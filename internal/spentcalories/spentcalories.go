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
	//	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	inputData := strings.Split(data, ",")

	if len(inputData) != 3 {
		return 0, "", 0, errors.New("не верные входные данные")
	}
	steps, err := strconv.Atoi(inputData[0])

	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("не верное количество шагов")
	}

	actionType := inputData[1]

	timeSteps, err := time.ParseDuration(inputData[2])

	if err != nil {
		return 0, "", 0, err
	}

	if timeSteps <= 0 {
		return 0, "", 0, errors.New("не верное время тренировки")
	}
	return steps, actionType, timeSteps, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 {
		return 0
	}

	lenDist := height * stepLengthCoefficient * float64(steps) / mInKm

	return lenDist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	if duration <= 0 || steps <= 0 || height <= 0 {
		return 0
	}

	dist := distance(steps, height)

	speed := dist / float64(duration.Hours())

	return speed

}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, actionType, duration, err := parseTraining(data)

	if err != nil {
		log.Println("Во время выполнения модуля возникла ошибка", err)
	}

	switch actionType {
	case "Ходьба":
		kalloriesWalking, _ := WalkingSpentCalories(steps, weight, height, duration)
		speed := meanSpeed(steps, height, duration)
		dist := distance(steps, height)
		output := fmt.Sprintf("Тип тренировки: %s\nДлительность: %0.2f ч.\nДистанция: %0.2f км.\nСкорость: %0.2f км/ч\nСожгли калорий: %0.2f\n", actionType, duration.Hours(), dist, speed, kalloriesWalking)
		return output, nil
	case "Бег":
		kalloriesRunning, _ := RunningSpentCalories(steps, weight, height, duration)
		speed := meanSpeed(steps, height, duration)
		dist := distance(steps, height)
		output := fmt.Sprintf("Тип тренировки: %s\nДлительность: %0.2f ч.\nДистанция: %0.2f км.\nСкорость: %0.2f км/ч\nСожгли калорий: %0.2f\n", actionType, duration.Hours(), dist, speed, kalloriesRunning)
		return output, nil
	}

	return "", errors.New("неизвестный тип тренировки")

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("не задано количество шагов")
	}

	if height <= 0 {
		return 0, errors.New("не заданы рост")
	}

	if weight <= 0 {
		return 0, errors.New("не заданы вес")
	}

	if duration <= 0 {
		return 0, errors.New("не задана продолжительность тренировки")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	kalloriesRunning := (weight * averageSpeed * durationInMinutes) / minInH

	return kalloriesRunning, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("не задано количество шагов")
	}

	if height <= 0 {
		return 0, errors.New("не заданы рост")
	}

	if weight <= 0 {
		return 0, errors.New("не заданы вес")
	}

	if duration <= 0 {
		return 0, errors.New("не задана продолжительность тренировки")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	kalloriesWalking := ((weight * averageSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient

	return kalloriesWalking, nil
}
