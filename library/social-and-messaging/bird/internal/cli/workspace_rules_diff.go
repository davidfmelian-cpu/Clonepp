// Copyright 2026 cleverai-zh. Licensed under Apache-2.0. See LICENSE.
package cli

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/mvanhorn/printing-press-library/library/social-and-messaging/bird/internal/cliutil"
	"github.com/spf13/cobra"
)

type ruleKey struct {
	Kind  string
	Key   string
	Value string
}

type ruleDiff struct {
	Add    []ruleKey `json:"add"`
	Remove []ruleKey `json:"remove"`
}

type ruleDiffReport struct {
	Local    int      `json:"local"`
	Remote   int      `json:"remote"`
	ToAdd    int      `json:"toAdd"`
	ToRemove int      `json:"toRemove"`
	DryRun   bool     `json:"dryRun"`
	Diff     ruleDiff `json:"diff"`
}

func newWorkspaceRulesDiffCmd(flags *rootFlags) *cobra.Command {
	var apply bool
	cmd := &cobra.Command{
		Use:   "diff <local.csv>",
		Short: "Diff a local CSV against current allow/block rules; print the plan, optionally apply.",
		Long: `Reads <local.csv> with header columns kind, identifierKey, identifierValue.
Calls the workspace allow/block list, computes set difference, and prints a
plan-and-apply report. Pass --apply to call the bulk-add endpoint for the
adds (removes are not currently bulk-deletable through Bird's API and are
returned as a manual TODO list).

Verify mode (PRINTING_PRESS_VERIFY=1) always short-circuits to dry behavior.`,
		Example: `  bird-pp-cli workspace rules diff blocklist.csv --json
  bird-pp-cli workspace rules diff blocklist.csv --apply --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			localPath := args[0]
			if dryRunOK(flags) {
				return nil
			}
			localRules, err := readRulesCSV(localPath)
			if err != nil {
				return err
			}
			report := ruleDiffReport{
				Local:  len(localRules),
				DryRun: !apply || cliutil.IsVerifyEnv(),
			}
			if cliutil.IsVerifyEnv() {
				report.Diff.Add = localRules
				report.ToAdd = len(localRules)
				return printJSONFiltered(cmd.OutOrStdout(), report, flags)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/conversation-settings/allow-block-rules", map[string]string{"limit": "100"})
			if err != nil {
				return classifyAPIError(err, flags)
			}
			remote := parseMessagesEnvelope(data)
			remoteSet := make(map[ruleKey]struct{}, len(remote))
			for _, m := range remote {
				rk := ruleKey{
					Kind:  asString(m, "kind"),
					Key:   asString(m, "identifierKey"),
					Value: asString(m, "identifierValue"),
				}
				remoteSet[rk] = struct{}{}
			}
			report.Remote = len(remoteSet)
			localSet := make(map[ruleKey]struct{}, len(localRules))
			for _, rk := range localRules {
				localSet[rk] = struct{}{}
				if _, ok := remoteSet[rk]; !ok {
					report.Diff.Add = append(report.Diff.Add, rk)
				}
			}
			for rk := range remoteSet {
				if _, ok := localSet[rk]; !ok {
					report.Diff.Remove = append(report.Diff.Remove, rk)
				}
			}
			report.ToAdd = len(report.Diff.Add)
			report.ToRemove = len(report.Diff.Remove)
			if !report.DryRun && len(report.Diff.Add) > 0 {
				rules := make([]map[string]string, 0, len(report.Diff.Add))
				for _, rk := range report.Diff.Add {
					rules = append(rules, map[string]string{
						"kind":            rk.Kind,
						"identifierKey":   rk.Key,
						"identifierValue": rk.Value,
					})
				}
				body := map[string]any{"rules": rules}
				if _, _, err := c.Post("/conversation-settings/allow-block-rules/bulk", body); err != nil {
					return classifyAPIError(err, flags)
				}
			}
			return printJSONFiltered(cmd.OutOrStdout(), report, flags)
		},
	}
	cmd.Flags().BoolVar(&apply, "apply", false, "Actually apply the adds via bulk-add (default is dry-run)")
	return cmd
}

func readRulesCSV(path string) ([]ruleKey, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("reading CSV header: %w", err)
	}
	col := func(name string) int {
		for i, h := range header {
			if strings.EqualFold(strings.TrimSpace(h), name) {
				return i
			}
		}
		return -1
	}
	kindIdx := col("kind")
	keyIdx := col("identifierKey")
	if keyIdx < 0 {
		keyIdx = col("key")
	}
	valIdx := col("identifierValue")
	if valIdx < 0 {
		valIdx = col("value")
	}
	if kindIdx < 0 || keyIdx < 0 || valIdx < 0 {
		return nil, fmt.Errorf("CSV header must include kind, identifierKey (or key), identifierValue (or value)")
	}
	rules := make([]ruleKey, 0, 32)
	for {
		rec, err := r.Read()
		if err != nil {
			break
		}
		if len(rec) <= valIdx {
			continue
		}
		rules = append(rules, ruleKey{
			Kind:  strings.ToLower(strings.TrimSpace(rec[kindIdx])),
			Key:   strings.TrimSpace(rec[keyIdx]),
			Value: strings.TrimSpace(rec[valIdx]),
		})
	}
	return rules, nil
}

func asString(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}
