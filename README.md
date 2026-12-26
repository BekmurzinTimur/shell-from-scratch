# Shell from scratch in Go

A small Unix shell built as a learning project, using only the Go standard library.

## Features
- Run programs with arguments, found via `PATH`
- Pipes: `ls | grep go | wc -l`
- Redirection: `sort < names.txt > sorted.txt`
- Variables: `NAME=world`, then `echo hello $NAME`
- Built-ins: `cd`, `exit`
- Comments: `date # show the date`
- Scripts: `./myshell script.sh`
- Ctrl-C stops the running command, not the shell

## Run
```sh
go build -o myshell .
./myshell            # interactive
./myshell test.sh    # run a script
```

## Limitations
No quoting, wildcards, or job control. Words and symbols must be separated by spaces.

See [steps.md](steps.md) for how it was built, step by step.