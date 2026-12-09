# Starter stubs

Each stub reads the script, builds a tree with every bulb off (`K`), loops over the instructions and prints the tree. The loop does nothing yet: start where the comment says "Start here".

Run a stub against the worked example from the unzipped folder:

- Python (`stubs/python/emulator.py`): `hth test examples -- python3 stubs/python/emulator.py`
- JavaScript (`stubs/javascript/emulator.js`): `hth test examples -- node stubs/javascript/emulator.js`
- Java (`stubs/java/Emulator.java`): `hth test examples -- java stubs/java/Emulator.java`
- C# (`stubs/csharp/Program.cs`): build first with `dotnet build stubs/csharp`, then `hth test examples -- dotnet run --no-build --project stubs/csharp`
- Go (`stubs/go/main.go`): `hth test examples -- go run stubs/go/main.go`

## Debugging

Print whatever you like. `hth` takes the **last** line your program prints as the answer and shows you every line before it. Keep the line that prints the tree last.

## Always start a stub through hth

A stub started on its own has no puzzle to read. It prints "No puzzle to read" with the command to use, and stops.

## C# troubleshooting

The command above uses `--no-build`, so run `dotnet build stubs/csharp` again after every edit. Without a rebuild, `hth` runs your old code.
