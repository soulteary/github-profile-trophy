package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulteary/github-profile-trophy/internal/common"
	"github.com/soulteary/github-profile-trophy/internal/fetchers"
)

func TestGenerateTrophyCardUsesCachedUserInfo(t *testing.T) {
	const username = "cached-card-fixture"
	common.SetUserInfoCache(username, fetchers.UserInfo{
		TotalCommits:      100,
		TotalRepositories: 5,
	})
	output := filepath.Join(t.TempDir(), "card.svg")
	params := map[string]string{
		"username": username,
		"margin-w": "5",
		"margin-h": "invalid",
		"no-bg":    "true",
		"no-frame": "invalid",
	}
	if err := GenerateTrophyCard(params, output); err != nil {
		t.Fatal(err)
	}
	svg, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "<svg") {
		t.Fatalf("expected an SVG trophy card, got %q", svg)
	}
}
