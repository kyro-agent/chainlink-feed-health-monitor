package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

// Feed represents a Chainlink price feed to monitor
type Feed struct {
	Chain       string
	Name        string
	Address     string
	RPCEndpoint string
	// Heartbeat is the expected maximum update interval for this feed.
	// If 0, defaults to WARNThreshold. Set to the feed's actual Chainlink
	// heartbeat (e.g. 24h for USDC/USD stablecoins).
	Heartbeat time.Duration
}

// FeedHealth represents the health status of a feed
type FeedHealth struct {
	Feed        Feed
	RoundID     *big.Int
	Answer      *big.Int
	Decimals    uint8
	UpdatedAt   time.Time
	Staleness   time.Duration
	Status      string // OK, WARN, FAIL
	Description string
	Error       error
}

// AggregatorV3Interface ABI
const aggregatorV3InterfaceABI = `[
	{
		"inputs": [],
		"name": "decimals",
		"outputs": [{"internalType": "uint8", "name": "", "type": "uint8"}],
		"stateMutability": "view",
		"type": "function"
	},
	{
		"inputs": [],
		"name": "description",
		"outputs": [{"internalType": "string", "name": "", "type": "string"}],
		"stateMutability": "view",
		"type": "function"
	},
	{
		"inputs": [],
		"name": "latestRoundData",
		"outputs": [
			{"internalType": "uint80", "name": "roundId", "type": "uint80"},
			{"internalType": "int256", "name": "answer", "type": "int256"},
			{"internalType": "uint256", "name": "startedAt", "type": "uint256"},
			{"internalType": "uint256", "name": "updatedAt", "type": "uint256"},
			{"internalType": "uint80", "name": "answeredInRound", "type": "uint80"}
		],
		"stateMutability": "view",
		"type": "function"
	}
]`

// Staleness thresholds
const (
	OKThreshold   = 10 * time.Minute
	WARNThreshold = 30 * time.Minute
	RPCTimeout    = 30 * time.Second
)

// L2 Sequencer Uptime Feed address on Base
const BaseSequencerUptimeFeed = "0xBCF85224fc0756B9Fa45aA7892530B47e10b6433"

// Feeds to monitor — populated in initFeeds() after .env is loaded
var feeds []Feed

func initFeeds() {
	feeds = []Feed{
		{
			Chain:       "Base",
			Name:        "ETH/USD",
			Address:     "0x71041dddad3595F9CEd3DcCFBe3D1F4b0a16Bb70",
			RPCEndpoint: getEnvOrDefault("BASE_RPC_URL", "https://mainnet.base.org"),
		},
		{
			Chain:       "Base",
			Name:        "USDC/USD",
			Address:     "0x7e860098F58bBFC8648a4311b374B1D669a2bc6B",
			RPCEndpoint: getEnvOrDefault("BASE_RPC_URL", "https://mainnet.base.org"),
			Heartbeat:   24 * time.Hour, // Stablecoin: Chainlink updates every 24h or 0.5% deviation
		},
		{
			Chain:       "Ethereum",
			Name:        "ETH/USD",
			Address:     "0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419",
			RPCEndpoint: getEnvOrDefault("ETH_RPC_URL", "https://eth.llamarpc.com"),
		},
		{
			Chain:       "Ethereum",
			Name:        "BTC/USD",
			Address:     "0xF4030086522a5bEEa4988F8cA5B36dbC97BeE88c",
			RPCEndpoint: getEnvOrDefault("ETH_RPC_URL", "https://eth.llamarpc.com"),
		},
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	// Load .env file if present (ignored if missing)
	_ = godotenv.Load()
	initFeeds()

	fmt.Println("=== Chainlink Feed Health Monitor ===")
	fmt.Printf("Monitoring %d feeds across %d chains\n\n", len(feeds), 2)

	// Check Base L2 sequencer uptime before checking Base feeds
	baseSequencerDown := false
	if hasBaseFeeds() {
		fmt.Println("Checking Base L2 Sequencer Uptime Feed...")
		sequencerDown, err := checkBaseSequencerUptime()
		if err != nil {
			fmt.Printf("Warning: Failed to check Base sequencer uptime: %v\n", err)
		} else if sequencerDown {
			baseSequencerDown = true
			fmt.Println("⚠️  Base L2 Sequencer is DOWN - all Base feeds will be marked as FAIL")
		} else {
			fmt.Println("✓ Base L2 Sequencer is UP")
		}
		fmt.Println()
	}

	// Use goroutines and WaitGroup for parallel feed checks
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]FeedHealth, 0, len(feeds))
	hasFailures := false

	for _, feed := range feeds {
		wg.Add(1)
		go func(f Feed) {
			defer wg.Done()

			var health FeedHealth
			// If Base sequencer is down, mark all Base feeds as FAIL
			if f.Chain == "Base" && baseSequencerDown {
				health = FeedHealth{
					Feed:   f,
					Status: "FAIL",
					Error:  fmt.Errorf("Base L2 sequencer is down"),
				}
			} else {
				health = checkFeedHealth(f)
			}

			mu.Lock()
			results = append(results, health)
			if health.Status == "FAIL" {
				hasFailures = true
			}
			mu.Unlock()
		}(feed)
	}

	wg.Wait()

	// Print results table
	printHealthTable(results)

	// Exit with error code if any failures
	if hasFailures {
		os.Exit(1)
	}
}

