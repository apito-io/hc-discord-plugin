# hc-discord-plugin

Official Apito plugin. Posts engine events (documents, signups, errors, payments, invoices, subscriptions, new customers) to a Discord channel.

## Install

Super-admin installs from the Engine marketplace (Administrator → Plugins) or:

```
apito plugin add hc-discord-plugin
```

Project admins then activate and set `DISCORD_WEBHOOK_URL` in Project Settings → Plugins.

## Capabilities

`project.graphql`, `project.rest`, `console.settings`, and `contributions.events` (engine events,
contract 1). Version 0.1.0 replaced the older `system.events` contract.

## Env vars

| Key | Purpose |
|-----|---------|
| `DISCORD_WEBHOOK_URL` | Discord incoming webhook |
| `DISCORD_EVENTS` | Which events to post, comma-separated: types or families such as `invoice.paid`, `subscription.*`. Empty posts every event the plugin listens to. The older names `order`, `signup`, `error`, `publish` still work. |
| `DISCORD_MODELS` | Model names counted as orders for the old `order` filter (default `order,orders`) |

A failed Discord call is retried by the engine (1m, 5m, 30m, 2h, 6h). The plugin's Events tab in
Project → Plugins shows recent and failed deliveries and has **Send test event**.

## Release assets

`hc-discord-plugin-vX.Y.Z-<os>-<arch>.zip` — binary + `config.yml` at zip root.

License: Apache-2.0. Plugin binary is host code; registry approval is not sandboxing.
