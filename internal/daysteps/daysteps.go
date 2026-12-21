package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	var sliсeData = strings.Split(datastring, `,`)
	if len(sliсeData) != 2 {
		return fmt.Errorf("Количество полученных данных не соотвествует 2 и равно %d", len(sliсeData))
	}
	countStep, err := strconv.Atoi(sliсeData[0])
	if err != nil {
		return fmt.Errorf("неверное количество шагов: %w", err)
	}
	if countStep <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным, получено %d", countStep)
	}
	durationTime, err := time.ParseDuration(sliсeData[1])
	if err != nil {
		return fmt.Errorf("не удалось разобрать продолжительность: %w", err)
	}
	if durationTime <= 0 {
		return fmt.Errorf("неверная продолжительность, меньше либо равно 0")
	}
	ds.Steps = countStep
	ds.Duration = durationTime
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка при расчете потраченных калорий: %w", err)
	}
	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return info, nil
}
