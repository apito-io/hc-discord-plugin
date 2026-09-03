package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func envFromArgs(args map[string]interface{}) map[string]string {
	out := map[string]string{}
	raw, _ := args["context_env_vars"].(map[string]interface{})
	for k, v := range raw {
		out[k] = fmt.Sprint(v)
	}
	return out
}

func eventAllowed(csv, event string) bool {
	if strings.TrimSpace(csv) == "" {
		return true
	}
	for _, part := range strings.Split(csv, ",") {
		if strings.EqualFold(strings.TrimSpace(part), event) {
			return true
		}
	}
	return false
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

func discordEmbed(event string, payload map[string]interface{}) map[string]interface{} {
	title := "Apito " + event
	body, _ := json.MarshalIndent(payload, "", "  ")
	if len(body) > 1800 {
		body = append(body[:1800], []byte("…")...)
	}
	color := 3447003
	switch event {
	case "error":
		color = 15158332
	case "signup":
		color = 3066993
	case "order":
		color = 15844367
	}
	return map[string]interface{}{
		"embeds": []interface{}{
			map[string]interface{}{
				"title":       title,
				"description": "```json\n" + string(body) + "\n```",
				"color":       color,
			},
		},
	}
}

func payloadFromArgs(args map[string]interface{}) map[string]interface{} {
	if p, ok := args["payload"].(map[string]interface{}); ok {
		return p
	}
	if p, ok := args["body_payload"].(map[string]interface{}); ok {
		return p
	}
	return map[string]interface{}{}
}

func eventFromArgs(args map[string]interface{}) string {
	if e, ok := args["event"].(string); ok {
		return e
	}
	if e, ok := args["body_event"].(string); ok {
		return e
	}
	return "publish"
}
