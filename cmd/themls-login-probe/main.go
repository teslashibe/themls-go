// Command themls-login-probe smoke-tests Login and prints the user
// envelope.
package main

import (
	"context"
	"fmt"
	"os"

	themls "github.com/teslashibe/themls-go"
)

func main() {
	c, err := themls.New(themls.Auth{
		Username: os.Getenv("THEMLS_USERNAME"),
		Password: os.Getenv("THEMLS_PASSWORD"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "init:", err)
		os.Exit(1)
	}
	user, err := c.Login(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "login:", err)
		os.Exit(1)
	}
	snap := c.AuthSnapshot()
	fmt.Printf("logged in as %s (%s) — %s — DRE %s — MLS %s\n",
		user.Email, user.Info.Username, user.OfficeName, user.Info.DRE, user.Info.MyMLS)
	if !user.Expiration.IsZero() {
		fmt.Printf("session expires: %s\n", user.Expiration.Local().Format("2006-01-02 15:04:05 MST"))
	}
	fmt.Printf("mls_auth_cookie_len=%d  mls_exp_cookie_len=%d\n",
		len(snap.AuthCookie), len(snap.ExpCookie))
}
