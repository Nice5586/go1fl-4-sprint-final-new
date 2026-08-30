package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах.
	stepLength = 0.65

	// Количество метров в одном километре.
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	fields := strings.Split(data, ",")

	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("некорректный формат данных")
	}

	steps, err := strconv.Atoi(fields[0])
	if err != nil || steps <= 0 {
		return 0, 0, fmt.Errorf("некорректное количество шагов")
	}

	duration, err := time.ParseDuration(fields[1])
	if err != nil || duration <= 0 {
		return 0, 0, fmt.Errorf("некорректная продолжительность")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil || weight <= 0 || height <= 0 || duration <= 0 {
		return ""
	}

	displayDistance := float64(steps) * stepLength / mInKm
	calculationDistance := float64(steps) * height * 0.45 / mInKm

	calories := 0.5 * weight * calculationDistance

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		displayDistance,
		calories,
	)
}
