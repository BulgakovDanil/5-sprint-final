package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	mInInH                     = 60.0
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories функция принимает количество шагов, продолжительность бега, вес, рост пользователя и возвращает количество калорий, потраченных при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the number of steps must be a positive number")
	}

	if weight <= 0 {
		//Если вес меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the weight must be a positive number")
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the height must be a positive number")
	}

	if duration <= 0 {
		//Если продолжительность меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the duration must be a positive number")
	}

	//Рассчитываем дистанцию с помощью Функции MeanSpeed
	speed := MeanSpeed(steps, height, duration)

	//Переводим длительность бега в минуты
	minute := float64(duration) / float64(time.Minute)

	//Рассчет калорий при беге
	calories := (weight * speed * minute) / mInInH

	//Рассчет калорий при ходьбе
	walk := calories * walkingCaloriesCoefficient

	return walk, nil
}

// RunningSpentCalories функция принимает количество шагов, продолжительность бега, вес, рост пользователя и возвращает количество калорий, потраченных при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the number of steps must be a positive number")
	}

	if weight <= 0 {
		//Если вес меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the weight must be a positive number")
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the height must be a positive number")
	}

	if duration <= 0 {
		//Если продолжительность меньше нуля, возвращаем ошибку
		return 0, fmt.Errorf("the duration must be a positive number")
	}

	//Рассчитываем дистанцию с помощью Функции MeanSpeed
	speed := MeanSpeed(steps, height, duration)

	//Переводим длительность бега в минуты
	minute := float64(duration) / float64(time.Minute)

	//Рассчет калорий при беге
	calories := (weight * speed * minute) / mInInH

	return calories, nil
}

// MeanSpeed функция принимает количество шагов, рост пользователя, продолжительность активности  и возвращает среднюю скорость.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ноль
		return 0
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ноль
		return 0
	}

	if duration <= 0 {
		//Если продолжительность меньше нуля, возвращаем ноль
		return 0
	}

	//Рассчитываем дистанцию с помощью функции Distance
	distances := Distance(steps, height)

	//Рассчитываем среднюю скорость
	speed := distances / duration.Hours()

	return speed
}

// Distance функция принимает количество шагов и рост пользователя в метрах, а возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {

	if steps <= 0 {
		//Если количество шагов меньше нуля, возвращаем ноль
		return 0
	}

	if height <= 0 {
		//Если рост меньше нуля, возвращаем ноль
		return 0
	}

	//Рассчет длины шага
	lenSteps := height * stepLengthCoefficient

	//Дистанция в метрах
	meters := float64(steps) * lenSteps

	//Дистанция в километрах
	kilometers := meters / mInKm

	return kilometers
}
