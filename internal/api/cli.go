package api

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/soulteary/github-profile-trophy/internal/cards"
	"github.com/soulteary/github-profile-trophy/internal/common"
	"github.com/soulteary/github-profile-trophy/internal/fetchers"
	"github.com/soulteary/github-profile-trophy/internal/themes"
)

// writeOutput writes SVG content to file or stdout
func writeOutput(content, outputPath string) error {
	if outputPath == "" {
		_, err := os.Stdout.WriteString(content)
		return err
	}
	return os.WriteFile(outputPath, []byte(content), 0644)
}

// getParam gets a parameter from map with default value
func getParam(params map[string]string, key, defaultValue string) string {
	if val, ok := params[key]; ok && val != "" {
		return val
	}
	return defaultValue
}

func getNumberParam(params map[string]string, key string, fallback int) int {
	raw := getParam(params, key, "")
	if raw == "" {
		return fallback
	}
	queryParams := common.NewParams(key + "=" + raw)
	return queryParams.GetNumberValue(key, fallback)
}

func getBooleanParam(params map[string]string, key string, fallback bool) bool {
	if raw := getParam(params, key, ""); raw != "" {
		if parsed := common.ParseBoolean(raw); parsed != nil {
			return *parsed
		}
	}
	return fallback
}

// GenerateTrophyCard generates trophy card from parameters
func GenerateTrophyCard(params map[string]string, outputPath string) error {
	username := getParam(params, "username", "")
	if username == "" {
		return fmt.Errorf("username is a required parameter")
	}

	// Get theme
	themeParam := getParam(params, "theme", "default")
	theme := themes.GetTheme(themeParam)

	row := getNumberParam(params, "row", common.DefaultMaxRow)
	column := getNumberParam(params, "column", common.DefaultMaxColumn)
	marginWidth := getNumberParam(params, "margin-w", common.DefaultMarginW)
	marginHeight := getNumberParam(params, "margin-h", common.DefaultMarginH)
	noBackground := getBooleanParam(params, "no-bg", common.DefaultNoBackground)
	noFrame := getBooleanParam(params, "no-frame", common.DefaultNoFrame)

	// Parse title and rank parameters
	titleStr := getParam(params, "title", "")
	var titles []string
	if titleStr != "" {
		// Use common.NewParams to parse comma-separated values
		queryParams := common.NewParams("title=" + titleStr)
		titles = queryParams.GetAll("title")
	}

	rankStr := getParam(params, "rank", "")
	var ranks []string
	if rankStr != "" {
		// Use common.NewParams to parse comma-separated values
		queryParams := common.NewParams("rank=" + rankStr)
		ranks = queryParams.GetAll("rank")
	}

	// Try to get from cache
	var userInfo *fetchers.UserInfo
	if cachedData, found := common.GetUserInfoCache(username); found {
		// Unmarshal cached data
		var cachedInfo fetchers.UserInfo
		if err := json.Unmarshal(cachedData, &cachedInfo); err == nil {
			userInfo = &cachedInfo
		}
	}

	if userInfo == nil {
		// Fetch from GitHub API
		client := fetchers.NewGitHubClient()
		info, err := client.RequestUserInfo(username)
		if err != nil {
			if customErr, ok := err.(*common.CustomError); ok {
				if customErr.Type == common.ErrorTypeNotFound {
					return fmt.Errorf("User '%s' not found", username)
				}
			}
			return fmt.Errorf("Failed to fetch user data: %v", err)
		}
		userInfo = &info
		common.SetUserInfoCache(username, userInfo)
	}

	// Create and render card
	card := cards.NewCard(
		titles,
		ranks,
		column,
		row,
		common.DefaultPanelSize,
		marginWidth,
		marginHeight,
		noBackground,
		noFrame,
	)

	svg := card.Render(*userInfo, theme)
	if svg == "" {
		return fmt.Errorf("Failed to generate trophy card for user %s", username)
	}

	return writeOutput(svg, outputPath)
}
