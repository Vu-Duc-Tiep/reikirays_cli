// Custom command: posts read — fetches a post and strips HTML for clean reading.

package cli

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"reikirays-pp-cli/internal/cliutil"
)

var reHTMLTag = regexp.MustCompile(`<[^>]+>`)
var reMultiSpace = regexp.MustCompile(`\n{3,}`)

func stripHTML(s string) string {
	s = reHTMLTag.ReplaceAllString(s, "\n")
	s = cliutil.CleanText(s)
	s = reMultiSpace.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func newPostsReadCmd(flags *rootFlags) *cobra.Command {
	var full bool

	cmd := &cobra.Command{
		Use:     "read <id>",
		Short:   "Read a post as clean plain text (HTML stripped)",
		Example: "  reikirays-pp-cli posts read 128983\n  reikirays-pp-cli posts read 128983 --full",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			path := "/posts/{id}"
			path = replacePathParam(path, "id", args[0])
			data, _, err := resolveRead(cmd.Context(), c, flags, "posts", false, path, map[string]string{}, nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			var post map[string]any
			if err := json.Unmarshal(data, &post); err != nil {
				return fmt.Errorf("parsing post: %w", err)
			}

			title := extractRendered(post, "title")
			date := ""
			if d, ok := post["date"].(string); ok && len(d) >= 10 {
				date = d[:10]
			}
			link := ""
			if l, ok := post["link"].(string); ok {
				link = l
			}
			content := stripHTML(extractRendered(post, "content"))

			const limit = 5000
			truncated := false
			if !full && len(content) > limit {
				content = content[:limit]
				truncated = true
			}

			fmt.Fprintf(cmd.OutOrStdout(), "# %s\n", cliutil.CleanText(title))
			fmt.Fprintf(cmd.OutOrStdout(), "Date: %s\n", date)
			if link != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "URL:  %s\n", link)
			}
			fmt.Fprintln(cmd.OutOrStdout(), strings.Repeat("─", 60))
			fmt.Fprintln(cmd.OutOrStdout(), content)
			if truncated {
				fmt.Fprintf(cmd.OutOrStdout(), "\n... [truncated at %d chars — use --full to read entire article]\n", limit)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&full, "full", false, "Show complete article without truncation")
	return cmd
}

func extractRendered(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		switch t := v.(type) {
		case map[string]any:
			if r, ok := t["rendered"].(string); ok {
				return r
			}
		case string:
			return t
		}
	}
	return ""
}
