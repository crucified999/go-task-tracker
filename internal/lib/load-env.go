package lib

import (
	"bufio"
	"fmt"
	"os"
)

func LoadEnv(fileName string) (map[string]string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, fmt.Errorf("Не удалось открыть файл %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	m := make(map[string]string)

	for scanner.Scan() {
		key, value, err := ParseEnvString(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("%s", err)
		}

		m[key] = value
	}

	return m, scanner.Err()
}
