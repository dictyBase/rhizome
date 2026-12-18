package main

import (
	"context"
	"log"
	"os"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	ioeutils "github.com/dictyBase/fp-go-loom/ioeitherutils"
	"github.com/dictybase/lenscore/internal/server"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "rhizome",
		Usage: "dictyBase HTTP API host",
		Commands: []*cli.Command{
			{
				Name:  "serve",
				Usage: "start the HTTP server",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "address",
						Aliases: []string{"a"},
						Value:   "0.0.0.0",
						Usage:   "listen `ADDRESS`",
					},
					&cli.IntFlag{
						Name:    "port",
						Aliases: []string{"p"},
						Value:   8080,
						Usage:   "listen `PORT`",
					},
					&cli.StringFlag{
						Name:    "ncbi-api-key",
						Usage:   "NCBI api key sent on every pubmed request",
						Sources: cli.EnvVars("NCBI_API_KEY"),
					},
					&cli.StringFlag{
						Name:    "ncbi-tool",
						Usage:   "tool name identifying this software to NCBI",
						Sources: cli.EnvVars("NCBI_TOOL"),
					},
					&cli.StringFlag{
						Name:    "ncbi-email",
						Usage:   "developer contact email sent to NCBI",
						Sources: cli.EnvVars("NCBI_EMAIL"),
					},
				},
				Action: runServe,
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func runServe(ctx context.Context, cmd *cli.Command) error {
	return F.Pipe3(
		server.ServeInput{Context: ctx, Command: cmd},
		server.Serve,
		ioeutils.ToEither[error, server.State],
		E.ToError[server.State],
	)
}