func hasBaseFeeds() bool {
	for _, feed := range feeds {
		if feed.Chain == "Base" {
			return true
		}
	}
	return false
}

func checkBaseSequencerUptime() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), RPCTimeout)
	defer cancel()

	// Connect to Base RPC
	baseRPC := getEnvOrDefault("BASE_RPC_URL", "https://mainnet.base.org")
	client, err := ethclient.DialContext(ctx, baseRPC)
	if err != nil {
		return false, fmt.Errorf("RPC connection failed: %w", err)
	}
	defer client.Close()

	// Parse contract address and ABI
	feedAddress := common.HexToAddress(BaseSequencerUptimeFeed)
	contractABI, err := abi.JSON(strings.NewReader(aggregatorV3InterfaceABI))
	if err != nil {
		return false, fmt.Errorf("ABI parse failed: %w", err)
	}

	// Get latest round data
	roundData, err := callContract(ctx, client, feedAddress, contractABI, "latestRoundData")
	if err != nil {
		return false, fmt.Errorf("latestRoundData() failed: %w", err)
	}

	answer := roundData[1].(*big.Int)
	// If answer != 0, sequencer is down
	return answer.Cmp(big.NewInt(0)) != 0, nil
}

func checkFeedHealth(feed Feed) FeedHealth {
	health := FeedHealth{Feed: feed}

	ctx, cancel := context.WithTimeout(context.Background(), RPCTimeout)
	defer cancel()

	// Connect to chain
	client, err := ethclient.DialContext(ctx, feed.RPCEndpoint)
	if err != nil {
		health.Error = fmt.Errorf("RPC connection failed: %w", err)
		health.Status = "FAIL"
		return health
	}
	defer client.Close()

	// Parse contract address and ABI
	feedAddress := common.HexToAddress(feed.Address)
	contractABI, err := abi.JSON(strings.NewReader(aggregatorV3InterfaceABI))
	if err != nil {
		health.Error = fmt.Errorf("ABI parse failed: %w", err)
		health.Status = "FAIL"
		return health
	}

	// Get description
	descResult, err := callContract(ctx, client, feedAddress, contractABI, "description")
	if err != nil {
		health.Error = fmt.Errorf("description() failed: %w", err)
		health.Status = "FAIL"
		return health
	}
	health.Description = descResult[0].(string)

	// Get decimals
	decimalsResult, err := callContract(ctx, client, feedAddress, contractABI, "decimals")
	if err != nil {
		health.Error = fmt.Errorf("decimals() failed: %w", err)
		health.Status = "FAIL"
		return health
	}
	health.Decimals = decimalsResult[0].(uint8)

	// Get latest round data
	roundData, err := callContract(ctx, client, feedAddress, contractABI, "latestRoundData")
	if err != nil {
		health.Error = fmt.Errorf("latestRoundData() failed: %w", err)
		health.Status = "FAIL"
		return health
	}

	health.RoundID = roundData[0].(*big.Int)
	health.Answer = roundData[1].(*big.Int)
	updatedAtTimestamp := roundData[3].(*big.Int)
	answeredInRound := roundData[4].(*big.Int)
	health.UpdatedAt = time.Unix(updatedAtTimestamp.Int64(), 0)

	// Validate answer is positive
	if health.Answer.Cmp(big.NewInt(0)) <= 0 {
		health.Error = fmt.Errorf("invalid price")
		health.Status = "FAIL"
		return health
	}

	// Check for stale data: answeredInRound should be >= roundId
	if answeredInRound.Cmp(health.RoundID) < 0 {
		health.Error = fmt.Errorf("stale data: answeredInRound < roundId")
		health.Status = "FAIL"
		return health
	}

	// Calculate staleness
	health.Staleness = time.Since(health.UpdatedAt)

	// Determine status based on staleness.
	// Use feed-specific heartbeat if set; otherwise fall back to global thresholds.
	warnThreshold := WARNThreshold
	if feed.Heartbeat > 0 {
		// WARN at 90% of heartbeat, FAIL at 110% (allows for minor delays)
		warnThreshold = time.Duration(float64(feed.Heartbeat) * 0.9)
		failThreshold := time.Duration(float64(feed.Heartbeat) * 1.1)
		if health.Staleness < OKThreshold {
			health.Status = "OK"
		} else if health.Staleness < warnThreshold {
			health.Status = "OK"
		} else if health.Staleness < failThreshold {
			health.Status = "WARN"
		} else {
			health.Status = "FAIL"
		}
	} else {
		if health.Staleness < OKThreshold {
			health.Status = "OK"
		} else if health.Staleness < warnThreshold {
			health.Status = "WARN"
		} else {
			health.Status = "FAIL"
		}
	}

	return health
}

