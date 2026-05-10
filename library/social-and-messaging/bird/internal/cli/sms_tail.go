// Copyright 2026 cleverai-zh. Licensed under Apache-2.0. See LICENSE.
package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/mvanhorn/printing-press-library/library/social-and-messaging/bird/internal/cliutil"
	"github.com/spf13/cobra"
)

type tailRow struct {
	ID        string `json:"id"`
	Direction string `json:"direction,omitempty"`
	Status    string `json:"status,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

func newSmsTailCmd(flags *rootFlags) *cobra.Command {
	var (
		channelID string
		since     string
		limit     int
	)
	cmd := &cobra.Command{
		Use:   "tail",
		Short: "Tail recent inbound and outbound SMS on a channel since a cursor.",
		Long: `Lists messages on the SMS channel from the most recent ones backwards,
filtered to those newer than --since (default 5m). Polls Bird's Channels
API once per invocation; pipe through 'watch' for live-tail behavior.`,
		Example: `  bird-pp-cli sms tail --channel-id ch_sms_1 --since 5m --json
  bird-pp-cli sms tail --since 1h --json`,
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if channelID == "" {
				channelID = defaultChannelID()
			}
			if channelID == "" {
				return fmt.Errorf("--channel-id is required (or set BIRD_CHANNEL_ID)")
			}
			d, err := parseDayDuration(since)
			if err != nil {
				return fmt.Errorf("parsing --since %q: %w", since, err)
			}
			cutoff := time.Now().Add(-d)
			if dryRunOK(flags) {
				return nil
			}
			if cliutil.IsVerifyEnv() {
				return printJSONFiltered(cmd.OutOrStdout(), []tailRow{}, flags)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/channels/%s/messages", channelID)
			data, err := c.Get(path, map[string]string{"limit": fmt.Sprintf("%d", limit)})
			if err != nil {
				return classifyAPIError(err, flags)
			}
			rows := parseMessagesEnvelope(data)
			out := make([]tailRow, 0, len(rows))
			for _, m := range rows {
				row := tailRow{}
				if s, ok := m["id"].(string); ok {
					row.ID = s
				}
				if s, ok := m["direction"].(string); ok {
					row.Direction = s
				}
				if s, ok := m["status"].(string); ok {
					row.Status = s
				}
				if s, ok := m["createdAt"].(string); ok {
					row.CreatedAt = s
				}
				if row.CreatedAt != "" {
					if t, err := time.Parse(time.RFC3339, row.CreatedAt); err == nil && t.Before(cutoff) {
						continue
					}
				}
				out = append(out, row)
			}
			sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&channelID, "channel-id", "", "SMS channel ID (or set BIRD_CHANNEL_ID)")
	cmd.Flags().StringVar(&since, "since", "5m", "Show messages newer than this (e.g. 5m, 1h, 24h)")
	cmd.Flags().IntVar(&limit, "limit", 100, "Max messages to fetch from the API")
	return cmd
}

func parseMessagesEnvelope(raw json.RawMessage) []map[string]any {
	if len(raw) == 0 {
		return nil
	}
	var arr []map[string]any
	if err := json.Unmarshal(raw, &arr); err == nil {
		return arr
	}
	var wrapped struct {
		Results []map[string]any `json:"results"`
		Data    []map[string]any `json:"data"`
		Items   []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil
	}
	switch {
	case len(wrapped.Results) > 0:
		return wrapped.Results
	case len(wrapped.Data) > 0:
		return wrapped.Data
	case len(wrapped.Items) > 0:
		return wrapped.Items
	}
	return nil
}
