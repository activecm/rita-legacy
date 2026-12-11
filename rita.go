package main

import (
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/activecm/rita-legacy/commands"
	"github.com/activecm/rita-legacy/config"
	"github.com/urfave/cli"
)

// Entry point of ac-hunt
func main() {
	app := cli.NewApp()
	app.Name = "rita"
	app.Usage = "Look for evil needles in big haystacks."
	app.Flags = []cli.Flag{commands.ConfigFlag}

	cli.VersionPrinter = commands.GetVersionPrinter()

	// Change the version string with updates so that a quick help command will
	// let the testers know what version of HT they're on
	app.Version = config.Version
	app.EnableBashCompletion = true

	// Define commands used with this application
	app.Commands = commands.Commands()
	app.Before = commands.SetConfigFilePath

	// Handle SIGPIPE so that writing to a closed stdout (e.g. `rita ... | head`)
	// returns an error instead of killing rita with signal 13
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)

	runtime.GOMAXPROCS(runtime.NumCPU())
	app.Run(os.Args)
}
