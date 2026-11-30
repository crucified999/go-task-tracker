package lib

import "fmt"

type EnvRule func(string) error

func ValidateEnv(key string, value string, rules ...EnvRule) error {
	for _, rule := range rules {
		if err := rule(value); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}
	return nil
}

func OneOf[T ~string](allowed ...T) EnvRule {
	return func(value string) error {
		for _, v := range allowed {
			if v == T(value) {
				return nil
			}
		}

		return fmt.Errorf("Ожидается одно из значений %v", allowed)
	}
}
