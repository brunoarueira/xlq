// Package cli wires xlq's command-line surface.
package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/brunoarueira/xlq/internal/input"
	"github.com/brunoarueira/xlq/internal/version"
)

// defaultReadTimeout is generous on purpose: its job is catching a
// genuine hang (an infinite loop, an adversarial file), not rushing a
// legitimately large one.
const defaultReadTimeout = 2 * time.Minute

// defaultMaxFileSize bounds how large a file any reader will attempt,
// and (for xlsx specifically) how large excelize will let a workbook
// decompress to in memory (docs/adr/0031-memory-ceiling-for-untrusted-files.md).
// 256 MiB matches internal/ods's own existing, independently-chosen
// maxContentXMLSize, for one consistent "this is clearly not a
// legitimate v1-sized file" ceiling across every format rather than a
// different magic number per reader.
const defaultMaxFileSize = 256 << 20

// docsURL is the base of the published docs site. --help links to it
// exactly once, in a footer (docs/adr/0051-concise-help-output.md):
// flag descriptions and the long description stay plain text, and the
// reference page carries the detail and the links to each ADR.
const docsURL = "https://brunoarueira.github.io/xlq/"

// helpFooter is appended to the help template, so it shows under
// every command's --help (subcommands inherit the template) but not
// under the usage text printed for an error. The man page pointer is
// there because the Homebrew cask installs the man pages
// (docs/adr/0052-homebrew-cask-installs-man-pages-and-completions.md,
// verified on v0.7.0). It says where the page comes from, since a
// `go install` build has none and `man xlq` would find nothing.
const helpFooter = "\nDocs: " + docsURL + "reference.html\n" +
	"Manual: man xlq (installed by Homebrew; release archives: see Docs)\n"

// NewRootCommand builds the xlq root command and its subcommands.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "xlq <filter> <file>...",
		Short: "xlq is a command-line spreadsheet processor",
		Long: "xlq queries spreadsheet files (xlsx, csv, tsv, ods) with jq-style\n" +
			"filters and prints the result as JSON.",
		Example: "  xlq sheets report.xlsx                         # list sheet names\n" +
			"  xlq '.Sheet1.A1' report.xlsx                   # read one cell\n" +
			"  xlq --table '.Sheet1' report.xlsx              # print a sheet as a table\n" +
			"  xlq --csv '.Sheet1 | records' report.xlsx      # export rows as CSV with a header\n" +
			"  xlq --input-format csv '.Sheet1' export.txt    # read a csv file with another extension\n" +
			"  xlq --delimiter ';' '.Sheet1' report.csv       # read a semicolon-separated file\n" +
			"  xlq '.Sheet1.A1' old.xlsx new.xlsx             # same filter over several files\n" +
			`  xlq -i '.Sheet1.A1 = "done"' report.xlsx       # edit a cell in place (xlsx only)` + "\n" +
			"  xlq --config ~/xlq.yaml '.Sheet1' report.xlsx  # use another config file",
		Version: version.Version,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MinimumNArgs(2)(cmd, args); err != nil {
				return fmt.Errorf("%w\n\nRun 'xlq --help' for usage", err)
			}
			return nil
		},
		SilenceUsage:      true,
		SilenceErrors:     true,
		PersistentPreRunE: mergeConfigDefaults,
		RunE: func(cmd *cobra.Command, args []string) error {
			compactData, _ := cmd.Flags().GetBool("compact")
			compactJSON, _ := cmd.Flags().GetBool("compact-output")
			rawOutput, _ := cmd.Flags().GetBool("raw-output")
			table, _ := cmd.Flags().GetBool("table")
			csvOut, _ := cmd.Flags().GetBool("csv")
			tsvOut, _ := cmd.Flags().GetBool("tsv")
			ndjsonOut, _ := cmd.Flags().GetBool("ndjson")
			inPlace, _ := cmd.Flags().GetBool("in-place")
			format, err := inputFormat(cmd)
			if err != nil {
				return err
			}
			delim, err := inputDelimiter(cmd)
			if err != nil {
				return err
			}
			timeout := readTimeout(cmd)
			maxSize := maxFileSize(cmd)
			if inPlace {
				if compactData || compactJSON || rawOutput || table || csvOut || tsvOut || ndjsonOut {
					return fmt.Errorf("--in-place cannot be combined with --compact/--compact-output/--raw-output/--table/--csv/--tsv/--ndjson - an in-place edit prints nothing")
				}
				if len(args) != 2 {
					return fmt.Errorf("--in-place requires exactly one file, got %d", len(args)-1)
				}
				return runInPlace(args[0], args[1], format, delim, timeout, maxSize)
			}
			return runFilter(cmd, args[0], args[1:], format, delim, timeout, maxSize, outputOptions{
				compactData: compactData,
				compactJSON: compactJSON,
				rawOutput:   rawOutput,
				table:       table,
				csv:         csvOut,
				tsv:         tsvOut,
				ndjson:      ndjsonOut,
			})
		},
	}
	root.Flags().Bool("compact", false, "drop empty rows and columns from the result")
	root.Flags().BoolP("compact-output", "c", false, "print JSON on one line")
	root.Flags().BoolP("raw-output", "r", false, "print a string result without quotes")
	root.Flags().Bool("table", false, "print an aligned table instead of JSON")
	root.Flags().Bool("csv", false, "print comma-separated values instead of JSON")
	root.Flags().Bool("tsv", false, "print tab-separated values instead of JSON")
	root.Flags().Bool("ndjson", false, "print one JSON value per line instead of JSON")
	root.Flags().BoolP("in-place", "i", false, "edit the .xlsx file in place; <filter> must be an assignment")
	root.PersistentFlags().String("input-format", "", "xlsx, csv, tsv, or ods (default: from the file extension)")
	root.PersistentFlags().String("delimiter", "", "one-character csv/tsv input separator (default: comma or tab)")
	root.PersistentFlags().Duration("timeout", defaultReadTimeout, "time limit per file; 0 disables it")
	root.PersistentFlags().Int64("max-size", defaultMaxFileSize, "max file size in bytes; 0 disables it")
	root.PersistentFlags().String("config", "", "config file path (default: <user config dir>/xlq/config.yaml)")
	root.SetHelpTemplate(root.HelpTemplate() + helpFooter)
	root.SetVersionTemplate("xlq {{.Version}}\n")
	root.AddCommand(newSheetsCommand())
	return root
}

