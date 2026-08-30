package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5
)

func parseTraining(data string) (int, string, time.Duration, error) {
	fields := strings.Split(data, ",")

	if len(fields) != 3 {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}

	steps, err := strconv.Atoi(fields[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов")
	}

	trainingType := fields[1]
	if trainingType != "Бег" && trainingType != "Ходьба" {
		return 0, "", 0, fmt.Errorf("неизвестный тип тренировки")
	}

	duration, err := time.ParseDuration(fields[2])
	if err != nil || duration <= 0 {
		return 0, "", 0, fmt.Errorf("некорректная продолжительность")
	}

	return steps, trainingType, duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}

	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}

	var calories float64

	switch trainingType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		trainingType,
		duration.Hours(),
		distance(steps, height),
		meanSpeed(steps, height, duration),
		calories,
	), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры тренировки")
	}

	speed := meanSpeed(steps, height, duration)
	calories := weight * speed * duration.Hours()

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные параметры тренировки")
	}

	speed := meanSpeed(steps, height, duration)
	calories := walkingCaloriesCoefficient * weight * speed * duration.Hours()

	return calories, nil
}
