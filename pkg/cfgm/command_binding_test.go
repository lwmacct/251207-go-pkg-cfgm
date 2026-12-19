package cfgm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type requiredCommandConfig struct {
	Server struct {
		Addr string `json:"addr"`
	} `json:"server"`
}

func TestRequireCommandsAcceptsBoundCommand(t *testing.T) {
	manager := MustNew(requiredCommandConfig{}, WithoutDefaultPaths(), RequireCommands("server"))
	server := &cli.Command{
		Name: "server",
		Action: manager.Action(func(_ context.Context, _ *cli.Command, _ *requiredCommandConfig) error {
			return nil
		}),
	}
	root := &cli.Command{Name: "app", Commands: []*cli.Command{server}}
	require.NoError(t, manager.Configure(root))
}

func TestRequireCommandsRejectsMissingCommand(t *testing.T) {
	manager := MustNew(requiredCommandConfig{}, WithoutDefaultPaths(), RequireCommands("missing"))
	root := &cli.Command{Name: "app"}
	err := manager.Configure(root)
	require.ErrorContains(t, err, `required command "missing"`)
}

func TestRequireCommandsRejectsCommandWithoutAction(t *testing.T) {
	manager := MustNew(requiredCommandConfig{}, WithoutDefaultPaths(), RequireCommands("server"))
	root := &cli.Command{Name: "app", Commands: []*cli.Command{{Name: "server"}}}
	err := manager.Configure(root)
	require.ErrorContains(t, err, `required command "server"`)
}

func TestRequireCommandsRejectsCommandWithoutStruct(t *testing.T) {
	type config struct {
		Name string `json:"name"`
	}
	manager := MustNew(config{}, WithoutDefaultPaths(), RequireCommands("server"))
	server := &cli.Command{
		Name: "server",
		Action: manager.Action(func(_ context.Context, _ *cli.Command, _ *config) error {
			return nil
		}),
	}
	root := &cli.Command{Name: "app", Commands: []*cli.Command{server}}
	err := manager.Configure(root)
	require.ErrorContains(t, err, `required command "server"`)
}

func TestRequireCommandsRejectsEmptyPath(t *testing.T) {
	_, err := New(requiredCommandConfig{}, RequireCommands(""))
	require.ErrorContains(t, err, "must not be empty")
}
