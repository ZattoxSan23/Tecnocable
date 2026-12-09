package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"tecnocable-go/backend/internal/profile/adapters/notifier"
)

// This one-off check is independent of TV login and customer synchronization.
// It sends exactly one fresh PIN only after the operator explicitly opts in.
func run(args []string, getenv func(string) string, client *http.Client, output io.Writer) error {
	flags := flag.NewFlagSet("whatsapp-smoke", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	send := flags.Bool("send", false, "authorize one provider request")
	userID := flags.String("id-user", "", "provider's verified test identity")
	if flags.Parse(args) != nil || flags.NArg() != 0 || !*send {
		return errors.New("explicit --send and --id-user are required")
	}
	if len(*userID) == 0 || len(*userID) > 128 {
		return errors.New("invalid provider identity")
	}
	for _, digit := range *userID {
		if digit < '0' || digit > '9' {
			return errors.New("invalid provider identity")
		}
	}

	base := strings.TrimSuffix(strings.TrimSpace(getenv("TC_API_BASE")), "/")
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Path != "/api_wt_new_tc_v2" || u.RawQuery != "" || u.Fragment != "" ||
		getenv("TC_API_SIGN_HOSTS") == "" || !strings.EqualFold(u.Hostname(), strings.TrimSpace(getenv("TC_API_SIGN_HOSTS"))) {
		return errors.New("invalid provider URL or signing host")
	}
	sender, err := notifier.NewWhatsAppNotifier(base+"/enviar_pin_whatsapp.php", getenv("TC_API_TOKEN"), getenv("TC_API_SECRET"), client)
	if err != nil {
		return err
	}
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return errors.New("PIN generation unavailable")
	}
	pin := fmt.Sprintf("%06d", value.Int64())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := sender.NotifyAdultPIN(ctx, *userID, pin); err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, "Solicitud aceptada por el proveedor; confirma recepción en el móvil.")
	return err
}

func main() {
	if err := run(os.Args[1:], os.Getenv, nil, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
