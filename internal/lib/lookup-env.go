package lib

import (
	"errors"
	"fmt"
	"os"
)

func LookupEnv(key string, value string) error {
	if _, exists := os.LookupEnv(key); !exists {
		if err := os.Setenv(key, value); err != nil {
			return errors.New(
				ParseEnvStringErrorScaffold + SetEnvGoneWrong + fmt.Sprintf("Ключ: %s Значение: %s", key, value),
			)
		}
	}

	return nil
}
