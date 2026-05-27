package env

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetString_Default(t *testing.T) {
	assert.Equal(t, "default", GetString("MISSING_ENV_KEY_FOR_TEST", "default"))
}

func TestGetString_FromEnv(t *testing.T) {
	_ = os.Setenv("TEST_B2_ENV_KEY", "value")
	defer os.Unsetenv("TEST_B2_ENV_KEY")

	assert.Equal(t, "value", GetString("TEST_B2_ENV_KEY", "default"))
}