// Execute runs the root command against os.Args.
func Execute() error {
	return NewRootCommand().Execute()
}

// inputFormat reads cmd's --input-format flag (inherited from the
// root command's PersistentFlags by every subcommand) and validates
// it, if set. An unset flag resolves to input.Format("") - input.Read
// and input.SheetNames both treat that as "detect from the file
// extension instead."
func inputFormat(cmd *cobra.Command) (input.Format, error) {
	s, _ := cmd.Flags().GetString("input-format")
	if s == "" {
		return "", nil
	}
	return input.ParseFormat(s)
}

// inputDelimiter reads cmd's --delimiter flag (inherited from the root
// command's PersistentFlags, same as --input-format) and validates it
// decodes to exactly one rune, if set. An unset flag resolves to
// rune(0) - input.Read and input.SheetNames both treat that as "use
// the resolved format's own default delimiter," and reject a non-zero
// one for a format that has no delimiter concept at all.
//
// Whether the flag was set is read from Changed, not from comparing
// its value to "" - --delimiter "" is a flag the user did set, just to
// an empty string, and that's exactly zero characters, not the "I
// didn't pass this" case; it must fail the one-character check below
// like any other wrong-length value, not silently fall back to the
// format's default.
func inputDelimiter(cmd *cobra.Command) (rune, error) {
	if !cmd.Flags().Changed("delimiter") {
		return 0, nil
	}
	s, _ := cmd.Flags().GetString("delimiter")
	runes := []rune(s)
	if len(runes) != 1 {
		return 0, fmt.Errorf("--delimiter must be exactly one character, got %q", s)
	}
	return runes[0], nil
}

// readTimeout reads cmd's --timeout flag (inherited from the root
// command's PersistentFlags, same as --input-format/--delimiter). A
// negative value (not just 0) also disables it, same as withRecovery's
// own convention - Cobra's Duration type parses "-1s" fine, and
// rejecting it here would just be one more way to say "no timeout"
// that this already handles correctly by accident otherwise.
func readTimeout(cmd *cobra.Command) time.Duration {
	d, _ := cmd.Flags().GetDuration("timeout")
	return d
}

// maxFileSize reads cmd's --max-size flag (inherited from the root
// command's PersistentFlags, same as --timeout). A negative value also
// disables it, same convention as readTimeout.
func maxFileSize(cmd *cobra.Command) int64 {
	n, _ := cmd.Flags().GetInt64("max-size")
	return n
}
