package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name          string
		authToken     string
		unsetToken    bool
		dbPath        string
		expected      Config
		expectedError bool
	}{
		{
			name:       "success",
			authToken:  "test-token",
			unsetToken: false,
			dbPath:     "test.db",
			expected: Config{
				DBPath:    "test.db",
				AuthToken: "test-token",
			},
			expectedError: false,
		},
		{
			name:       "default DB path",
			authToken:  "test-token",
			unsetToken: false,
			dbPath:     "",
			expected: Config{
				DBPath:    "users.db",
				AuthToken: "test-token",
			},
			expectedError: false,
		},
		{
			name:          "missing token",
			unsetToken:    true,
			dbPath:        "test.db",
			expected:      Config{},
			expectedError: true,
		},
		{
			name:          "empty token",
			authToken:     "",
			unsetToken:    false,
			dbPath:        "test.db",
			expected:      Config{},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AUTH_TOKEN", tt.authToken)
			t.Setenv("DB_PATH", tt.dbPath)

			if tt.unsetToken {
				if err := os.Unsetenv("AUTH_TOKEN"); err != nil {
					t.Fatal(err)
				}
			}

			cfg, err := Load()

			if cfg != tt.expected {
				t.Errorf(
					"expected %+v, got %+v",
					tt.expected,
					cfg,
				)
			}
			if tt.expectedError && err == nil {
				t.Errorf(
					"expected error, got nil",
				)
			}
			if !tt.expectedError && err != nil {
				t.Errorf(
					"expected nil, got %v",
					err,
				)
			}
		})
	}
}
