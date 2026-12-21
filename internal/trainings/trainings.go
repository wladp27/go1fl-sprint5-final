package trainings

import (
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
	sliсeData := strings.Split(datastring, ",")
	if len(sliсeData) != 3 {
		return fmt.Errorf("Количество полученных данных не соотвествует 3 и равно %d", len(sliсeData))
	}
	countSteps, err := strconv.Atoi(sliсeData[0])
	if err != nil {
		return fmt.Errorf("не удалось преобразовать количество шагов: %w", err)
	}
	if countSteps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным, получено %d", countSteps)
	}
	if sliсeData[1] == "" {
		return fmt.Errorf("Получена пустая строка")
	}
	durationTime, err := time.ParseDuration(sliсeData[2])
	if err != nil {
		return fmt.Errorf("не удалось разобрать продолжительность: %w", err)
	}
	if durationTime <= 0 {
		return fmt.Errorf("неверная продолжительность, меньше либо равно 0")
	}
	t.Steps = countSteps
	t.Duration = durationTime
	t.TrainingType = sliсeData[1]
	return nil
}

func (t Training) ActionInfo() (info string, err error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	typeSport := t.TrainingType
	var calories float64
	switch typeSport {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("ошибка при расчете потраченных калорий: %w", err)
	}

	infoAction := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	)
	return infoAction, nil
}
