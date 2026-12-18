// launcher: a small CLI where each option runs a different program.
//
// Usage:
//
//	launcher                    interactive menu
//	launcher list               show all options
//	launcher run <name> [args]  run one option (extra args are appended)
//	launcher <name> [args]      shortcut for "run"
//
// Options are built in, and can be extended or overridden with a JSON file
// (see README.md) passed via -config or the LAUNCHER_CONFIG env var.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

// Option is one menu entry: a name, a description, and the program to run.
type Option struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Program     string   `json:"program"`
	Args        []string `json:"args"`
}

func defaultOptions() []Option {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	return []Option{
		{Name: "files", Description: "List files in the current directory", Program: "ls", Args: []string{"-la"}},
		{Name: "disk", Description: "Show disk usage", Program: "df", Args: []string{"-h"}},
		{Name: "procs", Description: "Interactive process viewer", Program: "top"},
		{Name: "git", Description: "Show git status", Program: "git", Args: []string{"status", "-sb"}},
		{Name: "edit", Description: "Open your $EDITOR", Program: editor},
		{Name: "date", Description: "Print the current date and time", Program: "date"},
	}
}

func loadConfig(path string, opts []Option) ([]Option, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var extra []Option
	if err := json.Unmarshal(data, &extra); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	byName := map[string]int{}
	for i, o := range opts {
		byName[o.Name] = i
	}
	for _, o := range extra {
		if o.Name == "" || o.Program == "" {
			return nil, fmt.Errorf("%s: every option needs a name and a program", path)
		}
		if i, ok := byName[o.Name]; ok {
			opts[i] = o // override a built-in
		} else {
			byName[o.Name] = len(opts)
			opts = append(opts, o)
		}
	}
	return opts, nil
}

// run executes the option's program with the terminal attached and returns
// the program's exit code.
func run(o Option, extra []string) int {
	path, err := exec.LookPath(o.Program)
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: %q is not installed or not on PATH (option %q)\n", o.Program, o.Name)
		return 127
	}
	args := append(append([]string{}, o.Args...), extra...)
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "launcher: %v\n", err)
		return 1
	}
	return 0
}

func find(opts []Option, name string) (Option, bool) {
	for _, o := range opts {
		if o.Name == name {
			return o, true
		}
	}
	return Option{}, false
}

func printList(opts []Option) {
	sorted := append([]Option{}, opts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	for _, o := range sorted {
		cmd := strings.TrimSpace(o.Program + " " + strings.Join(o.Args, " "))
		fmt.Printf("  %-10s %-38s (%s)\n", o.Name, o.Description, cmd)
	}
}

func interactive(opts []Option) int {
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\nWhat would you like to run?")
		for i, o := range opts {
			fmt.Printf("  %d) %-10s %s\n", i+1, o.Name, o.Description)
		}
		fmt.Println("  q) quit")
		fmt.Print("> ")
		line, err := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "q" || line == "quit" || (err != nil && line == "") {
			return 0
		}
		var chosen Option
		if n, convErr := strconv.Atoi(line); convErr == nil && n >= 1 && n <= len(opts) {
			chosen = opts[n-1]
		} else if o, ok := find(opts, line); ok {
			chosen = o
		} else {
			fmt.Println("Not a valid choice.")
			continue
		}
		if code := run(chosen, nil); code != 0 {
			fmt.Printf("(exited with code %d)\n", code)
		}
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `Usage:
  launcher [-config file.json]                 interactive menu
  launcher [-config file.json] list            list options
  launcher [-config file.json] run <name> ...  run an option; extra args are passed through
  launcher [-config file.json] <name> ...      shortcut for run
`)
}

func main() {
	configPath := flag.String("config", os.Getenv("LAUNCHER_CONFIG"), "path to a JSON file with extra/override options")
	flag.Usage = usage
	flag.Parse()

	opts := defaultOptions()
	if *configPath != "" {
		var err error
		if opts, err = loadConfig(*configPath, opts); err != nil {
			fmt.Fprintf(os.Stderr, "launcher: %v\n", err)
			os.Exit(2)
		}
	}

	args := flag.Args()
	if len(args) == 0 {
		os.Exit(interactive(opts))
	}

	switch args[0] {
	case "list", "ls":
		printList(opts)
		return
	case "help":
		usage()
		return
	case "run":
		args = args[1:]
		if len(args) == 0 {
			usage()
			os.Exit(2)
		}
	}

	o, ok := find(opts, args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "launcher: unknown option %q. Available:\n", args[0])
		printList(opts)
		os.Exit(2)
	}
	os.Exit(run(o, args[1:]))
}