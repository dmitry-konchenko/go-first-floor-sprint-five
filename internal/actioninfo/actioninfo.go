package actioninfo

import (
	"log"
)

// DataParser интерфейс для парсинга данных и получения информации
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает слайс строк с данными, используя переданный парсер
func Info(dataset []string, dp DataParser) {
	for _, dataString := range dataset {
		err := dp.Parse(dataString)
		if err != nil {
			log.Printf("Ошибка парсинга строки '%s': %v", dataString, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка получения информации: %v", err)
			continue
		}

		log.Println(info)
	}
}
