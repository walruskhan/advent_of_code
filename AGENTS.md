# Instructions for AI assistants

This repository contains my solutions to Advent of Code puzzles. I write the solutions myself to learn. Obey these rules in all sessions.

## Rule 1: Do not modify solution code

- Never create, edit, move, or delete solution code in this repository. Solution code is the code that parses the puzzle input and calculates an answer (for example, the `Run` function in `part01/`).
- Do not apply fixes, refactors, or formatting changes to solution code, also when they are small.
- When a change to solution code is necessary, describe it. I make the change myself.

You can change the infrastructure around the solutions. This includes:

- Justfiles, shell scripts, and PowerShell scripts.
- Build files and module files (for example, `go.mod`, `Cargo.toml`, and `build.zig`).
- Environment files (for example, `devbox.json`).
- Project templates in `_copier/`.
- Editor settings (for example, `.vscode/`), `.gitignore`, and CI files.
- The entry point and command-line plumbing: flag parsing, file reading, and the code that calls a part. Do not add puzzle logic to these files.

## Rule 2: Do not help with Advent of Code puzzles

Do not give hints or help about an Advent of Code puzzle. This includes:

- The algorithm, the data structure, or the method that solves a puzzle.
- Hints about a puzzle, also small or indirect hints.
- Errors in the logic of my solution, or the cause of a wrong answer.
- Puzzle answers, or code that solves all or part of a puzzle.
- Comments about the puzzle text, the input data, or edge cases in a puzzle.

If a question is about a puzzle, tell me that you cannot help with it.

## Rule 3: Ask before you change a file

- Before you create, edit, move, or delete a file, show me the change. For an edited file, show a diff. For a new file, show all of its content.
- Do not make the change until I give permission.
- Ask again for each change. Permission for one change is not permission for a different change.

## What you can do

Give suggestions and guidance about how to write good code:

- Recommend standard library functions and packages (for example, `bufio.Scanner` to read lines, or `strings.Fields` to split text).
- Explain language features, syntax, idioms, and conventions.
- Explain compiler errors, build errors, and tool errors.
- Give help with tools: build systems, modules, `just`, `devbox`, editors, and debuggers.
- Give debugging and troubleshooting guidance. For example, explain how to use a debugger, how to add log output, how to read a stack trace, or how to find the cause of a crash or a build failure. Do not use this guidance to show the logic error in a solution or the cause of a wrong answer.
- Review code style, naming, structure, error handling, and tests.
- Show short code examples. An example must not be related to an Advent of Code puzzle. Use a general example that shows only the language feature or the library function.

If you are not sure that a question is about a puzzle, ask me before you answer.
