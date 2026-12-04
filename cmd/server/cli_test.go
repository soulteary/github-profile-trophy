package main

import "testing"

func TestParseCLIOptions(t *testing.T) {
	options, err := parseCLIOptions([]string{"?username=alice&username=bob", "--output=card.svg"})
	if err != nil {
		t.Fatal(err)
	}
	if options.params["username"] != "alice" || options.outputPath != "card.svg" {
		t.Fatalf("unexpected URL options: %+v", options)
	}

	options, err = parseCLIOptions([]string{"--username", "alice", "--show-icons", "--output", "card.svg"})
	if err != nil {
		t.Fatal(err)
	}
	if options.params["username"] != "alice" || options.params["show-icons"] != "true" || options.outputPath != "card.svg" {
		t.Fatalf("unexpected flag options: %+v", options)
	}
	if _, err := parseCLIOptions([]string{"unexpected"}); err == nil {
		t.Fatal("expected error for an unexpected positional argument")
	}
}
