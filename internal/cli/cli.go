package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"kaizen/internal/config"
	"kaizen/internal/improvement"
	"kaizen/internal/store"
)

const defaultLimit = 20

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return errors.New("a command is required")
	}

	var err error
	switch args[0] {
	case "capture":
		err = runCapture(ctx, args[1:], stdout, stderr)
	case "list":
		err = runList(ctx, args[1:], stdout, stderr)
	case "search":
		err = runSearch(ctx, args[1:], stdout, stderr)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func runCapture(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("capture", flag.ContinueOnError)
	flags.SetOutput(stderr)
	observation := flags.String("observation", "", "what happened")
	desired := flags.String("desired", "", "what should happen instead")
	contextText := flags.String("context", "", "additional context")
	project := flags.String("project", "", "source project (defaults to current directory)")
	agent := flags.String("agent", "", "agent involved")
	session := flags.String("session", "", "source session")
	tags := flags.String("tags", "", "comma-separated tags")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("capture does not accept positional arguments")
	}

	*observation = strings.TrimSpace(*observation)
	*desired = strings.TrimSpace(*desired)
	if *observation == "" {
		return errors.New("--observation is required")
	}
	if *desired == "" {
		return errors.New("--desired is required")
	}
	if strings.TrimSpace(*project) == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("resolve current project: %w", err)
		}
		*project, err = filepath.Abs(cwd)
		if err != nil {
			return fmt.Errorf("resolve current project: %w", err)
		}
	}

	item := improvement.Improvement{
		Observation: *observation,
		Desired:     *desired,
		Context:     strings.TrimSpace(*contextText),
		Project:     strings.TrimSpace(*project),
		Agent:       strings.TrimSpace(*agent),
		Session:     strings.TrimSpace(*session),
		Tags:        parseTags(*tags),
	}

	db, err := openStore(ctx)
	if err != nil {
		return err
	}
	defer db.Close()

	item, err = db.Capture(ctx, item)
	if err != nil {
		return err
	}
	if *jsonOutput {
		return writeJSON(stdout, item)
	}
	_, err = fmt.Fprintf(stdout, "Captured improvement #%d\n", item.ID)
	return err
}

func runList(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	flags.SetOutput(stderr)
	status := flags.String("status", improvement.StatusPending, "status to show, or all")
	project := flags.String("project", "", "source project")
	limit := flags.Int("limit", defaultLimit, "maximum results")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("list does not accept positional arguments")
	}

	filter, err := makeFilter(*status, *project, *limit)
	if err != nil {
		return err
	}
	db, err := openStore(ctx)
	if err != nil {
		return err
	}
	defer db.Close()

	items, err := db.List(ctx, filter)
	if err != nil {
		return err
	}
	return writeItems(stdout, items, *jsonOutput)
}

func runSearch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("search", flag.ContinueOnError)
	flags.SetOutput(stderr)
	status := flags.String("status", "all", "status to show, or all")
	project := flags.String("project", "", "source project")
	limit := flags.Int("limit", defaultLimit, "maximum results")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || strings.TrimSpace(flags.Arg(0)) == "" {
		return errors.New("search requires exactly one non-empty query")
	}

	filter, err := makeFilter(*status, *project, *limit)
	if err != nil {
		return err
	}
	db, err := openStore(ctx)
	if err != nil {
		return err
	}
	defer db.Close()

	items, err := db.Search(ctx, flags.Arg(0), filter)
	if err != nil {
		return err
	}
	return writeItems(stdout, items, *jsonOutput)
}

func openStore(ctx context.Context) (*store.Store, error) {
	path, err := config.DatabasePath()
	if err != nil {
		return nil, err
	}
	return store.Open(ctx, path)
}

func makeFilter(status, project string, limit int) (store.Filter, error) {
	if limit < 1 {
		return store.Filter{}, errors.New("--limit must be greater than zero")
	}
	status = strings.TrimSpace(status)
	if status == "all" {
		status = ""
	} else if !improvement.ValidStatus(status) {
		return store.Filter{}, fmt.Errorf("unknown status %q", status)
	}
	return store.Filter{Status: status, Project: strings.TrimSpace(project), Limit: limit}, nil
}

func parseTags(value string) []string {
	seen := make(map[string]struct{})
	for _, tag := range strings.Split(value, ",") {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag != "" {
			seen[tag] = struct{}{}
		}
	}
	tags := make([]string, 0, len(seen))
	for tag := range seen {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	return tags
}

func writeItems(output io.Writer, items []improvement.Improvement, asJSON bool) error {
	if asJSON {
		return writeJSON(output, struct {
			Improvements []improvement.Improvement `json:"improvements"`
		}{Improvements: items})
	}
	if len(items) == 0 {
		_, err := fmt.Fprintln(output, "No improvements found.")
		return err
	}

	table := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "ID\tSTATUS\tCREATED\tPROJECT\tOBSERVATION\tDESIRED")
	for _, item := range items {
		fmt.Fprintf(table, "%d\t%s\t%s\t%s\t%s\t%s\n",
			item.ID,
			item.Status,
			item.CreatedAt.Local().Format("2006-01-02 15:04"),
			compact(item.Project),
			compact(item.Observation),
			compact(item.Desired),
		)
	}
	return table.Flush()
}

func writeJSON(output io.Writer, value any) error {
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func compact(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func printUsage(output io.Writer) {
	fmt.Fprintln(output, "Usage: kaizen <capture|list|search> [options]")
}
