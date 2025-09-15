package daysteps

import (
	"fmt"
	"log"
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

// Parse метод парсит строку с данными формата "678,0h50m" и записывает данные в соответствующие поля структуры DaySteps.
func (ds *DaySteps) Parse(datastring string) (err error) {

	//Разделение строки "datastring" на слайс
	split := strings.Split(datastring, ",")

	if len(split) != 2 {
		return fmt.Errorf("incorrect format of input data: %w", err)
	}

	//Преобразование первого элемента в число
	ds.Steps, err = strconv.Atoi(split[0])
	if err != nil {
		//Если преобразование не удалось, возвращаем ошибку
		return fmt.Errorf("incorrect format of the number of steps: %w", err)
	}

	if ds.Steps <= 0 {
		//Если количество шагов не больше нуля, возвращаем ошибку
		return fmt.Errorf("the number of steps must be a positive number")
	}

	//Парсинг второго элемента
	ds.Duration, err = time.ParseDuration(split[1])
	if err != nil {
		//Если парсин не удался, возвращаем ошибку
		return fmt.Errorf("incorrect format of duration: %w", err)
	}

	if ds.Duration <= 0 {
		//Если продолжительность не больше нуля, возврашаем ошибку
		return fmt.Errorf("the duration must be a positive number")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	//Рассчет дистанции
	distances := spentenergy.Distance(ds.Steps, ds.Height)
	if distances <= 0 {
		return "", fmt.Errorf("distance must be a positive number")
	}

	//Рассчет калорий для ходьбы
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		//Если вызов функции неудался, логируем и возвращаем ошибку
		log.Println("Error calculating calories for walking:", err)
		return "", fmt.Errorf("failed to calculate calories for walking: %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distances, calories), nil

}
