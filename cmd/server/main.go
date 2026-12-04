package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/soulteary/github-profile-trophy/internal/api"
	"github.com/soulteary/github-profile-trophy/internal/common"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		// .env file is optional
		log.Println("No .env file found, using environment variables")
	}

	// Initialize Redis if enabled
	common.InitRedis()

	// Check if running in CLI mode
	if len(os.Args) > 1 {
		if err := runCLI(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Set Gin mode
	if os.Getenv("NODE_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	r := gin.Default()

	// API routes
	r.GET("/", api.TrophyHandler)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Server running on port %s", port)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

type cliOptions struct {
	params     map[string]string
	outputPath string
}

func runCLI() error {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			printUsage()
			return nil
		}
	}
	options, err := parseCLIOptions(args)
	if err != nil {
		return err
	}
	// Generate trophy card
	return api.GenerateTrophyCard(options.params, options.outputPath)
}

func parseCLIOptions(args []string) (cliOptions, error) {
	if len(args) > 0 {
		first := args[0]
		if strings.HasPrefix(first, "/") || strings.HasPrefix(first, "?") {
			return parseCLIURL(first, args[1:])
		}
	}
	return parseCLIFlags(args)
}

func parseCLIURL(path string, args []string) (cliOptions, error) {
	if strings.HasPrefix(path, "?") {
		path = "/" + path
	}
	parsedURL, err := url.Parse(path)
	if err != nil {
		return cliOptions{}, fmt.Errorf("invalid URL: %v", err)
	}
	options := cliOptions{params: make(map[string]string)}
	for key, values := range parsedURL.Query() {
		if len(values) > 0 {
			options.params[key] = values[0]
		}
	}

	flagSet := flag.NewFlagSet("", flag.ContinueOnError)
	flagSet.StringVar(&options.outputPath, "output", "", "Output file path (default: stdout)")
	// The URL form uses the flag parser for the optional output argument.
	_ = flagSet.Parse(args)
	return options, nil
}

func parseCLIFlags(args []string) (cliOptions, error) {
	options := cliOptions{params: make(map[string]string)}
	for i := 0; i < len(args); i++ {
		arg, ok := strings.CutPrefix(args[i], "--")
		if !ok {
			if strings.HasPrefix(args[i], "-") {
				continue
			}
			return cliOptions{}, fmt.Errorf("unexpected positional argument: %s (use --key=value format or URL format)", args[i])
		}
		key, value, assigned := strings.Cut(arg, "=")
		if !assigned {
			value = "true"
			switch key {
			case "output":
				if i+1 >= len(args) {
					continue
				}
				i++
				value = args[i]
			default:
				if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
					i++
					value = args[i]
				}
			}
		}
		switch key {
		case "output":
			options.outputPath = value
		default:
			options.params[key] = value
		}
	}
	return options, nil
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage:
  %s [OPTIONS]                    # Start HTTP server
  %s "/?username=xxx&..."        # Generate card from URL
  %s --username=xxx [OPTIONS]     # Generate card with flags

URL Format:
  /?username=xxx&theme=gruvbox&column=7&margin-w=15&margin-h=15&title=AllSuperRank,MultiLanguage,Stars,Commits,Follower,Issues,PullRequest
  ?username=xxx&theme=gruvbox&column=7&margin-w=15&margin-h=15&title=AllSuperRank,MultiLanguage,Stars,Commits,Follower,Issues,PullRequest

Flag Format:
  --output=FILE                   # Output file path (default: stdout)
  --username=USER                 # GitHub username (required)
  --theme=THEME                  # Theme name (default: "default")
  --column=NUMBER                 # Maximum number of columns (default: 8)
  --row=NUMBER                    # Maximum number of rows (default: 3)
  --margin-w=NUMBER               # Horizontal margin between trophies (default: 0)
  --margin-h=NUMBER               # Vertical margin between trophies (default: 0)
  --title=TITLES                  # Filter by trophy titles (comma-separated, use - prefix to exclude)
  --rank=RANKS                    # Filter by ranks (comma-separated, use - prefix to exclude)
  --no-bg=BOOLEAN                 # Transparent background (default: false)
  --no-frame=BOOLEAN              # Hide frames (default: false)
  [other parameters...]           # Any other API parameters

Examples:
  %s "/?username=soulteary&theme=gruvbox&column=7&margin-w=15&margin-h=15&title=AllSuperRank,MultiLanguage,Stars,Commits,Follower,Issues,PullRequest" --output=trophy.svg
  %s --username=soulteary --theme=gruvbox --column=7 --margin-w=15 --margin-h=15 --title=AllSuperRank,MultiLanguage,Stars,Commits,Follower,Issues,PullRequest --output=trophy.svg
  %s "/?username=soulteary&theme=gruvbox" > trophy.svg

`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}
