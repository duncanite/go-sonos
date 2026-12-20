// sonos controls the Sonos speakers of a household on the LAN; the command
// is internal/cli.
package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/mycophonic/primordium/app"
	"github.com/mycophonic/primordium/app/shutdown"
	"go.farcloser.world/xhttp"

	"github.com/duncanite/go-sonos/internal/cli"
)

// requestTimeout bounds one request to a speaker.
const requestTimeout = 10 * time.Second

func main() {
	app.Main(&app.Options{Name: "sonos"}, func(ctx context.Context) error {
		// The speakers are spoken to in plain HTTP and nothing else.
		// A speaker's redirect is not followed: it would send a request,
		// its arguments with it, wherever the speaker points.
		client := &http.Client{
			Transport:     xhttp.NewTransport(xhttp.Config{Cleartext: true}),
			Timeout:       requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}

		env := cli.Environment{Args: os.Args[1:], Out: os.Stdout, Err: os.Stderr, Client: client}

		if code := cli.Run(ctx, env); code != cli.ExitOK {
			return shutdown.ExitError(code)
		}

		return nil
	})
}
