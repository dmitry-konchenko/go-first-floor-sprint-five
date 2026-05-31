package spentenergy

import (
	"errors"
	"time"
)

var (
	NegativeSteps    = errors.New("количество шагов не может быть отрицательным")
	NegativeWeight   = errors.New("вес должен быть больше 0")
	NegativeHeight   = errors.New("рост должен быть больше 0")
	NegativeDuration = errors.New("продолжительность должна быть больше 0")
	NegativeSpeed    = errors.New("не удалось рассчитать среднюю скорость")
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories вычисляет количество калорий, потраченных при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, NegativeSteps
	}
	if weight <= 0 {
		return 0, NegativeWeight
	}
	if height <= 0 {
		return 0, NegativeHeight
	}
	if duration <= 0 {
		return 0, NegativeDuration
	}
	speed := MeanSpeed(steps, height, duration)
	if speed <= 0 && steps > 0 && duration > 0 {
		return 0, NegativeSpeed
	}
	durationMinutes := duration.Minutes()
	baseCalories := (weight * speed * durationMinutes) / minInH
	calories := baseCalories * walkingCaloriesCoefficient
	return calories, nil
}

// RunningSpentCalories вычисляет количество калорий, потраченных при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, NegativeSteps
	}
	if weight <= 0 {
		return 0, NegativeWeight
	}
	if height <= 0 {
		return 0, NegativeHeight
	}
	if duration <= 0 {
		return 0, NegativeDuration
	}
	speed := MeanSpeed(steps, height, duration)
	// Дополнительная проверка скорости (если MeanSpeed вернула 0 из-за ошибки)
	if speed <= 0 && steps > 0 && duration > 0 {
		return 0, NegativeSpeed
	}
	durationMinutes := duration.Minutes()
	calories := (weight * speed * durationMinutes) / minInH
	return calories, nil
}

// MeanSpeed считает среднюю скорость в км/ч
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 || height <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// Distance считает пройденное расстояние в километрах
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm
	return distanceKm
}
