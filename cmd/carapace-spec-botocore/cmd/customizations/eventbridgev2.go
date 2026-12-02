package customizations

import (
	"github.com/carapace-sh/carapace-spec/pkg/command"
)

func init() {
	customizations["eventbridgev2"] = func(cmd *command.Command) error {
		cmd.Name = "eventsv2"
		return nil
	}
}
