package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dmitry-konchenko/go-first-floor-sprint-four/internal/personaldata"
	"github.com/dmitry-konchenko/go-first-floor-sprint-four/internal/spentenergy"
)

// Ошибки, возвращаемые методом Parse()
var (
	ErrInvalidFormat    = errors.New("неверный формат строки: ожидается 'шаги,тип тренировки,продолжительность'")
	ErrInvalidSteps     = errors.New("неверное значение шагов: ожидается целочисленное значение")
	ErrNegativeSteps    = errors.New("количество шагов должно быть больше 0")
	ErrInvalidDuration  = errors.New("неверный формат продолжительности: ожидается формат типа 3h50m")
	ErrNegativeDuration = errors.New("продолжительность должна быть больше 0")
)

// Ошибки, возвращаемые методом ActionInfo()
var (
	ErrInvalidSpeed    = errors.New("не удалось рассчитать среднюю скорость")
	ErrInvalidTraining = errors.New("неизвестный тип тренировки")
	ErrWalkingCalories = errors.New("ошибка расчёта калорий для ходьбы")
	ErrRunningCalories = errors.New("ошибка расчёта калорий для бега")
)

// Training - структура с данными о тренировке
type Training struct {
	Steps                 int           // количество шагов
	TrainingType          string        // тип тренировки (бег или ходьба)
	Duration              time.Duration // длительность тренировки
	personaldata.Personal               // встроенная структура Personal
}

// Parse парсит строку с данными формата "3456,Ходьба,3h00m"
func (t *Training) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return ErrInvalidFormat
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return ErrInvalidSteps
	}
	if steps <= 0 {
		return ErrNegativeSteps
	}
	t.Steps = steps
	t.TrainingType = parts[1]
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return ErrInvalidDuration
	}
	if duration <= 0 {
		return ErrNegativeDuration
	}
	t.Duration = duration

	return nil
}

// ActionInfo формирует и возвращает строку с данными о тренировке
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if speed <= 0 && t.Steps > 0 && t.Duration > 0 {
		return "", ErrInvalidSpeed
	}
	var calories float64
	var calcErr error
	switch t.TrainingType {
	case "Ходьба":
		calories, calcErr = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if calcErr != nil {
			return "", fmt.Errorf("%w: %v", ErrWalkingCalories, calcErr)
		}

	case "Бег":
		calories, calcErr = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if calcErr != nil {
			return "", fmt.Errorf("%w: %v", ErrRunningCalories, calcErr)
		}

	default:
		return "", ErrInvalidTraining
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, speed, calories)

	return result, nil
}
