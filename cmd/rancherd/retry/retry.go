package retry

import (
	"os"
	"path/filepath"
	"time"

	"github.com/harvester/rancherd/pkg/retry"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

// holdDir holds one file per step name; while /run/rancherd-hold/<step> exists,
// that step blocks before running its command. Debug only.
const holdDir = "/run/rancherd-hold"

func NewRetry() *cobra.Command {
	r := &Retry{}
	cmd := &cobra.Command{
		Use:                "retry",
		Short:              "Retry command until it succeeds",
		DisableFlagParsing: true,
		Hidden:             true,
		RunE:               r.Run,
	}

	cmd.Flags().BoolVar(&r.SleepFirst, "sleep-first", false, "Sleep 5 seconds before running command")

	return cmd
}

type Retry struct {
	SleepFirst bool
}

func (p *Retry) Run(cmd *cobra.Command, args []string) error {
	if step := os.Getenv("RANCHERD_STEP"); step != "" {
		hold := filepath.Join(holdDir, step)
		for {
			if _, err := os.Stat(hold); err != nil {
				break
			}
			logrus.Infof("holding step %s until %s is removed", step, hold)
			time.Sleep(2 * time.Second)
		}
	}
	if p.SleepFirst {
		time.Sleep(5 * time.Second)
	}
	return retry.Retry(cmd.Context(), 15*time.Second, args)
}
