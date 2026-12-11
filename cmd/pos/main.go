package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"pos/internal/bootstrap"
)

const (
	exitSuccess      = 0
	exitRuntimeError = 1
	exitUsageError   = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, input io.Reader, output, errorOutput io.Writer) int {
	flags := flag.NewFlagSet("pos", flag.ContinueOnError)
	flags.SetOutput(errorOutput)
	demo := flags.Bool("demo", false, "run the end-to-end demonstration scenario and exit")
	exportDir := flags.String("export-dir", bootstrap.DefaultExportDir, "directory for exported grade files")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitSuccess
		}
		return exitUsageError
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(errorOutput, "Error: unexpected positional arguments")
		return exitUsageError
	}

	app, err := bootstrap.Build(bootstrap.Options{
		Input:     input,
		Output:    output,
		ExportDir: *exportDir,
	})
	if err == nil {
		if *demo {
			err = app.RunDemo()
		} else {
			err = app.Run()
		}
	}
	if err != nil {
		fmt.Fprintf(errorOutput, "Error: %v\n", err)
		return exitRuntimeError
	}
	return exitSuccess
}