func callContract(ctx context.Context, client *ethclient.Client, address common.Address, contractABI abi.ABI, method string, args ...interface{}) ([]interface{}, error) {
	data, err := contractABI.Pack(method, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to pack data: %w", err)
	}

	msg := ethereum.CallMsg{
		To:   &address,
		Data: data,
	}

	result, err := client.CallContract(ctx, msg, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call contract: %w", err)
	}

	values, err := contractABI.Unpack(method, result)
	if err != nil {
		return nil, fmt.Errorf("failed to unpack result: %w", err)
	}

	return values, nil
}

func printHealthTable(results []FeedHealth) {
	// Color printers
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()

	// Table header
	fmt.Println("╔════════════╦═══════════╦═══════════════╦══════════════╦══════════════╦════════╗")
	fmt.Println("║   Chain    ║   Feed    ║   Description ║   Staleness  ║  Updated At  ║ Status ║")
	fmt.Println("╠════════════╬═══════════╬═══════════════╬══════════════╬══════════════╬════════╣")

	for _, health := range results {
		chain := fmt.Sprintf("%-10s", health.Feed.Chain)
		feedName := fmt.Sprintf("%-9s", health.Feed.Name)

		var description string
		if health.Error != nil {
			description = fmt.Sprintf("%-13s", "ERROR")
		} else {
			description = fmt.Sprintf("%-13s", truncate(health.Description, 13))
		}

		var staleness string
		if health.Error != nil {
			staleness = fmt.Sprintf("%-12s", "N/A")
		} else {
			staleness = fmt.Sprintf("%-12s", formatDuration(health.Staleness))
		}

		var updatedAt string
		if health.Error != nil {
			updatedAt = fmt.Sprintf("%-12s", "N/A")
		} else {
			updatedAt = fmt.Sprintf("%-12s", health.UpdatedAt.Format("15:04:05 MST"))
		}

		var status string
		switch health.Status {
		case "OK":
			status = green("  OK  ")
		case "WARN":
			status = yellow(" WARN ")
		case "FAIL":
			status = red(" FAIL ")
		default:
			status = "UNKNOWN"
		}

		fmt.Printf("║ %s ║ %s ║ %s ║ %s ║ %s ║ %s ║\n",
			chain, feedName, description, staleness, updatedAt, status)

		// Print error details if present
		if health.Error != nil {
			fmt.Printf("║            ║           ║ Error: %-54s ║\n",
				truncate(health.Error.Error(), 54))
		}
	}

	fmt.Println("╚════════════╩═══════════╩═══════════════╩══════════════╩══════════════╩════════╝")

	// Summary
	okCount := 0
	warnCount := 0
	failCount := 0

	for _, health := range results {
		switch health.Status {
		case "OK":
			okCount++
		case "WARN":
			warnCount++
		case "FAIL":
			failCount++
		}
	}

	fmt.Printf("\nSummary: %s OK, %s WARN, %s FAIL\n",
		green(fmt.Sprintf("%d", okCount)),
		yellow(fmt.Sprintf("%d", warnCount)),
		red(fmt.Sprintf("%d", failCount)))

	fmt.Printf("Thresholds: OK < %s, WARN < %s, FAIL >= %s\n",
		formatDuration(OKThreshold),
		formatDuration(WARNThreshold),
		formatDuration(WARNThreshold))
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
