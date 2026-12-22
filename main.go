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
	plugin := sdk.Init("hc-discord-plugin", "0.1.0", "")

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

	// Engine events (contributions.events in config.yml).
	plugin.OnEvent(onEvent)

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
	if err := postDiscord(url, discordEmbed(sdk.Event{Type: "test.ping", Data: map[string]interface{}{"message": msg}})); err != nil {
		return map[string]interface{}{"ok": false, "error": err.Error()}, nil
	}
	return map[string]interface{}{"ok": true}, nil
}

// onEvent posts one engine event. An error makes the engine try again later, so a Discord outage
// does not lose events; a missing webhook or a filtered event is not an error.
func onEvent(ctx context.Context, evt sdk.Event) error {
	env := sdk.EnvFromContext(ctx)
	url := env["DISCORD_WEBHOOK_URL"]
	if url == "" {
		if evt.IsTest() {
			return fmt.Errorf("DISCORD_WEBHOOK_URL is not set")
		}
		return nil
	}
	if !evt.IsTest() && !eventAllowed(env["DISCORD_EVENTS"], env["DISCORD_MODELS"], evt) {
		return nil
	}
	return postDiscord(url, discordEmbed(evt))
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
