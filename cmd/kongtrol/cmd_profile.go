package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vpn-kongtrol/kongtrol/internal/config"
	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// ── profile ───────────────────────────────────────────────────────────────────

var profileCmd = &cobra.Command{
	Use: "profile",
}

var (
	profileImportName      string
	profileImportOverwrite bool
	// profileImportExtra: certificates and keys given after the file
	// (ADR-0105).
	profileImportExtra []string
	// profileImportCheck: --check runs the whole import and saves nothing
	// (the panel's automatic check, ADR-0118).
	profileImportCheck  bool
	profileImportCamera bool
)

// profile import: the CLI side of the dashboard's "Importar archivo"
// (POST /api/v1/vpns/import). Same checks and storage
// (internal/profileimport): the file is validated like the privileged
// helper does and stored 0600 in ~/.kongtrol/configs/. It needs no
// kongtrol.yaml and no running daemon. A provider ZIP, a .tblk and a .visc
// (cmd_profile_container.go) and a WireGuard QR image (cmd_profile_qr.go)
// end in the same checks and the same folder.
var profileImportCmd = &cobra.Command{
	Use: "import <file> [certificates...]",
	Args: func(cmd *cobra.Command, args []string) error {
		if profileImportCamera {
			return cobra.NoArgs(cmd, args)
		}
		return cobra.RangeArgs(1, 1+profileimport.MaxExtraFiles)(cmd, args)
	},
	Annotations: map[string]string{annotationPrefsOnly: "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if profileImportCamera {
			return openCameraImport()
		}
		profileImportExtra = args[1:]
		if profileimport.IsContainerPath(args[0]) {
			return runContainerImport(cmd.Context(), args[0])
		}
		if err := containerFlagError(cmd); err != nil {
			return err
		}
		if profileImportCheck {
			// --check wins over --create and --overwrite: nothing is written.
			return checkProfileImport(args[0], profileImportName)
		}
		if profileImportCreate {
			return importAndCreate(args[0], profileImportName, profileImportOverwrite)
		}
		res, err := runProfileImport(args[0], profileImportName, profileImportOverwrite)
		if err != nil {
			return err
		}
		if outputJSON {
			return emitJSON(res)
		}
		key := "cli.profile.import.done"
		if res.Overwritten {
			key = "cli.profile.import.replaced"
		}
		fmt.Println(tuiOK(cf(key, res.Path)))
		printIncluded(res)
		fmt.Println(tuiInfo(cf("cli.profile.import.next", res.Type, res.Path)))
		printImportHint(res)
		return nil
	},
}

// runProfileImport reads file and imports it under name (default: the
// file name without its extension); the type comes from the extension and,
// for a .conf, from its content (OpenVPN GUI's .conf files, ADR-0080).
// A QR image is decoded here and imports the configuration it carries
// (ADR-0153). A file only root can read (e.g. /etc/wireguard/wg0.conf) is
// read with one permission prompt after asking (importRootOnly, ADR-0058).
func runProfileImport(file, name string, overwrite bool) (profileimport.Result, error) {
	if profileimport.IsQRImagePath(file) {
		return runQRImageImport(file, name, overwrite)
	}
	typ := profileimport.TypeForFile(file)
	if typ == "" {
		return profileimport.Result{}, fmt.Errorf("%s", cf("cli.profile.import.ext", filepath.Base(file)))
	}
	fi, err := os.Stat(file)
	if err != nil && config.IsPermission(err) {
		return importRootOnlyOrCheck(absPath(file), name, overwrite)
	}
	if err != nil || !fi.Mode().IsRegular() {
		return profileimport.Result{}, fmt.Errorf("%s", cf("cli.profile.import.read", file))
	}
	if fi.Size() > profileimport.MaxSize {
		return profileimport.Result{}, localizeConfigErr(profileimport.TooBig())
	}
	content, err := os.ReadFile(file)
	if err != nil && config.IsPermission(err) {
		return importRootOnlyOrCheck(absPath(file), name, overwrite)
	}
	if err != nil {
		return profileimport.Result{}, fmt.Errorf("%s", cf("cli.profile.import.read", file))
	}
	refs, err := importRefs(file, profileImportExtra)
	if err != nil {
		return profileimport.Result{}, err
	}
	return storeImport(file, name, profileimport.TypeForContent(file, content), content, overwrite, refs)
}

// importRootOnlyOrCheck: a root-only file is read with one permission
// prompt (importRootOnly), except for --check, which never asks: it says
// what to do instead (ADR-0118).
func importRootOnlyOrCheck(path, name string, overwrite bool) (profileimport.Result, error) {
	if profileImportCheck {
		return profileimport.Result{}, localizeConfigErr(&config.ValidationError{Key: config.ErrKeyFileRootOnly, Args: []any{path}})
	}
	return importRootOnly(path, name, overwrite, profileImportYes)
}

