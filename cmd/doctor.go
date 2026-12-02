package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/mohammadhprp/stack/internal/install"
)

func newDoctorCommand(cat *install.Catalog) *cobra.Command {
	var target string
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check installed skills and MCP configs for changes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runDoctor(cmd, cat, target)
		},
	}
	cmd.Flags().StringVar(&target, "target", ".", "target project directory")
	return cmd
}

func runDoctor(cmd *cobra.Command, cat *install.Catalog, target string) error {
	items, err := install.Discover(cat, target)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if len(items) == 0 {
		fmt.Fprintf(out, "No catalog skills or MCP servers found in %s; nothing installed from the current catalog.\n", target)
		return nil
	}
	ok, modified, missing := 0, 0, 0
	for _, item := range items {
		fmt.Fprintf(out, "%s/%s/%s\n", item.Harness, item.Kind, item.ID)
		for _, file := range item.Files {
			switch file.Status {
			case install.OK:
				ok++
			case install.Modified:
				modified++
			case install.Missing:
				missing++
			}
			fmt.Fprintf(out, "  %-8s %s\n", file.Status, file.Path)
		}
	}

	fmt.Fprintf(out, "Summary: %d ok, %d modified, %d missing\n", ok, modified, missing)
	if modified+missing > 0 {
		return fmt.Errorf("doctor: %d problem(s) found", modified+missing)
	}
	return nil
}
