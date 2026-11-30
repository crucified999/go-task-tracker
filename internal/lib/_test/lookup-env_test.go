package lib_test

import (
	"fmt"
	"strings"
	"task-tracker/internal/lib"
	"testing"
)

func TestLookupEnv(t *testing.T) {
	inputKeyTest2 := "TEST=TEST"
	inputVal := "SUCCESS"

	tests := []struct{
		name       string
		inputKey   string
		inputValue string
		ok         bool
		wantErr    string
	}{
		{
			name: "Установка несуществующей строки",
			inputKey: "TEST",
			inputValue: inputVal,
			ok: true,
		},
		{
			name: "Установка уже существующей строки",
			inputKey: inputKeyTest2,
			inputValue: inputVal,
			ok: false,
			wantErr: lib.ParseEnvStringErrorScaffold + lib.SetEnvGoneWrong + fmt.Sprintf("Ключ: %s, Значение: %s", inputKeyTest2, inputVal),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := lib.LookupEnv(tc.inputKey, tc.inputValue)

			if tc.ok {
				if err != nil {
					t.Fatalf("не ожидали ошибку: %s", err)
				}
			} else {
				if strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("ожидали ошибку: %s, но получили: %s", tc.wantErr, err)
				}
			}
		})
	}
}
