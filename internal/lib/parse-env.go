package lib

import (
	"errors"
	"strings"
)

func ParseEnvString(envString string) (string, string, error) {
	trimmedEnvString := strings.TrimSpace(envString)
	splittedString := strings.Split(trimmedEnvString, "=")
	if len(splittedString) > 2 {
		return "", "", errors.New(ParseEnvStringErrorScaffold + ParseEnvStringTooManyValues)
	}

	key := strings.TrimSpace(splittedString[0])
	value := strings.TrimSpace(splittedString[1])

	return key, value, nil
}
