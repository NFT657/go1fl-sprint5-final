package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 0 {
		return 0, errors.New("Количество шагов должно быть положительным числом")
	}
	if weight <= 0 {
		return 0, errors.New("Вес должен быть положительным числом")
	}
	if height <= 0 {
		return 0, errors.New("Рост должен быть положительным числом")
	}
	if duration <= 0 {
		return 0, errors.New("Продолжительность должна быть положительной")
	}

	speed := MeanSpeed(steps, height, duration)
	if speed == 0 {
		return 0, errors.New("Не удалось рассчитать среднюю скорость (возможно, нулевая продолжительность или дистанция)")
	}

	durationMinutes := duration.Minutes()

	calories := (weight * speed * durationMinutes) / minInH

	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 0 {
		return 0, errors.New("Количество шагов должно быть положительным числом")
	}
	if weight <= 0 {
		return 0, errors.New("Вес должен быть положительным числом")
	}
	if height <= 0 {
		return 0, errors.New("Рост должен быть положительным числом")
	}
	if duration <= 0 {
		return 0, errors.New("Продолжительность должна быть положительной")
	}

	speed := MeanSpeed(steps, height, duration)
	if speed == 0 {
		return 0, errors.New("Не удалось рассчитать среднюю скорость (возможно, нулевая продолжительность или дистанция)")
	}

	durationMinutes := duration.Minutes()

	calories := (weight * speed * durationMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distanceKm := Distance(steps, height)

	durationHours := duration.Hours()
	if durationHours == 0 {
		return 0
	}

	speed := distanceKm / durationHours

	return speed
}

func Distance(steps int, height float64) float64 {
	var calcStepLength float64

	if height > 0 {
		calcStepLength = height * stepLengthCoefficient
	} else {
		calcStepLength = 0
	}

	distanceMeters := float64(steps) * calcStepLength
	distanceKm := distanceMeters / mInKm

	return distanceKm
}
