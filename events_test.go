package main

import "testing"

func TestEventAllowed(t *testing.T) {
	if !eventAllowed("", "signup") {
		t.Fatal("empty allows all")
	}
	if !eventAllowed("order,signup", "signup") {
		t.Fatal("signup listed")
	}
	if eventAllowed("order,publish", "error") {
		t.Fatal("error not listed")
	}
}

func TestModelAllowed(t *testing.T) {
	if !modelAllowed("order,invoice", "Order") {
		t.Fatal("case insensitive")
	}
	if modelAllowed("order", "patient") {
		t.Fatal("patient not listed")
	}
}

func TestDiscordEmbed(t *testing.T) {
	got := discordEmbed("error", map[string]interface{}{"source": "mutation"})
	embeds, ok := got["embeds"].([]interface{})
	if !ok || len(embeds) != 1 {
		t.Fatalf("got %#v", got)
	}
}
