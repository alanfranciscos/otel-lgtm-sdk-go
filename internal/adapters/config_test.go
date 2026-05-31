package adapters

import (
	"testing"
)

func TestEnvConfigProvider_Require(t *testing.T) {
	provider := NewEnvConfigProvider()

	t.Run("should not panic when all keys are present", func(t *testing.T) {
		t.Setenv("TEST_KEY", "value")
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("did not expect panic, but got: %v", r)
			}
		}()
		provider.Require("TEST_KEY")
	})

	t.Run("should panic when key is missing", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic, but did not get one")
			}
		}()
		provider.Require("MISSING_KEY")
	})
}
