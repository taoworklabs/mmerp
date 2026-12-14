//go:build lintfixture

// Package fixture plants one violation per data-access rule configured in
// .golangci.yml, so a misconfigured pattern fails loudly instead of silently
// letting business code call these again. The lintfixture tag keeps this file
// and its store package out of every normal build, vet and lint run; only
// scripts/check-go-lint-fixtures.sh builds with that tag.
package fixture

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/smtp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/data"
	"github.com/taoworklabs/mmerp/scripts/lint-fixtures/go/store"
)

// jobArgs is the minimal river.JobArgs implementation the Insert/InsertTx violations need.
type jobArgs struct{}

func (jobArgs) Kind() string { return "lintfixture" }

// Violations calls exactly the forms each rule bans, one per line.
func Violations(ctx context.Context) {
	var conn platform.Conn
	_ = store.New(conn) // forbidigo: store.New

	_ = platform.DBFrom(ctx) // forbidigo: platform.DBFrom

	pool := &pgxpool.Pool{}
	_, _ = pool.Begin(ctx) // forbidigo: .Begin(

	_ = pgx.BeginFunc(ctx, pool, func(pgx.Tx) error { return nil }) // forbidigo: pgx.BeginFunc

	client := &river.Client[pgx.Tx]{}         // forbidigo: pgx.Tx
	_, _ = client.Insert(ctx, jobArgs{}, nil) // forbidigo: river.Client.Insert

	var tx pgx.Tx                                   // forbidigo: pgx.Tx
	_, _ = client.InsertTx(ctx, tx, jobArgs{}, nil) // forbidigo: river.Client.InsertTx

	river.AddWorker[jobArgs](river.NewWorkers(), nil) // forbidigo: river.AddWorker

	_ = data.Static("select 1")     // forbidigo: data.Static
	_ = data.GrantAll()             // forbidigo: data.GrantAll
	_ = data.GrantUnits([]int64{1}) // forbidigo: data.GrantUnits

	_ = riverpgxv5.New(nil) // depguard: riverpgxv5 client construction outside internal/app
}

// withTx is the shape the pgx.Tx rule exists for: a helper handed a transaction.
func withTx(tx pgx.Tx) error { // forbidigo: pgx.Tx
	return tx.Commit(context.Background())
}

// Network calls outside a River job, one form per line.
func Network(ctx context.Context) {
	_, _ = http.Get("http://example.invalid")                                       // forbidigo: http.Get
	_, _ = http.NewRequestWithContext(ctx, http.MethodGet, "http://x.invalid", nil) // forbidigo: http.NewRequestWithContext
	_ = &http.Client{}                                                              // forbidigo: http.Client
	_, _ = http.DefaultClient.Do(nil)                                               // forbidigo: http.DefaultClient
	_, _ = net.Dial("tcp", "x.invalid:25")                                          // forbidigo: net.Dial
	d := &net.Dialer{}                                                              // forbidigo: net.Dialer
	_, _ = d.DialContext(ctx, "tcp", "x.invalid:25")                                // forbidigo: net.Dialer.DialContext
	_, _ = tls.Dial("tcp", "x.invalid:465", nil)                                    // forbidigo: tls.Dial
	_ = smtp.SendMail("x.invalid:25", nil, "", nil, nil)                            // forbidigo: smtp.SendMail
	_ = withTx
}
