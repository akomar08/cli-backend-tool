// launcher: a small CLI where each option runs a different program.
//
// Options are read from options.json (no options are built in).
//
// Usage:
//
//	launcher                    interactive menu
//	launcher list               show all options
//	launcher run <name> [args]  run one option (extra args are appended)
//	launcher <name> [args]      shortcut for "run"
//
// The options file is looked up in this order:
//  1. the -config flag
//  2. the LAUNCHER_CONFIG environment variable
//  3. ./options.json
//  4. options.json next to the launcher executable
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const configFile = "../config/options.json"

// Option is one menu entry: a name, a description, and the program to run.
type Option struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Program     string   `json:"program"`
	Args        []string `json:"args"`
}

// findConfig returns the path of the options file to use.
func findConfig(flagPath string) (string, error) {
	if flagPath != "" {
		return flagPath, nil
	}
	if env := os.Getenv("LAUNCHER_CONFIG"); env != "" {
		return env, nil
	}
	candidates := []string{configFile}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), configFile))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("could not find %s (looked in the current directory and next to the executable); use -config or LAUNCHER_CONFIG", configFile)
}

// loadOptions reads and validates the options file.
func loadOptions(path string) ([]Option, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var opts []Option
	if err := json.Unmarshal(data, &opts); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if len(opts) == 0 {
		return nil, fmt.Errorf("%s: no options defined", path)
	}
	seen := map[string]bool{}
	for i, o := range opts {
		if o.Name == "" || o.Program == "" {
			return nil, fmt.Errorf("%s: option #%d needs a name and a program", path, i+1)
		}
		if seen[o.Name] {
			return nil, fmt.Errorf("%s: duplicate option name %q", path, o.Name)
		}
		seen[o.Name] = true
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

Options come from options.json (current directory, or next to the executable).
`)
}

func main() {
	configPath := flag.String("config", "", "path to the options JSON file (default: ./options.json, or $LAUNCHER_CONFIG)")
	flag.Usage = usage
	flag.Parse()

	path, err := findConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: %v\n", err)
		os.Exit(2)
	}
	opts, err := loadOptions(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: %v\n", err)
		os.Exit(2)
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
