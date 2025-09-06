package ftracker

import (
	"fmt"
	"math"
)

const (
	lenStep   = 0.65
	mInKm     = 1000
	minInH    = 60
	kmhInMsec = 0.278
	cmInM     = 100
)

func distance(action int) float64 {
	return float64(action) * lenStep / mInKm
}

func meanSpeed(action int, duration float64) float64 {
	if duration == 0 {
		return 0
	}
	d := distance(action)
	return d / duration
}

func ShowTrainingInfo(action int, trainingType string, duration, weight, height float64, lengthPool, countPool int) string {
	switch {
	case trainingType == "Бег":
		d := distance(action)
		s := meanSpeed(action, duration)
		c := RunningSpentCalories(action, weight, duration)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingType, duration, d, s, c)
	case trainingType == "Ходьба":
		d := distance(action)
		s := meanSpeed(action, duration)
		c := WalkingSpentCalories(action, duration, weight, height)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingType, duration, d, s, c)
	case trainingType == "Плавание":
		d := distance(action)
		s := swimmingMeanSpeed(lengthPool, countPool, duration)
		c := SwimmingSpentCalories(lengthPool, countPool, duration, weight)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingType, duration, d, s, c)
	default:
		return "неизвестный тип тренировки"
	}
}

const (
	runningCaloriesMeanSpeedMultiplier = 18
	runningCaloriesMeanSpeedShift      = 1.79
)

func RunningSpentCalories(action int, weight, duration float64) float64 {
	s := meanSpeed(action, duration)
	return (runningCaloriesMeanSpeedMultiplier * s * runningCaloriesMeanSpeedShift) * weight / mInKm * duration * minInH
}

const (
	walkingCaloriesWeightMultiplier = 0.035
	walkingSpeedHeightMultiplier    = 0.029
)

func WalkingSpentCalories(action int, duration, weight, height float64) float64 {
	s := meanSpeed(action, duration) * kmhInMsec
	h := height / cmInM
	return (walkingCaloriesWeightMultiplier*weight + (math.Pow(s, 2)/h)*walkingSpeedHeightMultiplier*weight) * duration * minInH
}

const (
	swimmingCaloriesMeanSpeedShift   = 1.1
	swimmingCaloriesWeightMultiplier = 2
)

func swimmingMeanSpeed(lengthPool, countPool int, duration float64) float64 {
	if duration == 0 {
		return 0
	}
	return float64(lengthPool) * float64(countPool) / mInKm / duration
}

func SwimmingSpentCalories(lengthPool, countPool int, duration, weight float64) float64 {
	s := swimmingMeanSpeed(lengthPool, countPool, duration)
	return (s + swimmingCaloriesMeanSpeedShift) * swimmingCaloriesWeightMultiplier * weight * duration
}
