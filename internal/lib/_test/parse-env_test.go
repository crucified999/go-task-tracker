package lib_test

import (
	"testing"
	"strings"
	"task-tracker/internal/lib"
)

func TestParseEnvString(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantKey   string
		wantValue string
		wantErr   string
	}{
		{
			name:      "Стандартная строка",
			input:     "LOG_LEVEL=DEBUG",
			wantKey:   "LOG_LEVEL",
			wantValue: "DEBUG",
		},
		{
			name:      "Строка с пробелами",
			input:     "      LOG_LEVEL     =     DEBUG    ",
			wantKey:   "LOG_LEVEL",
			wantValue: "DEBUG",
		},
		{
			name:    "Строка с большим количеством значений",
			input:   "LOG_LEVEL=DEBUG=YES",
			wantErr: lib.ParseEnvStringTooManyValues,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotKey, gotValue, err := lib.ParseEnvString(tc.input)

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("ожидали ошибку %q, но получили nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("ошибка %q не содержит ожидаемый текст %q", err.Error(), tc.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if gotKey != tc.wantKey {
				t.Errorf("ключ = %q; хотим %q", gotKey, tc.wantKey)
			}
			if gotValue != tc.wantValue {
				t.Errorf("значение = %q; хотим %q", gotValue, tc.wantValue)
			}
		})
	}

}
