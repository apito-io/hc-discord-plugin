package main

import (
	"testing"

	sdk "github.com/apito-io/go-apito-plugin-sdk"
)

func ev(t string, data map[string]interface{}) sdk.Event {
	if data == nil {
		data = map[string]interface{}{}
	}
	return sdk.Event{Type: t, Data: data}
}

func TestEventAllowedNewNames(t *testing.T) {
	if !eventAllowed("", "", ev("invoice.paid", nil)) {
		t.Fatal("empty allows all")
	}
	if !eventAllowed("invoice.*,user.signed_up", "", ev("invoice.paid", nil)) {
		t.Fatal("family")
	}
	if eventAllowed("invoice.paid", "", ev("invoice.issued", nil)) {
		t.Fatal("exact type only")
	}
}

func TestEventAllowedOldNames(t *testing.T) {
	doc := ev("document.created", map[string]interface{}{"model": "Order"})
	patient := ev("document.updated", map[string]interface{}{"model": "patient"})
	if !eventAllowed("order", "order,invoice", doc) {
		t.Fatal("order on an order model")
	}
	if eventAllowed("order", "order,invoice", patient) {
		t.Fatal("order filter skips other models")
	}
	if !eventAllowed("publish", "order", patient) {
		t.Fatal("publish is any document change")
	}
	if !eventAllowed("order,signup,error,publish", "order", ev("user.signed_up", nil)) || !eventAllowed("error", "", ev("error.raised", nil)) {
		t.Fatal("signup and error")
	}
	if eventAllowed("order,signup,error,publish", "order", ev("invoice.paid", nil)) {
		t.Fatal("old default must not start posting invoices")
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
	got := discordEmbed(sdk.Event{Type: "invoice.paid", ProjectID: "p1", TenantID: "t1", Data: map[string]interface{}{"amount": 1999.0, "currency": "BDT"}})
	embeds, ok := got["embeds"].([]interface{})
	if !ok || len(embeds) != 1 {
		t.Fatalf("got %#v", got)
	}
	e := embeds[0].(map[string]interface{})
	if e["title"] != "Invoice paid: BDT 1999" {
		t.Fatalf("title %v", e["title"])
	}
}
