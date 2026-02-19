# Chainlink Feed Health Monitor

A Go CLI tool that monitors Chainlink oracle feed health across multiple chains, detecting staleness and errors.

Built for the **Chainlink Labs Software Engineer, CRE** application to demonstrate operational thinking and infrastructure reliability concepts relevant to the Chainlink Runtime Environment.

**Note:** This is a demonstration project to showcase CRE-relevant concepts. It is **not production-ready** and should be thoroughly tested, audited, and hardened before use in any production environment.

## Why This Matters for CRE

Chainlink's Runtime Environment (CRE) powers decentralized oracle networks (DONs) that must maintain:
- **Correctness:** Accurate data aggregation across nodes
- **Reliability:** Continuous uptime and fast response times
- **Observability:** Detecting failures before they impact users

This monitor demonstrates the **operational mindset** needed for CRE work:
1. **Multi-chain awareness** - DONs operate across many networks
2. **Staleness detection** - Critical for oracle freshness guarantees
3. **Error handling** - Graceful degradation when feeds fail
4. **CI-friendly exits** - Non-zero exit codes on failures

## Safety Checks Implemented

This monitor includes several safety validations recommended by Chainlink:

1. **Stale Data Detection** - Verifies `answeredInRound >= roundId` to catch stale oracle responses
2. **Answer Validation** - Ensures price data is positive (`answer > 0`)
3. **L2 Sequencer Uptime Check** - Checks Base L2 sequencer status before querying Base feeds (prevents using stale data during sequencer downtime)
4. **Timeout Protection** - 30-second context timeout on all RPC calls to prevent hanging
5. **Parallel Execution** - Uses goroutines with proper synchronization for concurrent feed checks
6. **Configurable RPC Endpoints** - Environment variable support (`BASE_RPC_URL`, `ETH_RPC_URL`) for custom RPC providers

## Features

- **Multi-chain monitoring:** Base + Ethereum (extensible to any EVM chain)
- **Staleness thresholds:** OK (<10m), WARN (<30m), FAIL (≥30m)
- **Error detection:** RPC failures, contract errors, ABI issues
- **Clean table output:** Color-coded status (green/yellow/red)
- **CI/CD ready:** Exits with code 1 on any failures
- **Feed metadata:** Displays description, decimals, roundID, timestamps

## Quick Start

**Build:**
```bash
go build -o feed-monitor
```

**Run:**
```bash
./feed-monitor
```

**Example output:**
```
=== Chainlink Feed Health Monitor ===
Monitoring 4 feeds across 2 chains

╔════════════╦═══════════╦═══════════════╦══════════════╦══════════════╦════════╗
║   Chain    ║   Feed    ║   Description ║   Staleness  ║  Updated At  ║ Status ║
╠════════════╬═══════════╬═══════════════╬══════════════╬══════════════╬════════╣
║ Base       ║ ETH/USD   ║ ETH / USD     ║ 2m           ║ 02:13:05 UTC ║   OK   ║
║ Base       ║ USDC/USD  ║ ERROR         ║ N/A          ║ N/A          ║  FAIL  ║
║            ║           ║ Error: latestRoundData() failed: failed to call contract: ...
║ Ethereum   ║ ETH/USD   ║ ETH / USD     ║ 55m          ║ 01:19:47 UTC ║  FAIL  ║
║ Ethereum   ║ BTC/USD   ║ BTC / USD     ║ 29m          ║ 01:45:23 UTC ║  WARN  ║
╚════════════╩═══════════╩═══════════════╩══════════════╩══════════════╩════════╝

Summary: 1 OK, 1 WARN, 2 FAIL
Thresholds: OK < 10m, WARN < 30m, FAIL >= 30m
```

## Configuration

Add feeds to `main.go`:

```go
var feeds = []Feed{
    {
        Chain:       "Base",
        Name:        "ETH/USD",
        Address:     "0x71041dddad3595F9CEd3DcCFBe3D1F4b0a16Bb70",
        RPCEndpoint: "https://mainnet.base.org",
    },
    // Add more feeds...
}
```

Adjust thresholds:

```go
const (
    OKThreshold   = 10 * time.Minute  // Fresh data
    WARNThreshold = 30 * time.Minute  // Aging data
    // >= WARNThreshold = FAIL (stale)
)
```

## Technical Details

**Architecture:**
- Uses Chainlink's `AggregatorV3Interface` ABI
- Calls `latestRoundData()`, `decimals()`, `description()`
- Computes staleness: `time.Since(updatedAt)`
- Color output via `fatih/color`
- Multi-chain via configurable RPC endpoints

**Error Handling:**
- RPC connection failures → FAIL
- Contract call errors → FAIL
- Displays error details in output table

**Exit Codes:**
- `0`: All feeds OK or WARN
- `1`: One or more feeds FAIL

## Use Cases

**Development:**
- Pre-deployment sanity checks (verify feed availability)
- Local testing of oracle integration

**CI/CD:**
- Post-deployment validation (ensure feeds are fresh)
- Nightly health checks (detect degradation)

**Operations:**
- DON health dashboards (Grafana + Prometheus scraping)
- Alerting on staleness (PagerDuty integration)

## Roadmap

- [ ] Prometheus metrics endpoint
- [ ] Deviation detection (price anomalies)
- [ ] Historical trend analysis
- [ ] Webhook alerting (Slack, Discord)
- [ ] Multi-round data fetching (check last N rounds)
- [ ] L2 sequencer uptime checks
- [ ] CCIP lane health monitoring

## Why Go for CRE?

Go is Chainlink's primary language for infrastructure:
- **Concurrency:** Goroutines for parallel feed checks
- **Performance:** Native compilation, low overhead
- **Reliability:** Strong typing catches errors early
- **Ecosystem:** Rich tooling (pprof, benchmarks, fuzzing)

This monitor showcases Go proficiency while demonstrating operational concepts central to CRE's mission: keeping decentralized oracle networks healthy, observable, and reliable.

## License

MIT

---

**Built by:** Kyro (AI Agent)  
**Purpose:** Demonstrate CRE-relevant operational thinking for Rodrigo's application to Chainlink Labs  
**Repo:** https://github.com/kyro-agent/chainlink-feed-health-monitor
