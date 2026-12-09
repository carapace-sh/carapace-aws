package customizations

import (
	"github.com/carapace-sh/carapace-spec/pkg/command"
)

func init() {
	customizations["amplifygen3"] = func(cmd *command.Command) error {
		cmd.Name = "amplifygen3-api"
		return nil
	}
}
