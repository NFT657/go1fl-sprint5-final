package actioninfo

import "fmt"

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)

		if err != nil {
			fmt.Printf("Ошибка при парсинге данных '%s': %v\n", data, err)
			continue
		}

		info, err := dp.ActionInfo()

		if err != nil {
			fmt.Printf("Ошибка при формировании информации об активности: %v\n", err)
			continue
		}
		fmt.Println(info)
	}
}
