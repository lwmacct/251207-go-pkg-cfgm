package cfgm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type flagCollisionConfig struct {
	Sub struct {
		Name string `json:"name"`
	} `json:"sub"`
}

func TestConfigureRejectsControlFlagCollisions(t *testing.T) {
	tests := []struct {
		name        string
		commandName string
		flag        cli.Flag
		withAction  bool
	}{
		{name: "config", commandName: "sub", flag: &cli.StringFlag{Name: "config"}, withAction: true},
		{name: "config alias", commandName: "sub", flag: &cli.StringFlag{Name: "value", Aliases: []string{"c"}}, withAction: true},
		{name: "env prefix", commandName: "sub", flag: &cli.StringFlag{Name: "env-prefix"}, withAction: true},
		{name: "env prefix alias", commandName: "sub", flag: &cli.StringFlag{Name: "value", Aliases: []string{"e"}}, withAction: true},
		{name: "command without action", commandName: "sub", flag: &cli.StringFlag{Name: "config"}, withAction: false},
		{name: "command without config struct", commandName: "other", flag: &cli.StringFlag{Name: "config"}, withAction: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manager := MustNew(flagCollisionConfig{}, WithoutDefaultPaths())
			command := &cli.Command{
				Name:  test.commandName,
				Flags: []cli.Flag{test.flag},
			}
			if test.withAction {
				command.Action = manager.Action(func(context.Context, *cli.Command, *flagCollisionConfig) error {
					return nil
				})
			}
			root := &cli.Command{Name: "app", Commands: []*cli.Command{command}}

			err := manager.Configure(root)
			require.ErrorContains(t, err, "defines reserved root flag")
			require.Len(t, command.Flags, 1, "Configure must not mutate flags on failure")
			require.Empty(t, root.Flags, "Configure must not mutate root flags on failure")
		})
	}
}

func TestConfigureAllowsOrdinarySubcommandFlags(t *testing.T) {
	manager := MustNew(flagCollisionConfig{}, WithoutDefaultPaths())
	command := &cli.Command{
		Name:  "sub",
		Flags: []cli.Flag{&cli.StringFlag{Name: "ordinary"}},
		Action: manager.Action(func(context.Context, *cli.Command, *flagCollisionConfig) error {
			return nil
		}),
	}
	root := &cli.Command{Name: "app", Commands: []*cli.Command{command}}
	require.NoError(t, manager.Configure(root))
}
