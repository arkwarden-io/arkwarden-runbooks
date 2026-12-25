// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// Command arkwarden-runbooks writes an estate's architecture overview, resource
// catalogue, runbooks and control mapping as Markdown, from the Terraform in the
// repository and the inventory/v1 and graph/v1 files ArkWarden Import exports.
// See docs/architecture.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: arkwarden-runbooks <command> [flags]

commands:
  init       write a first facts file (arkwarden-runbooks.yaml)
  generate   write the documents under --out, then check them
  estimate   print the tokens and cost of the prose, without calling anything
  verify     check the documents under --out against the repository
  version    print the version

Run a command with -h for its flags.
`

// exit codes: 1 is a failed run or a document that does not check out, 2 is a
// command line the tool cannot use.
const (
	exitFailed = 1
	exitUsage  = 2
)

// errShown is a command line the flag package already reported.
var errShown = errors.New("usage error")

// usageError is a mistake in the command line.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error { return usageError{fmt.Sprintf(format, args...)} }

// cli is the command with its streams and environment, so tests can run it.
type cli struct {
	stdout, stderr io.Writer
	getenv         func(string) string
	// newProse builds the model backend for --prose managed or key.
	newProse func(kind string, limits proseLimits) (llm.Prose, error)
	// now is today, which only verify reads: to say a review is overdue.
	now func() time.Time
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	c := newCLI(os.Stdout, os.Stderr, os.Getenv)
	code := c.run(ctx, os.Args[1:])
	stop()
	os.Exit(code)
}

func newCLI(stdout, stderr io.Writer, getenv func(string) string) *cli {
	c := &cli{stdout: stdout, stderr: stderr, getenv: getenv, now: time.Now}
	c.newProse = c.proseBackend
	return c
}

// run executes one command line and returns the process exit code.
func (c *cli) run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usage)
		return exitUsage
	}
	var err error
	switch args[0] {
	case "init":
		err = c.init(args[1:])
	case "generate":
		err = c.generate(ctx, args[1:])
	case "estimate":
		err = c.estimate(ctx, args[1:])
	case "verify":
		err = c.verify(args[1:])
	case "version", "--version", "-version":
		fmt.Fprintln(c.stdout, "arkwarden-runbooks", version)
	case "help", "-h", "--help", "-help":
		fmt.Fprint(c.stdout, usage)
	default:
		fmt.Fprintf(c.stderr, "arkwarden-runbooks: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
	return c.exitCode(err)
}

func (c *cli) exitCode(err error) int {
	var ue usageError
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errShown):
		return exitUsage
	case errors.As(err, &ue):
		fmt.Fprintln(c.stderr, "arkwarden-runbooks:", err)
		return exitUsage
	default:
		fmt.Fprintln(c.stderr, "arkwarden-runbooks:", err)
		return exitFailed
	}
}

// flagSet is a FlagSet that reports to stderr and returns its errors.
func (c *cli) flagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("arkwarden-runbooks "+name, flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	return fs
}

// parse parses args; the flag package has already reported a mistake.
func parse(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return errShown
	}
	if fs.NArg() > 0 {
		return usagef("unexpected argument %q", fs.Arg(0))
	}
	return nil
}
