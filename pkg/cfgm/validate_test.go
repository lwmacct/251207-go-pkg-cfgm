package cfgm

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type validatedConfig struct {
	Value string `json:"value"`
	calls int
}

func (c *validatedConfig) Validate() error {
	c.calls++
	if c.Value == "invalid" {
		return errors.New("value is invalid")
	}
	return nil
}

func TestManagerRunsAutomaticValidator(t *testing.T) {
	manager := MustNew(validatedConfig{Value: "default"}, WithoutDefaultPaths())
	cfg, err := manager.Load(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, cfg.calls)
}

func TestManagerRejectsInvalidConfig(t *testing.T) {
	manager := MustNew(validatedConfig{Value: "invalid"}, WithoutDefaultPaths())
	_, err := manager.Load(t.Context())
	require.ErrorContains(t, err, "validate config: value is invalid")
}

func TestWithValidateOverridesAutomaticValidator(t *testing.T) {
	var got *validatedConfig
	manager := MustNew(
		validatedConfig{Value: "default"},
		WithoutDefaultPaths(),
		WithValidate(func(cfg *validatedConfig) error {
			got = cfg
			return errors.New("explicit validation")
		}),
	)
	_, err := manager.Load(t.Context())
	require.ErrorContains(t, err, "validate config: explicit validation")
	require.NotNil(t, got)
	require.Equal(t, "default", got.Value)
	require.Zero(t, got.calls)
}

func TestWithValidateRejectsNil(t *testing.T) {
	_, err := New(validatedConfig{}, WithValidate[validatedConfig](nil))
	require.ErrorContains(t, err, "validate must not be nil")
}

func TestWithValidateRejectsTypeMismatch(t *testing.T) {
	type otherConfig struct{}
	_, err := New(validatedConfig{}, WithValidate[otherConfig](func(*otherConfig) error {
		return nil
	}))
	require.ErrorContains(t, err, "does not match config type")
}

func TestManagerRunsValidatorOnCLIAction(t *testing.T) {
	manager := MustNew(validatedConfig{Value: "default"}, WithoutDefaultPaths())
	root := configuredRoot(t, manager, func(_ context.Context, _ *cli.Command, _ *validatedConfig) error {
		return nil
	})
	err := root.Run(t.Context(), []string{"app", "--value", "invalid"})
	require.ErrorContains(t, err, "validate config: value is invalid")
}
