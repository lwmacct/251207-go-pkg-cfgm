package cfgm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type envPolicyConfig struct {
	Name string `json:"name"`
}

func TestWithoutEnvDisablesImplicitEnv(t *testing.T) {
	t.Setenv("APP_NAME", "from-env")
	manager := MustNew(envPolicyConfig{Name: "default"}, WithoutDefaultPaths(), WithoutEnv())
	var loaded *envPolicyConfig
	root := configuredRoot(t, manager, func(_ context.Context, _ *cli.Command, cfg *envPolicyConfig) error {
		loaded = cfg
		return nil
	})
	require.NoError(t, root.Run(t.Context(), []string{"app"}))
	require.Equal(t, "default", loaded.Name)
}

func TestEnvPrefixOverridesAppName(t *testing.T) {
	t.Setenv("CUSTOM_NAME", "from-custom")
	manager := MustNew(envPolicyConfig{Name: "default"}, WithoutDefaultPaths(), EnvPrefix("CUSTOM_"))
	var loaded *envPolicyConfig
	root := configuredRoot(t, manager, func(_ context.Context, _ *cli.Command, cfg *envPolicyConfig) error {
		loaded = cfg
		return nil
	})
	require.NoError(t, root.Run(t.Context(), []string{"app"}))
	require.Equal(t, "from-custom", loaded.Name)
}

func TestExplicitEnvPrefixOverridesWithoutEnv(t *testing.T) {
	t.Setenv("EXPLICIT_NAME", "from-explicit")
	manager := MustNew(envPolicyConfig{Name: "default"}, WithoutDefaultPaths(), WithoutEnv())
	var loaded *envPolicyConfig
	root := configuredRoot(t, manager, func(_ context.Context, _ *cli.Command, cfg *envPolicyConfig) error {
		loaded = cfg
		return nil
	})
	require.NoError(t, root.Run(t.Context(), []string{"app", "--env-prefix", "EXPLICIT_"}))
	require.Equal(t, "from-explicit", loaded.Name)
}

func TestEmptyEnvPrefixDisablesImplicitEnv(t *testing.T) {
	t.Setenv("APP_NAME", "from-env")
	manager := MustNew(envPolicyConfig{Name: "default"}, WithoutDefaultPaths(), EnvPrefix(""))
	var loaded *envPolicyConfig
	root := configuredRoot(t, manager, func(_ context.Context, _ *cli.Command, cfg *envPolicyConfig) error {
		loaded = cfg
		return nil
	})
	require.NoError(t, root.Run(t.Context(), []string{"app"}))
	require.Equal(t, "default", loaded.Name)
}

func TestWithoutEnvDoesNotDisableExplicitEnvSource(t *testing.T) {
	t.Setenv("APP_NAME", "from-explicit-source")
	manager := MustNew(envPolicyConfig{Name: "default"}, WithoutDefaultPaths(), WithoutEnv())
	cfg, err := manager.Load(t.Context(), Env("APP_"))
	require.NoError(t, err)
	require.Equal(t, "from-explicit-source", cfg.Name)
}
