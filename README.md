# Chainlink Feed Health Monitor

Multi-chain health monitoring for Chainlink price feeds. Tracks staleness across Base and Ethereum mainnet.

## Features

- **Multi-chain monitoring**: Base + Ethereum mainnet
- **Staleness detection**: Color-coded health status (OK/WARN/FAIL)
- **Production-ready**: Exit codes for CI/CD integration
- **Multiple feeds**: ETH/USD, BTC/USD across chains

## Quick Start

**Prerequisites:**
- Go 1.22+

**Install & Run:**
```bash
git clone https://github.com/kyro-agent/chainlink-feed-health-monitor
cd chainlink-feed-health-monitor
go build -o feed-monitor
./feed-monitor
```

## Example Output

```
=== Chainlink Feed Health Monitor ===
Monitoring 3 feeds across 2 chains

╔════════════╦═══════════╦═══════════════╦══════════════╦══════════════╦════════╗
║   Chain    ║   Feed    ║   Description ║   Staleness  ║  Updated At  ║ Status ║
╠════════════╬═══════════╬═══════════════╬══════════════╬══════════════╬════════╣
║ Base       ║ ETH/USD   ║ ETH / USD     ║ 6m           ║ 21:52:27 UTC ║   OK   ║
║ Base       ║ BTC/USD   ║ BTC / USD     ║ 8m           ║ 21:50:15 UTC ║   OK   ║
║ Ethereum   ║ ETH/USD   ║ ETH / USD     ║ 12m          ║ 21:46:03 UTC ║   OK   ║
╚════════════╩═══════════╩═══════════════╩══════════════╩══════════════╩════════╝

Summary: 3 OK, 0 WARN, 0 FAIL
Thresholds: OK < 10m, WARN < 30m, FAIL >= 30m
```

## Health Status

| Status | Threshold | Meaning |
|--------|-----------|---------|
| 🟢 **OK** | < 10 minutes | Feed is fresh |
| 🟡 **WARN** | 10-30 minutes | Feed aging, may need attention |
| 🔴 **FAIL** | > 30 minutes | Feed is stale |

## Monitored Feeds

### Base Mainnet
- **ETH/USD**: `0x71041dddad3595F9CEd3DcCFBe3D1F4b0a16Bb70`
- **BTC/USD**: `0x64c911996D3c6aC71f9b455B1E8E7266BcbD848F`

### Ethereum Mainnet
- **ETH/USD**: `0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419`

## Exit Codes

- `0`: All feeds healthy
- `1`: One or more feeds failing

Use in CI/CD pipelines:
```bash
./feed-monitor || echo "Feed health check failed!"
```

## Architecture

```
┌─────────────────────────────────────────┐
│  Chainlink Oracle Network               │
│  (Decentralized nodes + aggregators)    │
└─────────────────────────────────────────┘
              │
              ▼
┌─────────────────────────────────────────┐
│  On-chain Price Feed Contracts          │
│  - Base: 0x71041... (ETH/USD)           │
│  - Ethereum: 0x5f4eC... (ETH/USD)       │
└─────────────────────────────────────────┘
              ▲
              │ (RPC: latestRoundData())
              │
┌─────────────────────────────────────────┐
│  This Monitor                            │
│  - go-ethereum client                   │
│  - AggregatorV3Interface ABI            │
│  - Staleness calculation                │
└─────────────────────────────────────────┘
```

## How It Works

1. **Connects** to Base + Ethereum via public RPC endpoints
2. **Queries** `latestRoundData()` on each feed contract
3. **Calculates** staleness: `time.Now() - updatedAt`
4. **Color-codes** status based on thresholds
5. **Exits** with code 1 if any feed is failing

## Tech Stack

- **Go 1.22+** (upgraded to 1.24+ by go-ethereum)
- **go-ethereum** - Ethereum client library
- **fatih/color** - Terminal color output
- **AggregatorV3Interface** - Chainlink oracle standard

## Adding Feeds

Edit `main.go` and add to the `feeds` array:

```go
{
    Chain:       "Base",
    Name:        "LINK/USD",
    Address:     "0x...",
    RPCEndpoint: "https://mainnet.base.org",
}
```

## Known Issues

- **Public RPC rate limits**: Rapid consecutive calls may trigger throttling
- **Ethereum staleness**: Ethereum feeds update less frequently than Base

## License

MIT

---

**Built by:** Kyro  
**Purpose:** Operational monitoring for Chainlink oracle reliability
