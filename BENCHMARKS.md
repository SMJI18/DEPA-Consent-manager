# Local performance measurements

Measured on an Apple M4 Mac with 10 logical CPUs, macOS (Darwin 27.0.0 arm64), Go 1.27.5, PostgreSQL 19.0, and Node 26.11.1. The Go API and PostgreSQL ran on loopback with a restricted runtime login and a ten-connection pool. The synthetic audit chain grew from 42 to 594 records during the run.

The suite sent 1,280 requests with zero observed failures. At 50 concurrent clients, verification with a committed audit record sustained about 4,255 requests/s with a 12.21 ms P95. Full audit-chain checks had a 64.71 ms P95 at the same concurrency, with a larger chain and multiple readers competing for the same database pool. The dataset and run were small, so these results describe local behavior and do not establish a capacity guarantee.

The benchmark retains the global audit lock, runtime privilege restrictions, and authentication controls. The three audited write paths include database and network work. These measurements do not isolate audit-lock wait from other work. Password sign-in uses six serial samples to stay within the live rate limits. Each row includes client elapsed time. A short run makes tail percentiles sensitive to startup and snapshot size.

```text
Operation                   Clients  OK/total  Failed   Error     Req/s   P50 ms   P95 ms   P99 ms    Run s
Password sign-in                  1       6/6       0    0.0%        22    45.65    45.84    45.84    0.274
Authenticated request             1     12/12       0    0.0%      3921     0.24     0.32     0.32    0.003
Consent request + audit           1     12/12       0    0.0%       925     1.04     1.39     1.39    0.013
Consent approval + audit          1     12/12       0    0.0%      1087     0.82     1.22     1.22    0.011
Verification + audit              1     12/12       0    0.0%      1735     0.62     0.73     0.73    0.007
Paginated requests                1     12/12       0    0.0%      1683     0.43     1.46     1.46    0.007
Paginated audit                   1     12/12       0    0.0%      1690     0.45     1.73     1.73    0.007
Verify audit chain                1     12/12       0    0.0%      1341     0.66     0.99     0.99    0.009
Authenticated request            10     20/20       0    0.0%      3809     0.93     4.54     4.64    0.005
Consent request + audit          10     20/20       0    0.0%      1082     8.43    14.03    15.31    0.018
Consent approval + audit         10     20/20       0    0.0%      2250     3.54     6.37     6.46    0.009
Verification + audit             10     20/20       0    0.0%      2940     2.61     4.18     4.67    0.007
Paginated requests               10     20/20       0    0.0%      3607     2.22     3.22     3.24    0.006
Paginated audit                  10     20/20       0    0.0%      4120     1.85     2.57     2.90    0.005
Verify audit chain               10     20/20       0    0.0%      2385     3.67     5.62     5.92    0.008
Authenticated request            25     50/50       0    0.0%     10910     1.91     3.12     3.18    0.005
Consent request + audit          25     50/50       0    0.0%      2429     8.78    11.47    11.94    0.021
Consent approval + audit         25     50/50       0    0.0%      2756     7.39     9.15     9.24    0.018
Verification + audit             25     50/50       0    0.0%      3809     5.40     7.09     7.48    0.013
Paginated requests               25     50/50       0    0.0%      5143     4.06     5.73     5.83    0.010
Paginated audit                  25     50/50       0    0.0%      6641     3.10     4.44     4.55    0.008
Verify audit chain               25     50/50       0    0.0%      1479    14.92    19.40    22.40    0.034
Authenticated request            50   100/100       0    0.0%     14827     2.84     4.15     4.25    0.007
Consent request + audit          50   100/100       0    0.0%      2779    15.86    17.82    19.52    0.036
Consent approval + audit         50   100/100       0    0.0%      2923    16.20    18.34    18.77    0.034
Verification + audit             50   100/100       0    0.0%      4255    10.29    12.21    12.90    0.024
Paginated requests               50   100/100       0    0.0%      6618     6.35     8.70     8.91    0.015
Paginated audit                  50   100/100       0    0.0%      6231     5.92     9.72     9.92    0.016
Verify audit chain               50   100/100       0    0.0%       801    58.96    64.71    68.08    0.125
```

## Reproduce

Prepare a fresh, local database ending in `_test` or `_demo`, apply the schema and runtime grants, and install frontend dependencies. Use the migration login only for setting up the synthetic administrator. See [setup](README.md#reference-demo-and-tests) and [database roles](DEPLOYMENT.md#initialize-and-migrate).

```sh
export DEMO_SETUP_DATABASE_URL="$DISPOSABLE_MIGRATION_URL"
export DEMO_DATABASE_URL="$DISPOSABLE_RUNTIME_URL"
export DEMO_BENCHMARK_OUTPUT="/tmp/depa-benchmark.json"
DEMO_SKIP_BROWSER=1 make smoke
```

## Isolated audit insertion

Ran 100 inserts at each concurrency level through the restricted PostgreSQL runtime role, immediately after the HTTP benchmark. This test includes database pool wait, the advisory lock, hash computation, and commit. It excludes HTTP and grant lookups.

```text
Clients  OK/total  Failed   Error    Req/s   P50 ms   P95 ms   P99 ms    Run s
      1   100/100       0    0.0%     2916    0.337    0.494    0.639   0.0343
     10   100/100       0    0.0%     4775    1.348    6.212    9.293   0.0209
     25   100/100       0    0.0%     7906    3.048    3.411    3.440   0.0127
     50   100/100       0    0.0%     8575    5.688    5.867    5.872   0.0117
```

Perf tests run in short bursts. Connection warm-up and contention affect the percentiles. These results support retaining the serialized chain for the current reference workload. Rerun on a production-like host with a larger chain before sizing a deployment.

```sh
export AUDIT_BENCHMARK_DATABASE_URL="$DISPOSABLE_RUNTIME_URL"
(cd Backend && go test -run '^$' -bench '^BenchmarkAuditInsertion$' -benchtime=100x ./models)
```
