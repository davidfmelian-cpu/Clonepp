// Copyright 2026 cleverai-zh. Licensed under Apache-2.0. See LICENSE.
package cli

import (
	"fmt"
	"time"

	"github.com/mvanhorn/printing-press-library/library/social-and-messaging/bird/internal/store"
	"github.com/spf13/cobra"
)

type staleRow struct {
	ID                    string `json:"id"`
	Name                  string `json:"name,omitempty"`
	Status                string `json:"status,omitempty"`
	UpdatedAt             string `json:"updatedAt,omitempty"`
	LastReceivedMessageAt string `json:"lastReceivedMessageAt,omitempty"`
}

func newConversationsStaleCmd(flags *rootFlags) *cobra.Command {
	var (
		dbPath     string
		olderThan  string
		statusFlag string
	)
	cmd := &cobra.Command{
		Use:   "stale",
		Short: "Find active conversations with no message activity in N days.",
		Long: `Reads the local conversations table and returns rows whose updated_at
(or last_received_message_at if set) is older than --older-than (default 14d).
Filter by status with --status active|snoozed|closed (default active).

Local-only — no API calls. Run 'bird-pp-cli sync' first to populate.`,
		Example:     "  bird-pp-cli conversations stale --older-than 14d --status active --json\n  bird-pp-cli conversations stale --older-than 30d --json",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			d, err := parseDayDuration(olderThan)
			if err != nil {
				return fmt.Errorf("parsing --older-than %q: %w", olderThan, err)
			}
			cutoff := time.Now().Add(-d)
			if dbPath == "" {
				dbPath = defaultDBPath("bird-pp-cli")
			}
			db, err := store.OpenWithContext(cmd.Context(), dbPath)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer db.Close()

			q := `SELECT id, name, status, updated_at, last_received_message_at FROM conversations`
			pieces := []any{}
			if statusFlag != "" {
				q += ` WHERE status = ?`
				pieces = append(pieces, statusFlag)
			}
			rows, err := db.DB().Query(q, pieces...)
			if err != nil {
				return fmt.Errorf("query conversations: %w", err)
			}
			defer rows.Close()
			out := make([]staleRow, 0, 16)
			for rows.Next() {
				var r staleRow
				if err := rows.Scan(&r.ID, &r.Name, &r.Status, &r.UpdatedAt, &r.LastReceivedMessageAt); err != nil {
					return err
				}
				lastActivity := pickTime(r.LastReceivedMessageAt, r.UpdatedAt)
				if lastActivity.IsZero() || lastActivity.Before(cutoff) {
					out = append(out, r)
				}
			}
			return printJSONFiltered(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "", "Database path")
	cmd.Flags().StringVar(&olderThan, "older-than", "14d", "Treat conversations as stale if last activity is older than this (e.g. 7d, 14d, 30d)")
	cmd.Flags().StringVar(&statusFlag, "status", "active", "Filter by status (active, snoozed, closed; empty for all)")
	return cmd
}
