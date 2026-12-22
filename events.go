package main

import (
	"encoding/json"
	"fmt"
	"strings"

	sdk "github.com/apito-io/go-apito-plugin-sdk"
)

func envFromArgs(args map[string]interface{}) map[string]string {
	out := map[string]string{}
	raw, _ := args["context_env_vars"].(map[string]interface{})
	for k, v := range raw {
		out[k] = fmt.Sprint(v)
	}
	return out
}

func splitCSV(csv string) []string {
	var out []string
	for _, part := range strings.Split(csv, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// eventAllowed applies DISCORD_EVENTS to an event. Empty allows everything. Entries are event
// types or families (invoice.*); the older names keep working: publish = any document change,
// order = a document change on a model in DISCORD_MODELS, signup = user.signed_up, error = error.raised.
func eventAllowed(eventsCSV, modelsCSV string, evt sdk.Event) bool {
	filters := splitCSV(eventsCSV)
	if len(filters) == 0 {
		return true
	}
	isDoc := strings.HasPrefix(evt.Type, "document.")
	for _, f := range filters {
		switch strings.ToLower(f) {
		case "publish":
			if isDoc {
				return true
			}
		case "order":
			if isDoc && modelAllowed(orderModels(modelsCSV), evt.String("model")) {
				return true
			}
		case "signup":
			if evt.Type == "user.signed_up" {
				return true
			}
		case "error":
			if evt.Type == "error.raised" {
				return true
			}
		default:
			if sdk.MatchEvent(f, evt.Type) {
				return true
			}
		}
	}
	return false
}

// orderModels is DISCORD_MODELS, or the usual order model names when it is empty.
func orderModels(csv string) string {
	if strings.TrimSpace(csv) == "" {
		return "order,orders"
	}
	return csv
}

func modelAllowed(csv, model string) bool {
	if strings.TrimSpace(csv) == "" {
		return true
	}
	for _, part := range strings.Split(csv, ",") {
		if strings.EqualFold(strings.TrimSpace(part), model) {
			return true
		}
	}
	return false
}

// eventTitle is the embed title, in plain words.
func eventTitle(evt sdk.Event) string {
	switch evt.Type {
	case "document.created", "document.updated", "document.deleted":
		verb := strings.TrimPrefix(evt.Type, "document.")
		if m := evt.String("model"); m != "" {
			return fmt.Sprintf("%s %s", m, verb)
		}
		return "Document " + verb
	case "user.signed_up":
		return "New signup"
	case "error.raised":
		return "Error"
	case "invoice.paid":
		return fmt.Sprintf("Invoice paid: %s %v", evt.String("currency"), money(evt.Float("amount")))
	case "invoice.issued":
		return fmt.Sprintf("Invoice issued: %s %v", evt.String("currency"), money(evt.Float("amount")))
	case "invoice.reversed":
		return "Invoice reversed"
	case "subscription.expired":
		return "Subscription expired"
	case "subscription.started":
		return "Subscription started"
	case "subscription.trial_started":
		return "Trial started"
	case "subscription.trial_converted":
		return "Trial converted to paid"
	case "tenant.created":
		return "New customer"
	case "test.ping":
		return "Test event from Apito"
	}
	return evt.Type
}

func money(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%.2f", v)
}

func eventColor(t string) int {
	switch {
	case t == "error.raised" || t == "invoice.reversed" || t == "subscription.expired":
		return 15158332 // red
	case t == "user.signed_up" || t == "invoice.paid" || t == "tenant.created" || strings.HasPrefix(t, "subscription."):
		return 3066993 // green
	case strings.HasPrefix(t, "document."):
		return 15844367 // gold
	}
	return 3447003 // blue
}

func discordEmbed(evt sdk.Event) map[string]interface{} {
	body, _ := json.MarshalIndent(evt.Data, "", "  ")
	if len(body) > 1800 {
		body = append(body[:1800], []byte("…")...)
	}
	embed := map[string]interface{}{
		"title":       eventTitle(evt),
		"description": "```json\n" + string(body) + "\n```",
		"color":       eventColor(evt.Type),
	}
	var fields []interface{}
	if evt.ProjectID != "" {
		fields = append(fields, map[string]interface{}{"name": "Project", "value": evt.ProjectID, "inline": true})
	}
	if evt.TenantID != "" {
		fields = append(fields, map[string]interface{}{"name": "Customer", "value": evt.TenantID, "inline": true})
	}
	if len(fields) > 0 {
		embed["fields"] = fields
	}
	if evt.OccurredAt != "" {
		embed["timestamp"] = evt.OccurredAt
	}
	embed["footer"] = map[string]interface{}{"text": evt.Type}
	return map[string]interface{}{"embeds": []interface{}{embed}}
}
