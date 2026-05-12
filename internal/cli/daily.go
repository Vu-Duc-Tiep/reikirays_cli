// Custom command: daily — morning briefing with the 5 latest Reiki articles.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"reikirays-pp-cli/internal/cliutil"
)

func newDailyCmd(flags *rootFlags) *cobra.Command {
	var categoryID int
	var count int

	cmd := &cobra.Command{
		Use:   "daily",
		Short: "Daily briefing: latest Reiki articles with excerpts",
		Long: `Fetches the most recent articles and displays them as a morning briefing.
Each entry shows the title, date, and a clean excerpt — no HTML.

Use --category to focus on a specific topic (default: all articles).
Run with --json to pipe into other tools.`,
		Example: "  reikirays-pp-cli daily\n  reikirays-pp-cli daily --count 10\n  reikirays-pp-cli daily --category 6566",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			params := map[string]string{
				"per_page": fmt.Sprintf("%d", count),
				"orderby":  "date",
				"order":    "desc",
			}
			if categoryID != 0 {
				params["categories"] = fmt.Sprintf("%d", categoryID)
			}

			data, _, err := resolveRead(cmd.Context(), c, flags, "posts", true, "/posts", params, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			if flags.asJSON {
				return printOutput(cmd.OutOrStdout(), data, true)
			}

			var posts []map[string]any
			if err := json.Unmarshal(data, &posts); err != nil {
				return fmt.Errorf("parsing posts: %w", err)
			}

			today := time.Now().Format("Monday, January 2, 2006")
			fmt.Fprintf(cmd.OutOrStdout(), "=== Reiki Rays Daily Briefing — %s ===\n\n", today)

			for i, post := range posts {
				title := cliutil.CleanText(extractRendered(post, "title"))
				date := ""
				if d, ok := post["date"].(string); ok && len(d) >= 10 {
					date = d[:10]
				}
				link := ""
				if l, ok := post["link"].(string); ok {
					link = l
				}
				excerpt := stripHTML(extractRendered(post, "excerpt"))
				// Trim to 200 chars for briefing
				if len(excerpt) > 200 {
					excerpt = excerpt[:200]
					if idx := strings.LastIndex(excerpt, " "); idx > 150 {
						excerpt = excerpt[:idx]
					}
					excerpt += "..."
				}

				fmt.Fprintf(cmd.OutOrStdout(), "%d. %s\n", i+1, title)
				fmt.Fprintf(cmd.OutOrStdout(), "   %s | %s\n", date, link)
				if excerpt != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "   %s\n", excerpt)
				}
				fmt.Fprintln(cmd.OutOrStdout())
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Use 'reikirays-pp-cli posts read <id>' to read any article in full.\n")
			return nil
		},
	}

	cmd.Flags().IntVar(&categoryID, "category", 0, "Filter by category ID (0 = all articles)")
	cmd.Flags().IntVar(&count, "count", 5, "Number of articles to show")
	return cmd
}
