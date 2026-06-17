package flags

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"octovpn/internal/layers/router"
	"os"
	"regexp"
	"strings"
)

// Global variables to store command line flags
var (
	ConfigFile *string
	Debug      *bool
	Verbose    *bool
	LogFile    *string
	Help       *bool
	Example    *string
)

const (
	DefaultConfigFile = "config.json"
	TcpClient         = "tcpclient"
	TcpServer         = "tcpserver"
	UdpClient         = "udpclient"
	UdpServer         = "udpserver"
	Tun               = "tun"
	Tap               = "tap"
)

// Regex patterns for scanning mixed case strings
var (
	// Pattern to match Tun/TUN/tun variations
	TunPattern = `(?i)\btun\b`

	// Pattern to match Tap/TAP/tap variations
	TapPattern = `(?i)\btap\b`

	// Pattern to match Tcp/TCP/tcp variations
	TcpPattern = `(?i)\btcp\b`

	// Pattern to match Udp/UDP/udp variations
	UdpPattern = `(?i)\budp\b`

	// Pattern to match Client/CLIENT/client variations
	ClientPattern = `(?i)\bclient\b`

	// Pattern to match Server/SERVER/server variations
	ServerPattern = `(?i)\bserver\b`

	// Combined patterns for common combinations
	TcpClientPattern = `(?i)\btcp\s*client\b`
	TcpServerPattern = `(?i)\btcp\s*server\b`
	UdpClientPattern = `(?i)\budp\s*client\b`
	UdpServerPattern = `(?i)\budp\s*server\b`
)

// init function to define and parse command line flags
func init() {
	// Define flags
	ConfigFile = flag.String("config", DefaultConfigFile, "path to configuration file")
	Debug = flag.Bool("debug", false, "enable debug mode")
	Verbose = flag.Bool("verbose", false, "enable verbose logging")
	LogFile = flag.String("logfile", "", "path to log file (empty for stdout)")
	Help = flag.Bool("help", false, "show help message")
	Example = flag.String("example", "", "show example configuration JSON: Tap, Tun, TcpClient, TcpServer, UdpClient, UdpServer")

	if runningGoTest() {
		return
	}

	flag.Parse()

	// Show help if requested
	if *Help {
		flag.Usage()
		os.Exit(0)
	}

	// Show example if requested
	if *Example != "" {
		ShowExample(*Example)
		os.Exit(0)
	}

	// Log parsed values in debug mode
	if *Debug {
		log.Printf("Flags parsed - Config: %s, Debug: %t, Verbose: %t, LogFile: %s",
			*ConfigFile, *Debug, *Verbose, *LogFile)
	}
}

// GetConfigFile returns the config file path
func GetConfigFilePath() *string {
	return ConfigFile
}

// IsDebug returns true if debug mode is enabled
func IsDebug() bool {
	return *Debug
}

// IsVerbose returns true if verbose mode is enabled
func IsVerbose() bool {
	return *Verbose
}

// GetLogFile returns the log file path
func GetLogFile() string {
	return *LogFile
}

// IsHelp returns true if help was requested
func IsHelp() bool {
	return *Help
}

func ShowExample(example string) {
	// Use regex patterns to match example types
	if matched, _ := regexp.MatchString(TcpClientPattern, example); matched {
		printRouterConfig(router.DefaultRouterTcpClientConfig())
	} else if matched, _ := regexp.MatchString(TcpServerPattern, example); matched {
		printRouterConfig(router.DefaultRouterTcpListenConfig())
	} else if matched, _ := regexp.MatchString(UdpClientPattern, example); matched {
		// printRouterConfig(router.DefaultRouterUdpClientConfig())
	} else if matched, _ := regexp.MatchString(UdpServerPattern, example); matched {
		// printRouterConfig(router.DefaultRouterUdpServerConfig())
	} else if matched, _ := regexp.MatchString(TunPattern, example); matched {
		printRouterConfig(router.DefaultRouterTunConfig())
	} else if matched, _ := regexp.MatchString(TapPattern, example); matched {
		printRouterConfig(router.DefaultRouterTapConfig())
	} else {
		fmt.Println("Invalid example type: '", example, "'")
	}
}

// printRouterConfig prints the router configuration to stdout
func printRouterConfig(cfg *router.RouterConfig) {
	fmt.Println()
	jsonData, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling config: %v\n", err)
		return
	}
	fmt.Println(string(jsonData))
	fmt.Println()
}

func runningGoTest() bool {
	if strings.HasSuffix(os.Args[0], ".test") {
		return true
	}
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-test.") {
			return true
		}
	}
	return false
}
