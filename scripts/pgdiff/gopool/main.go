// The pgxpool reference of the pool differential test
// (scripts/pgpool-diff.sh): the steps of scripts/pgdiff/pool.txt through
// pgxpool v5's pool, printed as the Xo side (scripts/pgdiff/xopool)
// prints them.
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// tracer records pgxpool's Acquire and Release traces, as std/sql's
// on_trace records them. The no-op query trace methods make it a
// pgx.QueryTracer, the type of ConnConfig.Tracer; the pool finds the
// AcquireTracer and ReleaseTracer in it.
type tracer struct {
	lines *[]string
}

func (t tracer) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (t tracer) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
}

func (t tracer) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireStartData) context.Context {
	return ctx
}

func (t tracer) TraceAcquireEnd(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireEndData) {
	if data.Err == nil {
		*t.lines = append(*t.lines, "trace acquire")
	}
}

func (t tracer) TraceRelease(pool *pgxpool.Pool, data pgxpool.TraceReleaseData) {
	*t.lines = append(*t.lines, "trace release")
}

func main() {
	ctx := context.Background()
	if len(os.Args) < 2 {
		fmt.Println("usage: gopool DSN < pool.txt")
		os.Exit(2)
	}
	dsn := os.Args[1]
	if len(os.Args) > 2 && os.Args[2] == "probe" {
		// whether a connection opens and answers a ping: "ok" or "fail"
		p, err := pgxpool.New(ctx, dsn)
		if err == nil {
			err = p.Ping(ctx)
			p.Close()
		}
		if err != nil {
			fmt.Println("fail")
			os.Exit(1)
		}
		fmt.Println("ok")
		return
	}
	var pool *pgxpool.Pool
	var held *pgxpool.Conn
	var heldRows pgx.Rows
	var traces []string

	printVal := func(v any) string {
		if v == nil {
			return "NULL"
		}
		return fmt.Sprint(v)
	}

	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		fmt.Println("== " + line)
		kind, rest, _ := strings.Cut(line, " ")
		switch kind {
		case "OPEN":
			cfg, err := pgxpool.ParseConfig(dsn)
			if err != nil {
				fmt.Println("open error")
				continue
			}
			for _, kv := range strings.Fields(rest) {
				if v, ok := strings.CutPrefix(kv, "max="); ok {
					var n int32
					fmt.Sscan(v, &n)
					cfg.MaxConns = n
				} else if v, ok := strings.CutPrefix(kv, "lifetime="); ok {
					var ms int64
					fmt.Sscan(v, &ms)
					cfg.MaxConnLifetime = time.Duration(ms) * time.Millisecond
				} else if v, ok := strings.CutPrefix(kv, "idle="); ok {
					var ms int64
					fmt.Sscan(v, &ms)
					cfg.MaxConnIdleTime = time.Duration(ms) * time.Millisecond
				} else if v, ok := strings.CutPrefix(kv, "maxidle="); ok {
					var n int32
					fmt.Sscan(v, &n)
					cfg.MaxConns = n
				}
			}
			cfg.MinConns = 0
			if cfg.MaxConnIdleTime == 0 {
				cfg.MaxConnIdleTime = 0
			}
			if cfg.MaxConnLifetime == 0 {
				cfg.MaxConnLifetime = 0
			}
			cfg.ConnConfig.Tracer = tracer{lines: &traces}
			p, err := pgxpool.NewWithConfig(ctx, cfg)
			if err == nil {
				// std/sql's open connects once now, so a wrong password
				// or host fails at open
				err = p.Ping(ctx)
			}
			if err != nil {
				fmt.Println("open error")
				continue
			}
			pool = p
			fmt.Println("open ok")
		case "STAT":
			s := pool.Stat()
			// std/sql's wait_count is Go's WaitCount: acquires that waited
			// for a permit. pgxpool's EmptyAcquireCount also counts an
			// acquire that found no idle connection and constructed one,
			// so subtract NewConnsCount to compare the waits alone.
			empty := s.EmptyAcquireCount() - s.NewConnsCount()
			fmt.Printf("stat max=%d open=%d in_use=%d idle=%d connecting=%d acquire=%d empty=%d canceled=%d new=%d idle_closed=%d lifetime_closed=%d\n",
				s.MaxConns(), s.TotalConns(), s.AcquiredConns(), s.IdleConns(), s.ConstructingConns(),
				s.AcquireCount(), empty, s.CanceledAcquireCount(), s.NewConnsCount(),
				s.MaxIdleDestroyCount(), s.MaxLifetimeDestroyCount())
		case "EXEC", "HELDEXEC":
			var tag pgconn.CommandTag
			var err error
			if kind == "EXEC" {
				tag, err = pool.Exec(ctx, rest)
			} else if held == nil {
				fmt.Println("error no conn")
				continue
			} else {
				tag, err = held.Exec(ctx, rest)
			}
			if err != nil {
				fmt.Println("error")
				continue
			}
			fmt.Printf("affected %d\n", tag.RowsAffected())
		case "QUERY":
			// "QUERY int SELECT ...": each row's first value
			_, stmt, _ := strings.Cut(rest, " ")
			rows, err := pool.Query(ctx, stmt)
			if err != nil {
				fmt.Println("error")
				continue
			}
			for rows.Next() {
				var v any
				if err := rows.Scan(&v); err != nil {
					fmt.Println("error")
					break
				}
				fmt.Printf("row %s\n", printVal(v))
			}
			rows.Close()
		case "HELDQUERY":
			// "HELDQUERY int SELECT ...": on the held connection
			_, stmt, _ := strings.Cut(rest, " ")
			if held == nil {
				fmt.Println("error no conn")
				continue
			}
			rows, err := held.Query(ctx, stmt)
			if err != nil {
				fmt.Println("error")
				continue
			}
			for rows.Next() {
				var v any
				if err := rows.Scan(&v); err != nil {
					fmt.Println("error")
					break
				}
				fmt.Printf("row %s\n", printVal(v))
			}
			rows.Close()
		case "BEGINHOLD":
			// a transaction on the held connection left open: the
			// release destroys the connection (pgxpool's Conn.Release)
			if held == nil {
				fmt.Println("error no conn")
				continue
			}
			tx, err := held.Begin(ctx)
			if err != nil {
				fmt.Println("error")
				continue
			}
			if rest != "" {
				tag, err := tx.Exec(ctx, rest)
				if err != nil {
					fmt.Println("error")
					continue
				}
				fmt.Printf("affected %d\n", tag.RowsAffected())
			}
			_ = tx
			fmt.Println("began")
		case "TX", "HELDTX":
			// a transaction on the pool's or the held connection's conn,
			// then the statement and the commit
			var tx pgx.Tx
			var err error
			if kind == "TX" {
				tx, err = pool.Begin(ctx)
			} else if held == nil {
				fmt.Println("error no conn")
				continue
			} else {
				tx, err = held.Begin(ctx)
			}
			if err != nil {
				fmt.Println("error")
				continue
			}
			if rest != "" {
				tag, err := tx.Exec(ctx, rest)
				if err != nil {
					fmt.Println("error")
					_ = tx.Rollback(ctx)
					continue
				}
				fmt.Printf("affected %d\n", tag.RowsAffected())
			}
			if err := tx.Commit(ctx); err != nil {
				fmt.Println("commit error")
				continue
			}
			fmt.Println("committed")
		case "QUERYONE":
			_, stmt, _ := strings.Cut(rest, " ")
			var v any
			err := pool.QueryRow(ctx, stmt).Scan(&v)
			if err == pgx.ErrNoRows {
				fmt.Println("norows")
			} else if err != nil {
				fmt.Println("error")
			} else {
				fmt.Printf("one %s\n", printVal(v))
			}
		case "ACQUIRE":
			c, err := pool.Acquire(ctx)
			if err != nil {
				fmt.Println("error")
				continue
			}
			held = c
			fmt.Println("acquired")
		case "HELDROWS":
			// "HELDROWS SELECT ...": a cursor left open, so the held
			// connection is busy when it is released
			if held == nil {
				fmt.Println("error no conn")
				continue
			}
			rows, err := held.Query(ctx, rest)
			if err != nil {
				fmt.Println("error")
				continue
			}
			heldRows = rows
			_ = heldRows
			fmt.Println("rows open")
		case "WAIT":
			var ms int64
			fmt.Sscan(rest, &ms)
			time.Sleep(time.Duration(ms) * time.Millisecond)
			fmt.Println("waited")
		case "RELEASE":
			if held == nil {
				fmt.Println("released")
				continue
			}
			held.Release()
			held = nil
			heldRows = nil
			fmt.Println("released")
		case "PING":
			if err := pool.Ping(ctx); err != nil {
				fmt.Println("error")
				continue
			}
			fmt.Println("ping ok")
		case "TRACES":
			for _, l := range traces {
				fmt.Println(l)
			}
			traces = nil
		case "DROP":
			if _, err := pool.Exec(ctx, "DROP TABLE pool_t"); err != nil {
				fmt.Println("error")
				continue
			}
			fmt.Println("dropped")
		case "CLOSE":
			pool.Close()
			fmt.Println("closed")
		default:
			fmt.Println("error unknown step")
		}
	}
}
