package spentenergy

import (
	"fmt"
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
	if steps <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение шагов = %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение веса %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение роста %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение проложительности времени %d", duration)
	}
	return (weight * MeanSpeed(steps, height, duration)) * duration.Minutes() / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение шагов = %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение веса %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение роста %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение проложительности времени %d", duration)
	}
	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
