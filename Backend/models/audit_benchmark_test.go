package models

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func BenchmarkAuditInsertion(b *testing.B) {
	dsn := os.Getenv("AUDIT_BENCHMARK_DATABASE_URL")
	if dsn == "" {
		b.Skip("set AUDIT_BENCHMARK_DATABASE_URL to a disposable local database with runtime grants")
	}
	address, err := url.Parse(dsn)
	if err != nil || !slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, address.Hostname()) ||
		(!strings.HasSuffix(address.Path, "_test") && !strings.HasSuffix(address.Path, "_demo")) {
		b.Fatal("benchmarks require a local disposable test or demo database")
	}
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		b.Fatal(err)
	}
	config.MaxConns = 10
	config.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		b.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		b.Fatal(err)
	}
	InitDB(pool)
	for _, concurrency := range []int{1, 10, 25, 50} {
		b.Run(fmt.Sprintf("clients_%d", concurrency), func(b *testing.B) {
			durations := make([]time.Duration, b.N)
			var index, failed atomic.Int64
			var workers sync.WaitGroup
			b.ResetTimer()
			start := time.Now()
			for range min(concurrency, b.N) {
				workers.Go(func() {
					for {
						op := int(index.Add(1)) - 1
						if op >= b.N {
							return
						}
						since := time.Now()
						if _, err := CreateAuditLog("benchmark:synthetic", "benchmark_audit_insert", nil, nil, nil); err != nil {
							failed.Add(1)
						}
						durations[op] = time.Since(since)
					}
				})
			}
			workers.Wait()
			elapsed := time.Since(start)
			b.StopTimer()
			slices.Sort(durations)
			for _, p := range []int{50, 95, 99} {
				b.ReportMetric(float64(durations[(p*b.N+99)/100-1])/float64(time.Millisecond), fmt.Sprintf("p%d-ms", p))
			}
			b.ReportMetric(float64(b.N)/elapsed.Seconds(), "req/s")
			b.ReportMetric(elapsed.Seconds(), "wall-s")
			b.ReportMetric(float64(failed.Load()), "failures")
		})
	}
}
