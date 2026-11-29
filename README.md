# ping-groups

A Discord bot for short-lived ping groups. `/ping create` opens a form (name,
description, duration, slots); the bot makes a mentionable role with no
permissions and posts a card with Join, Leave, Ping now, End and a reminder
select. When the group ends the role is deleted and the card greys out.

- Durations: 1h, 3h, tonight (02:00 America/New_York), 24h or custom (15m to 72h).
- End: the creator, or anyone with Manage Messages.
- Creation is refused once a server has 240 roles (Discord caps at 250).
- Gateway intent: Guilds only. Permissions: View Channel, Send Messages,
  Manage Roles (`268438528`). The bot's role must sit above the group roles.

## Setup

1. Create an application at discord.com/developers, add a bot, copy its token.
   Leave the privileged intents off.
2. Invite it:
   `https://discord.com/oauth2/authorize?client_id=<APP_ID>&scope=bot+applications.commands&permissions=268438528`

## NixOS

```nix
{
  inputs.ping-groups.url = "github:desocketed/ping-groups";
  # in a module:
  imports = [ inputs.ping-groups.nixosModules.default ];
  services.ping-groups.enable = true;
}
```

The service stays off until `/etc/ping-groups/token` exists (mode 0600, root);
creating the file starts it. State lives in `/var/lib/ping-groups/state.json`.
An optional `/etc/ping-groups/config.toml` takes `log_level`, `token_file` and
`data_path`.

## Development

```sh
nix develop
go test ./...
go vet ./... && staticcheck ./...
```

## License

Public domain, see `LICENSE`.
