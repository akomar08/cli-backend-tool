# launcher

A tiny Go CLI where each option runs a different program. Standard library only.

## Build

    go build -o launcher .

## Use

    ./launcher                   # interactive menu (pick by number or name)
    ./launcher list              # show all options
    ./launcher files             # run an option directly
    ./launcher run git log -3    # extra args are appended to the option's args

The launcher exits with the child program's exit code (127 if the program isn't installed).

## Built-in options

| Name  | Runs        |
|-------|-------------|
| files | `ls -la`    |
| disk  | `df -h`     |
| procs | `top`       |
| git   | `git status -sb` |
| edit  | `$EDITOR` (falls back to `vi`) |
| date  | `date`      |

## Adding your own

Edit `defaultOptions()` in `main.go`, or supply a JSON file, no rebuild needed:

    ./launcher -config options.example.json list
    # or: export LAUNCHER_CONFIG=~/.launcher.json

Entries in the file add new options, or replace a built-in with the same `name`.
See `options.example.json`.