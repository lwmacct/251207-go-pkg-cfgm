package cfgm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type rootFlagConfig struct {
	Sub struct {
		Name string `json:"name"`
	} `json:"sub"`
}

func TestRootConfigFlagWorksWithSubcommand(t *testing.T) {
	configPath := writeTempConfig(t, "sub:\n  name: file\n")
	manager := MustNew(rootFlagConfig{}, WithoutDefaultPaths())
	var loaded *rootFlagConfig
	sub := &cli.Command{
		Name: "sub",
		Action: manager.Action(func(_ context.Context, _ *cli.Command, cfg *rootFlagConfig) error {
			loaded = cfg
			return nil
		}),
	}
	root := &cli.Command{Name: "app", Commands: []*cli.Command{sub}}
	manager.MustConfigure(root)

	require.NoError(t, root.Run(t.Context(), []string{"app", "sub", "--config", configPath}))
	require.Equal(t, "file", loaded.Sub.Name)
}

func TestRootEnvPrefixFlagWorksWithSubcommand(t *testing.T) {
	t.Setenv("CUSTOM_SUB_NAME", "env")
	manager := MustNew(rootFlagConfig{}, WithoutDefaultPaths(), WithoutEnv())
	var loaded *rootFlagConfig
	sub := &cli.Command{
		Name: "sub",
		Action: manager.Action(func(_ context.Context, _ *cli.Command, cfg *rootFlagConfig) error {
			loaded = cfg
			return nil
		}),
	}
	root := &cli.Command{Name: "app", Commands: []*cli.Command{sub}}
	manager.MustConfigure(root)

	require.NoError(t, root.Run(t.Context(), []string{"app", "sub", "--env-prefix", "CUSTOM_"}))
	require.Equal(t, "env", loaded.Sub.Name)
}
