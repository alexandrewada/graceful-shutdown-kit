package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

)

func main() {
	flag.Usage = func() { fmt.Fprintf(os.Stderr, "graceful-shutdown-kit — Print graceful shutdown pattern snippet\n") }
	flag.Parse()
	var in string
	if flag.NArg() > 0 { in = strings.Join(flag.Args(), " ") } else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		in = string(b)
	}
	out, err := Process(strings.TrimSpace(in))
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(out)
}

func Process(in string) (string, error) {
	return `pattern: signal.Notify(SIGINT/SIGTERM) -> shutdownCtx -> server.Shutdown`, nil
}
