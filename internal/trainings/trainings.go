package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return errors.New("Ожидаются три значения: количество шагов, вид активности и продолжительность")
	}

	stepsStr := parts[0]
	activity := parts[1]
	durationStr := parts[2]

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("Не удалось преобразовать количество шагов в число: %w", err)
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("Не удалось парсить продолжительность: %w", err)
	}
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}

	t.Steps = steps
	t.TrainingType = activity
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// Вычисляем дистанцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance == 0 {
		return "", fmt.Errorf("Дистанция равна нулю")
	}

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if speed == 0 {
		return "", fmt.Errorf("Скорость равна нулю")
	}

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("Неизвестный тип тренировки: %s", t.TrainingType)
	}
	if err != nil {
		return "", fmt.Errorf("Ошибка при вычислении калорий для тренировки '%s': %w", t.TrainingType, err)
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
