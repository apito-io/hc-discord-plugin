# hc-discord-plugin

Official Apito plugin. Sends order, signup, error, and publish events to a Discord webhook.

## Install

Super-admin installs from the Engine marketplace (Administrator → Plugins) or:

```
apito plugin add hc-discord-plugin
```

Project admins then activate and set `DISCORD_WEBHOOK_URL` in Project Settings → Plugins.

## Capabilities

`project.graphql`, `project.rest`, `console.settings`, `system.events`

## Env vars

| Key | Purpose |
|-----|---------|
| `DISCORD_WEBHOOK_URL` | Discord incoming webhook |
| `DISCORD_EVENTS` | Comma list: `order,signup,error,publish` |
| `DISCORD_MODELS` | Model names that emit `order` events |

## Release assets

`hc-discord-plugin-vX.Y.Z-<os>-<arch>.zip` — binary + `config.yml` at zip root.

License: Apache-2.0. Plugin binary is host code; registry approval is not sandboxing.
