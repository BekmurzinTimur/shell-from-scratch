package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync/atomic"
)

var scanner *bufio.Scanner
var running atomic.Bool

func main() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)
	go func() {
		for range sigs {
			// runs once per Ctrl-C
			fmt.Print("\n")
			if !running.Load() {
				fmt.Print("$ ")
			}
		}
	}()
	args := os.Args
	var input io.Reader = os.Stdin
	showPrompt := true
	if len(args) > 1 {
		filename := args[1]
		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		showPrompt = false
		input = file
	}
	scanner = bufio.NewScanner(input)

	for {
		if showPrompt {
			fmt.Print("$ ")
		}

		if scanner.Scan() {
			text := scanner.Text()
			exit := handleLine(text)
			if exit {
				break
			}
		} else {
			if showPrompt {
				fmt.Println("")
			}
			break
		}
	}
}

func handleLine(text string) bool {
	text, _, _ = strings.Cut(text, "#")
	parts := strings.Fields(text)
	parts = replaceEnvVariable(parts)
	if len(parts) == 0 {
		return false
	}

	command := parts[0]
	key, value, found := strings.Cut(command, "=")
	if command == "exit" {
		return true
	} else if command == "cd" {
		destination := os.Getenv("HOME")
		if len(parts) > 1 {
			destination = parts[1]
		}
		err := os.Chdir(destination)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return false
		}
		return false
	} else if found {
		if key == "" {
			fmt.Fprintln(os.Stderr, "Error: wrong use of assignment")
			return false
		} else {
			os.Setenv(key, value)
			return false
		}
	}

	commands := getCommands(parts)
	var cmds []*exec.Cmd = make([]*exec.Cmd, 0)
	var pipes []*os.File = make([]*os.File, 0)
	for i, command := range commands {
		if len(command) == 0 {
			fmt.Fprintln(os.Stderr, "syntax error near |")
			closeAll(pipes)
			return false
		}
		cmd, file, err := prepare(command)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			closeAll(pipes)
			return false
		}
		pipes = append(pipes, file...)
		if i != 0 {
			r, w, err := os.Pipe()
			if err != nil {
				closeAll(pipes)
				return false
			}
			pipes = append(pipes, r, w)
			cmd.Stdin = r
			cmds[i-1].Stdout = w
		}
		cmds = append(cmds, cmd)
	}

	var started []*exec.Cmd

	running.Store(true)
	for _, cmd := range cmds {
		err := cmd.Start()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		started = append(started, cmd)
	}

	closeAll(pipes)

	for _, cmd := range started {
		err := cmd.Wait()
		if err != nil {
			if err.Error() != "signal: interrupt" {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
	running.Store(false)

	return false

}

func replaceEnvVariable(parts []string) []string {
	var newParts []string = make([]string, len(parts))

	for i, part := range parts {
		if strings.HasPrefix(part, "$") {
			newParts[i] = os.Getenv(part[1:])
		} else {
			newParts[i] = part
		}
	}
	return newParts
}

func getCommands(parts []string) [][]string {

	var commands [][]string = make([][]string, 1)
	var j int = 0
	for i := 0; i < len(parts); i++ {
		if parts[i] == "|" {
			commands = append(commands, make([]string, 0))
			j++
			continue
		} else {
			commands[j] = append(commands[j], parts[i])
		}
	}
	return commands
}

func prepare(parts []string) (*exec.Cmd, []*os.File, error) {
	var cmd *exec.Cmd
	command := parts[0]
	args := parts[1:]
	var filteredArgs []string
	var openedFiles []*os.File
	output := os.Stdout
	input := os.Stdin
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == ">" {
			if i+1 > len(args)-1 {
				return nil, openedFiles, errors.New("Error: filename was not passed")
			}
			filename := args[i+1]
			file, err := os.Create(filename)
			if err != nil {
				return nil, openedFiles, err
			}
			openedFiles = append(openedFiles, file)
			output = file
			i++
			continue
		} else if arg == "<" {
			if i+1 > len(args)-1 {
				return nil, openedFiles, errors.New("Error: filename was not passed")
			}
			filename := args[i+1]
			file, err := os.Open(filename)
			if err != nil {
				return nil, openedFiles, err
			}
			openedFiles = append(openedFiles, file)
			input = file
			i++
			continue
		}
		filteredArgs = append(filteredArgs, arg)
	}

	cmd = exec.Command(command, filteredArgs...)
	cmd.Stdout = output
	cmd.Stdin = input
	cmd.Stderr = os.Stderr
	return cmd, openedFiles, nil
}

func closeAll(files []*os.File) {
	for _, file := range files {
		err := file.Close()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}
