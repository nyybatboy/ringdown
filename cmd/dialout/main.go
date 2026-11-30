// Command dialout places outbound phone calls with a voice agent, and serves them to AI agents
// over MCP.
//
//	dialout call -to <number or label> -objective "…"   place one call and follow it in the terminal
//	dialout serve                                       MCP over Streamable HTTP, with a bearer token
//	dialout mcp                                         MCP over stdio, for a client that starts it
//	dialout healthcheck                                 probe a running server (for Docker)
//	dialout smoke                                       loopback smoke test (ringdown fork)
//	dialout number [-point]                             the number's incoming-call webhook
package main

import (
	"fmt"
	"log/slog"
	"os"
	_ "time/tzdata" // the timezone setting works without the system's zone database

	"github.com/mfbonfigli/dialout/internal/server"
)

// version is set at build time: -ldflags "-X main.version=…".
var version = "dev"

func main() {
	server.Version = version
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "call":
		os.Exit(cmdCall(args))
	case "serve":
		os.Exit(cmdServe(args, false))
	case "mcp":
		os.Exit(cmdServe(args, true))
	case "healthcheck":
		os.Exit(cmdHealthcheck(args))
	case "smoke":
		os.Exit(cmdSmoke(args))
	case "number":
		os.Exit(cmdNumber(args))
	case "check":
		os.Exit(cmdCheck(args))
	case "validate":
		os.Exit(cmdValidate(args))
	case "version", "-version", "--version":
		fmt.Println("dialout", version)
	case "-h", "-help", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "dialout: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `Usage:
  dialout call -to <number or label> -objective "…" [flags]
      Place one call from this machine and follow it in the terminal.
  dialout serve [-config file]
      Serve MCP over Streamable HTTP at server.mcp_listen, path /mcp, with server.mcp_token.
  dialout mcp [-config file]
      Serve MCP over stdio, for an MCP client that starts dialout itself.
  dialout healthcheck [-addr 127.0.0.1:8090]
      Exit 0 if a running server's stream endpoint answers.
  dialout smoke [-config file] [-engine internal]
      Loopback smoke test: call the install's own number and answer it here; both transcripts
      must come back. Needs a standing ingress (tunnel.hostname). Puts the number's webhook back.
  dialout check [-config file] [-engine internal] [-owner name]
      Live check of a running install, with no downtime: over its MCP endpoint, call the
      install's own number and let the same server answer; both transcripts must come back.
      The number must point at the install (dialout number -point). -owner: a shared line's
      per-call owner.
  dialout validate [-config file] [-server=false] [-allow-placeholders]
      Check the configuration and the secrets it names; starts nothing, calls no vendor, so beyond
      the form of Twilio's IDs it can't tell a real key from a wrong one. Prints PASS, or FAIL with every problem it finds;
      exit 0 only on PASS. -allow-placeholders: pass with the examples' values, to try the docs.
  dialout number [-config file] [-point | -url URL]
      Show the number's incoming-call webhook, or point it at this install for inbound calls.
  dialout version
  dialout help

The configuration is dialout.yaml: -config, else $DIALOUT_CONFIG, else dialout/dialout.yaml in
the user's configuration folder (~/.config on Linux, ~/Library/Application Support on macOS), else
/etc/dialout/dialout.yaml. Run "dialout <command> -h" for a command's flags.
`)
}

func newLogger(verbose bool, level slog.Level) *slog.Logger {
	if verbose {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
