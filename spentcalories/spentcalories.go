package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	stepLengthCoefficient      = 0.415
	mInKm                      = 1000
	minInH                     = 60
	walkingCaloriesCoefficient = 0.5
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")

	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	trainingType := parts[1]

	if trainingType == "" {
		return 0, "", 0, fmt.Errorf("не указан тип тренировки")
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	return steps, trainingType, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distanceInKm := distance(steps, height)

	return distanceInKm / duration.Hours()
}

func RunningSpentCalories(
	steps int,
	weight, height float64,
	duration time.Duration,
) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше нуля")
	}

	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше нуля")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := weight * speed * durationInMinutes / minInH

	return calories, nil
}

func WalkingSpentCalories(
	steps int,
	weight, height float64,
	duration time.Duration,
) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше нуля")
	}

	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше нуля")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := weight * speed * durationInMinutes / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var trainingName string
	var calories float64

	switch trainingType {
	case "Бег":
		trainingName = "Бег"

		calories, err = RunningSpentCalories(
			steps,
			weight,
			height,
			duration,
		)

	case "Ходьба":
		trainingName = "Ходьба"

		calories, err = WalkingSpentCalories(
			steps,
			weight,
			height,
			duration,
		)

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		log.Println(err)
		return "", err
	}

	distanceInKm := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
		trainingName,
		duration.Hours(),
		distanceInKm,
		speed,
		calories,
	), nil
}
