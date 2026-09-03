package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	sdk "github.com/apito-io/go-apito-plugin-sdk"
)

func main() {
	plugin := sdk.Init("hc-discord-plugin", "0.0.1", "")

	plugin.RegisterMutation("sendDiscordMessage",
		sdk.FieldWithArgs("String", "Send a Discord webhook message", map[string]interface{}{
			"message": sdk.NonNullArg("String", "Message text"),
		}),
		sendDiscordMessageResolver,
	)

	plugin.RegisterRESTAPI(
		sdk.POSTEndpoint("/test", "Send a sample Discord embed").
			WithRequestSchema(sdk.ObjectSchema(map[string]interface{}{
				"message": sdk.StringSchema("Optional test message"),
			})).
			WithResponseSchema(sdk.ObjectSchema(map[string]interface{}{
				"ok": sdk.BooleanSchema("Whether Discord accepted the webhook"),
			})).
			Build(),
		testRESTHandler,
	)

	plugin.RegisterFunction("event_sink", eventSink)

	plugin.Serve()
}

func sendDiscordMessageResolver(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	env := envFromArgs(args)
	url := env["DISCORD_WEBHOOK_URL"]
	if url == "" {
		return nil, fmt.Errorf("DISCORD_WEBHOOK_URL is not set")
	}
	msg, _ := args["message"].(string)
	if err := postDiscord(url, map[string]interface{}{"content": msg}); err != nil {
		return nil, err
	}
	return "sent", nil
}

func testRESTHandler(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	env := envFromArgs(args)
	url := env["DISCORD_WEBHOOK_URL"]
	if url == "" {
		return map[string]interface{}{"ok": false, "error": "DISCORD_WEBHOOK_URL is not set"}, nil
	}
	msg, _ := args["body_message"].(string)
	if msg == "" {
		msg = "Apito Discord plugin test"
	}
	if err := postDiscord(url, discordEmbed("publish", map[string]interface{}{"message": msg})); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}, nil
	}
	return map[string]interface{}{"ok": true}, nil
}

func eventSink(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	env := envFromArgs(args)
	url := env["DISCORD_WEBHOOK_URL"]
	if url == "" {
		return map[string]interface{}{"ok": false, "skipped": "no webhook"}, nil
	}
	event := eventFromArgs(args)
	if !eventAllowed(env["DISCORD_EVENTS"], event) {
		return map[string]interface{}{"ok": true, "skipped": "event filtered"}, nil
	}
	payload := payloadFromArgs(args)
	if event == "order" || event == "publish" {
		model, _ := payload["model"].(string)
		if model != "" && !modelAllowed(env["DISCORD_MODELS"], model) && event == "order" {
			return map[string]interface{}{"ok": true, "skipped": "model filtered"}, nil
		}
	}
	if err := postDiscord(url, discordEmbed(event, payload)); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}, nil
	}
	return map[string]interface{}{"ok": true}, nil
}

func postDiscord(webhookURL string, body map[string]interface{}) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, webhookURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("discord webhook HTTP %d", resp.StatusCode)
	}
	return nil
}
