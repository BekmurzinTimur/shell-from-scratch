# Build a basic shell in Go

A learning project: a small Unix shell, built one step at a time.

This file says **what** the shell must do at each step, not **how** to do it. Finish a step, and pass its checks, before starting the next.

## Notes for the AI tutor

- Do not write solution code or name the exact function or package to use, unless the learner explicitly asks for it.
- Ask one question at a time. Start from what the learner has already tried.
- When something breaks, ask what they expected, what happened, and how they could find out why.
- Give the smallest useful hint first. Get more specific only if they are still stuck.
- Stay on the current step. Do not reveal later steps' problems early.
- Before moving on, have the learner run the checks and answer the "Explain" questions in their own words.

## Ground rules

- Use only the Go standard library.
- Do not hand commands to an existing shell (`sh`, `bash`, `zsh`). Your program must start them itself.
- Simple is fine. Quoting, wildcards and job control are out of scope.
- You may assume that words and symbols such as `>` are separated by spaces.

## Core steps

### Step 1: Prompt and input

**Goal:** Show a prompt, read one line, print it back, and exit.

**Done when:**
- [x] The prompt appears before you type, on the same line as your input.
- [x] The text printed back is exactly what you typed, with no extra blank line.

**Explain:** What marks the end of a line, and is it part of what you read?

### Step 2: Run a one-word command

**Goal:** Instead of printing the line, run it as a program and wait for it to finish.

**Done when:**
- [x] `date` and `ls` show their normal output.
- [x] A command that doesn't exist gives a clear error, not a crash.

**Explain:**
- How does the system find `date` when you didn't give its full path?
- Why must the shell wait?
- What do "fork" and "exec" each do, and why does Go combine them?

### Step 3: Commands with arguments

**Goal:** Split the line into a command and its arguments.

**Done when:**
- [ ] `ls -l` works.
- [ ] `echo one two three` prints all three words.
- [ ] Extra spaces between words cause no problems.

**Explain:** Why did `ls -l` fail before this step?

### Step 4: Keep going

**Goal:** Return to the prompt after each command, until the user leaves.

**Done when:**
- [ ] You can run several commands in a row.
- [ ] `exit` ends the shell.
- [ ] Pressing Enter on an empty line, or one with only spaces, just shows a new prompt.
- [ ] Ctrl-D on an empty line ends the shell cleanly.
- [ ] A failed command does not end the shell.
- [ ] Your shell can build its own source code.

**Explain:** Why is `exit` handled by the shell instead of being run as a program?

### Step 5: Output redirection

**Goal:** Support `command > file`.

**Done when:**
- [ ] `date > out.txt` prints nothing on screen, and the file contains the date.
- [ ] `ls -l > out.txt` replaces the file's old contents.
- [ ] The command never receives `>` or the filename as arguments.
- [ ] The next command prints to the screen as normal.
- [ ] A missing filename, or a file that can't be written, gives an error and returns to the prompt.

**Explain:** Does `date` know its output is going to a file? What actually changed?

### Step 6: Run a script

**Goal:** If the shell is started with a filename, run the commands in that file instead of reading from the keyboard.

**Done when:**
- [ ] A script with several commands runs them in order.
- [ ] No prompts are printed while a script runs.
- [ ] The shell ends by itself at the end of the script.
- [ ] A script that doesn't exist gives a clear error.
- [ ] Starting the shell without a filename still works interactively.

**Explain:** How much of your main loop had to change, and why?

### Step 7: Comments

**Goal:** Ignore everything from `#` to the end of the line.

**Done when:**
- [ ] A line that is only a comment does nothing.
- [ ] `date # show the date` runs just `date`.

**Explain:** What does your shell do with `echo a#b`? What does a real shell do?

### Step 8: Executable scripts

**Goal:** Run a script directly, as `./myscript`, using your shell as its interpreter.

**Done when:**
- [ ] A script whose first line names your compiled shell runs directly after being made executable.
- [ ] It works when started from your shell and from your usual shell.

**Explain:** Who reads the first line of the script? What does your shell receive as a result? Did you need to change any code?

## Stretch steps

### Step 9: Change directory

**Goal:** Support `cd`.

**Done when:**
- [ ] After `cd /tmp`, `pwd` prints that directory (some systems show its real path, such as `/private/tmp`).
- [ ] `cd` with no argument goes to your home directory.
- [ ] A directory that doesn't exist gives an error.

**Explain:** Why can't `cd` work as a separate program?

### Step 10: Input redirection

**Goal:** Support `command < file`, including together with `>`.

**Done when:**
- [ ] `sort < names.txt` prints the sorted lines.
- [ ] `sort < names.txt > sorted.txt` writes them to a file.

**Explain:** What does this have in common with Step 5?

### Step 11: Variables

**Goal:** Set a variable and use it in later commands.

**Done when:**
- [ ] After `NAME=world`, `echo hello $NAME` prints `hello world`.
- [ ] `echo $HOME` prints your home directory.
- [ ] A variable that isn't set becomes empty.

**Explain:** Which program replaces `$NAME`: your shell or `echo`?

### Step 12: Pipes

**Goal:** Send one command's output into another with `|`.

**Done when:**
- [ ] `ls | wc -l` prints a number.
- [ ] A chain of three or more commands works.
- [ ] `yes | head -n 3` prints three lines and returns to the prompt.

**Explain:** Do the commands run one after another or at the same time? What does the `yes` example prove?

### Step 13: Ctrl-C

**Goal:** Ctrl-C stops the running command, not your shell.

**Done when:**
- [ ] Ctrl-C during `sleep 30` returns you to the prompt.
- [ ] Ctrl-C at an empty prompt does not end the shell.

**Explain:** Which processes receive the signal when you press Ctrl-C?

## Finished?

Explain, without looking at your code, everything that happens between typing `ls -l > out.txt` and seeing the next prompt.