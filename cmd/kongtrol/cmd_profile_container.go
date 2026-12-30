package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vpn-kongtrol/kongtrol/internal/config"
	"github.com/vpn-kongtrol/kongtrol/internal/configedit"
	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

var (
	profileImportList   bool
	profileImportSearch string
	profileImportSelect []string
)

func runContainerImport(ctx context.Context, file string) error {
	container, err := profileimport.OpenPath(file)
	if err != nil {
		return localizeConfigErr(err)
	}
	candidates := container.Search(profileImportSearch)
	if profileImportList {
		if outputJSON {
			return emitJSON(map[string]any{"candidates": candidates, "note": container.Note()})
		}
		for _, row := range candidateRows(candidates) {
			fmt.Println(row)
		}
		fmt.Println(tuiInfo(ct("cli.profile.import.container.next")))
		return nil
	}
	ids := append([]string(nil), profileImportSelect...)
	if len(ids) == 0 && len(candidates) == 1 && profileImportSearch != "" {
		ids = []string{candidates[0].ID}
	}
	// One configuration is imported on its own; several (or none left after
	// a search) are never chosen for the user (ADR-0150).
	if len(ids) == 0 && len(candidates) != 1 {
		return chooseCandidates(file, candidates)
	}
	if profileImportName != "" && len(ids) > 1 {
		return fmt.Errorf("%s", ct("cli.profile.import.container.one_name"))
	}
	names := map[string]string{}
	if profileImportName != "" && len(ids) == 1 {
		for _, candidate := range container.Candidates() {
			if candidate.ID == ids[0] || candidate.Path == ids[0] {
				names[candidate.ID] = profileImportName
			}
		}
	}
	dir, err := profileimport.DefaultDir()
	if err != nil {
		return err
	}
	if profileImportCheck {
		items, err := profileimport.CheckBatch(ctx, dir, container, ids, names)
		if err != nil {
			return localizeConfigErr(err)
		}
		printBatch(items, true)
		if outputJSON {
			return emitJSON(map[string]any{"status": "checked", "results": items, "note": container.Note()})
		}
		return batchError(items)
	}
	items, err := profileimport.ImportBatch(ctx, dir, container, ids, names, profileImportOverwrite)
	if err != nil && !errors.Is(err, profileimport.ErrBatchValidation) {
		return localizeConfigErr(err)
	}
	printBatch(items, false)
	if outputJSON {
		if err := emitJSON(map[string]any{"status": "imported", "results": items, "note": container.Note()}); err != nil {
			return err
		}
	}
	if err := batchError(items); err != nil {
		return err
	}
	if profileImportCreate {
		return createImportedProfiles(items)
	}
	return nil
}

// candidateRows is one line per configuration: its path in the container,
// the name it would get, its type and its size (the same rows as --list).
func candidateRows(candidates []profileimport.Candidate) []string {
	rows := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		rows = append(rows, fmt.Sprintf("%s\t%s\t%s\t%d", candidate.Path, candidate.Name, candidate.Type, candidate.Size))
	}
	return rows
}

// chooseShown is how many configurations the "say which ones" error lists.
const chooseShown = 20

// chooseCandidates answers an import that does not say which configurations
// to take: none is left after --search, or there are several and no
// --select. The rows are the first ones of --list, so the user can pick.
func chooseCandidates(file string, candidates []profileimport.Candidate) error {
	if len(candidates) == 0 {
		return fmt.Errorf("%s", cf("cli.profile.import.container.no_match", file, profileImportSearch))
	}
	text := cf("cli.profile.import.container.choose", file, len(candidates))
	if outputJSON || outputQuiet {
		return errors.New(text)
	}
	rows := candidateRows(candidates)
	if len(rows) > chooseShown {
		rows = append(rows[:chooseShown:chooseShown], cf("cli.profile.import.container.more", len(rows)-chooseShown))
	}
	return errors.New(text + "\n    " + strings.Join(rows, "\n    "))
}

func printBatch(items []profileimport.BatchItem, check bool) {
	if outputJSON || outputQuiet {
		return
	}
	for _, item := range items {
		if item.OK {
			if check {
				fmt.Println(tuiOK(cf("cli.profile.import.check.ok", item.File, item.Type)))
			} else {
				fmt.Println(tuiOK(cf("cli.profile.import.done", item.StoredPath)))
			}
		} else {
			fmt.Println(tuiWarn(fmt.Sprintf("%s: %s", item.Path, localizeConfigErr(item.Err))))
		}
	}
}

func batchError(items []profileimport.BatchItem) error {
	for _, item := range items {
		if !item.OK {
			return fmt.Errorf("%s", ct("cli.profile.import.container.partial"))
		}
	}
	return nil
}

func createImportedProfiles(items []profileimport.BatchItem) error {
	if err := loadConfig(); err != nil {
		return err
	}
	for _, item := range items {
		if _, exists := cfg.VPNs[item.Name]; exists {
			return localizeConfigErr(&config.ValidationError{Key: configedit.ErrKeyVPNExists, Args: []any{item.Name}})
		}
	}
	for _, item := range items {
		profile := configedit.VPNProfile{Name: strPtr(item.Name), Type: strPtr(item.Type), ConfigFile: strPtr(item.StoredPath)}
		if err := createProfile(profile, profileImportYes); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	profileImportCmd.Flags().BoolVar(&profileImportList, "list", false, ct("cli.profile.import.flag.list"))
	profileImportCmd.Flags().StringVar(&profileImportSearch, "search", "", ct("cli.profile.import.flag.search"))
	profileImportCmd.Flags().StringArrayVar(&profileImportSelect, "select", nil, ct("cli.profile.import.flag.select"))
}

func containerFlagError(cmd *cobra.Command) error {
	if cmd.Flags().Changed("list") || cmd.Flags().Changed("search") || cmd.Flags().Changed("select") {
		return fmt.Errorf("%s", strings.TrimSpace(ct("cli.profile.import.container.flags")))
	}
	return nil
}