// checkProfileImport is `profile import --check`: the same reads and
// refusals as the import, nothing written, and what the import would do
// (ADR-0118).
func checkProfileImport(file, name string) error {
	res, err := runProfileImport(file, name, false)
	if err != nil {
		return err
	}
	if outputJSON {
		return emitJSON(res)
	}
	label := map[string]string{"wireguard": "WireGuard", "openvpn": "OpenVPN"}[res.Type]
	fmt.Println(tuiOK(cf("cli.profile.import.check.ok", res.File, label)))
	if res.FoundIn != "" {
		fmt.Println(tuiInfo(cf("cli.profile.import.check.found", res.FoundIn)))
	}
	if len(res.Included) > 0 {
		fmt.Println(tuiInfo(cf("cli.profile.import.check.included", strings.Join(res.Included, ", "))))
	}
	if res.NeedsCredentials {
		fmt.Println(tuiInfo(ct("cli.profile.import.check.creds")))
	}
	if res.Exists {
		fmt.Println(tuiWarn(cf("cli.profile.import.check.exists", res.File)))
	}
	printImportHint(res)
	fmt.Println(tuiInfo(ct("cli.profile.import.check.next")))
	return nil
}

// absPath is p made absolute (the elevated read takes absolute paths only).
func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// importRefs: the files an .ovpn names are read from its own folder, and
// from the extra files given after it (matched by base name, ADR-0105); an
// absolute path (or a "../" leaving the folder) is read too, with the
// stricter outside checks (ADR-0112). The elevated root-only read passes no
// refs at all.
func importRefs(file string, extra []string) (*profileimport.Refs, error) {
	files := make(map[string][]byte, len(extra))
	for _, p := range extra {
		fi, err := os.Stat(p)
		if err != nil || !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("%s", cf("cli.profile.import.extra_read", p))
		}
		if fi.Size() > profileimport.MaxReferenceSize {
			return nil, localizeConfigErr(&config.ValidationError{Key: profileimport.ErrKeyRefTooBig, Args: []any{filepath.Base(p), profileimport.MaxReferenceSize >> 10}})
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("%s", cf("cli.profile.import.extra_read", p))
		}
		files[filepath.Base(p)] = b
	}
	refs, err := profileimport.NewRefs(filepath.Dir(absPath(file)), files)
	if err != nil {
		return nil, localizeConfigErr(err)
	}
	refs.Disk = true
	return refs, nil
}

// storeImport validates content and stores it in ~/.kongtrol/configs.
func storeImport(file, name, typ string, content []byte, overwrite bool, refs *profileimport.Refs) (profileimport.Result, error) {
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	dir, err := profileimport.DefaultDir()
	if err != nil {
		return profileimport.Result{}, err
	}
	res, err := profileimport.Import(dir, profileimport.Request{Name: name, Type: typ, Content: content, Overwrite: overwrite, Refs: refs, Check: profileImportCheck})
	if errors.Is(err, profileimport.ErrStore) {
		return res, fmt.Errorf("%s\n    %s", cf("cli.profile.import.store", dir), err)
	}
	var miss *profileimport.MissingFilesError
	if errors.As(err, &miss) {
		// The panel's "Agregar" is the extra arguments here.
		return res, fmt.Errorf("%s\n    %s", localizeConfigErr(err), cf("cli.profile.import.missing_hint", file, strings.Join(miss.Names, " ")))
	}
	return res, localizeConfigErr(err)
}

// printIncluded says which referenced files went inside the stored profile.
func printIncluded(res profileimport.Result) {
	if len(res.Included) > 0 {
		fmt.Println(tuiInfo(cf("cli.profile.import.included", strings.Join(res.Included, ", "))))
	}
}

func init() {
	profileImportCmd.Flags().StringVar(&profileImportName, "name", "", ct("cli.profile.import.flag.name"))
	profileImportCmd.Flags().BoolVar(&profileImportOverwrite, "overwrite", false, ct("cli.profile.import.flag.overwrite"))
	profileImportCmd.Flags().BoolVar(&profileImportCheck, "check", false, ct("cli.profile.import.flag.check"))
	profileImportCmd.Flags().BoolVar(&profileImportCamera, "camera", false, ct("cli.profile.import.flag.camera"))
	profileCmd.AddCommand(profileImportCmd)
	rootCmd.AddCommand(profileCmd)
}

// printImportHint prints the line for a file from a provider account
// (Proton: do not connect it while Proton's app is connected, ADR-0103).
func printImportHint(res profileimport.Result) {
	if key := profileimport.HintKey(res.Provider); key != "" {
		fmt.Println(tuiWarn(ct(key)))
	}
}
