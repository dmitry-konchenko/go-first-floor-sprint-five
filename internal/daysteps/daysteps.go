package daysteps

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
	ErrInvalidFormat    = errors.New("неверный формат строки: ожидается 'шаги,продолжительность'")
	ErrInvalidSteps     = errors.New("неверное значение шагов: ожидается целочисленное значение")
	ErrNegativeSteps    = errors.New("количество шагов должно быть больше 0")
	ErrInvalidDuration  = errors.New("неверный формат продолжительности: ожидается формат типа 3h50m")
	ErrNegativeDuration = errors.New("продолжительность должна быть больше 0")
)

// Ошибки, возвращаемые методом ActionInfo()
var (
	ErrCaloriesCalculation = errors.New("ошибка расчёта калорий")
)

// DaySteps - структура с данными о дневной прогулке
type DaySteps struct {
	Steps                 int           // количество шагов
	Duration              time.Duration // длительность прогулки
	personaldata.Personal               // встроенная структура Personal
}

// Parse парсит строку с данными формата "678,0h50m"
func (ds *DaySteps) Parse(datastring string) error {
	// Разделить строку на слайс строк
	parts := strings.Split(datastring, ",")

	// Проверить, чтобы длина слайса была равна 2
	if len(parts) != 2 {
		return ErrInvalidFormat
	}

	// Преобразовать первый элемент (количество шагов) в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return ErrInvalidSteps
	}
	if steps <= 0 {
		return ErrNegativeSteps
	}
	ds.Steps = steps

	// Преобразовать второй элемент в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return ErrInvalidDuration
	}
	if duration <= 0 {
		return ErrNegativeDuration
	}
	ds.Duration = duration

	return nil
}

// ActionInfo формирует и возвращает строку с данными о прогулке
func (ds DaySteps) ActionInfo() (string, error) {
	// Вычислить дистанцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Вычислить количество сожжённых калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrCaloriesCalculation, err)
	}

	// Сформировать и вернуть строку с информацией
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.",
		ds.Steps, distance, calories)

	return result, nil
}
