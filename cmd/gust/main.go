// Command gust builds Gust apps and runs their dev server.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/eliothedeman/quack"

	"github.com/eliothedeman/gust/internal/devtools"
)

type devArgs struct {
	Dir   string `long:"dir" default:"." help:"app directory holding the Go main package and its assets"`
	Addr  string `long:"addr" default:":8080" help:"address for the dev server to listen on"`
	Title string `long:"title" help:"title of the generated page (default: the app directory's name)"`
	Mount string `long:"mount" default:"#app" help:"id selector of the element the app mounts into"`
}

// Help is the command description shown by gust --help.
func (*devArgs) Help() string {
	return "Serve the app, rebuilding it and reloading open pages when files change."
}

type buildArgs struct {
	Dir   string `long:"dir" default:"." help:"app directory holding the Go main package and its assets"`
	Out   string `long:"out" help:"directory to write the site to (default: <dir>/dist)"`
	Title string `long:"title" help:"title of the generated page (default: the app directory's name)"`
	Mount string `long:"mount" default:"#app" help:"id selector of the element the app mounts into"`
}

// Help is the command description shown by gust --help.
func (*buildArgs) Help() string {
	return "Compile the app and write a self-contained static site."
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := quack.NewApp("gust")
	app.Help("Build Gust wasm apps and develop them with a reloading dev server.")
	app.Cmd("dev", func(ctx context.Context, args *devArgs) error {
		return devtools.Run(ctx, devtools.Options{Dir: args.Dir, Addr: args.Addr, Title: args.Title, Mount: args.Mount})
	})
	app.Cmd("build", func(ctx context.Context, args *buildArgs) error {
		return devtools.Build(ctx, devtools.Options{Dir: args.Dir, Out: args.Out, Title: args.Title, Mount: args.Mount})
	})
	app.Run(ctx, nil)
}
