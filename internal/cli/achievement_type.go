package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
	"github.com/sporttrax-inc/sporttrax-cli/internal/ui"
)

var achievementTypeCmd = &cobra.Command{
	Use:   "achievement-type",
	Short: "Work with achievement types",
	Long: `Browse the achievement catalog — the types of achievements a result
can earn (personal record, season record, qualifying standard, ...).

Use the type values with ` + "`sporttrax result list --achievement`" + `.`,
}

var achievementTypeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List achievement types",
	Example: `  sporttrax achievement-type list
  sporttrax achievement-type list --json`,
	Args: cobra.NoArgs,
	RunE: runAchievementTypeList,
}

func init() {
	achievementTypeCmd.AddCommand(achievementTypeListCmd)
	rootCmd.AddCommand(achievementTypeCmd)
}

func runAchievementTypeList(cmd *cobra.Command, args []string) error {
	env, err := environment(cmd)
	if err != nil {
		return err
	}
	token, err := requireToken(env)
	if err != nil {
		return err
	}

	items, err := newClient(cmd, env, token).GetData(cmd.Context(), "/achievement-types")
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if jsonOutput(cmd) {
		return ui.JSON(out, items)
	}

	tbl := ui.Table{Headers: []string{"TYPE", "ABBR", "NAME", "DESCRIPTION"}}
	for _, raw := range items {
		var a api.AchievementType
		if err := json.Unmarshal(raw, &a); err != nil {
			return fmt.Errorf("unexpected achievement type payload: %w", err)
		}
		tbl.Rows = append(tbl.Rows, []string{a.Type, a.Abbr, a.Name, a.Description})
	}
	if csvOutput(cmd) {
		return tbl.RenderCSV(out)
	}
	if len(tbl.Rows) == 0 && ui.IsTTY(out) {
		fmt.Fprintln(out, "No achievement types found")
		return nil
	}
	return tbl.Render(out)
}
