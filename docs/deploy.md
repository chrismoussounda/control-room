# Running it for good

## Start with the machine

```sh
bin/hub autostart on
bin/agent autostart on -projects C:/work
```

The flags after `on` are those of `serve` and of `connect`; `autostart off` takes it back. The binary runs from the folder it is in, so put it where it can stay.

| | Windows | Linux |
|---|---|---|
| How | at sign-in, without a window | systemd units of the user, `regie-hub` and `regie-agent` |
| Files and logs | `%AppData%\regie` | `~/.config/regie` |

- On Linux, `loginctl enable-linger` starts them with the machine, and `systemctl --user start regie-agent` at once.
- Claude Code is looked for in the `PATH` you had when you turned it on.
- One agent runs per config. `agent enrol` moves the running one to a new hub.

## Reach it from other devices

The hub and the agents never get a public port. Put the hub's machine and your devices in one Tailscale network, let Tailscale publish the hub's loopback port over HTTPS inside that network, and tell the hub the name people type, because passkeys are bound to it:

```sh
tailscale serve --bg 7420
bin/hub serve -url https://<machine>.<tailnet>.ts.net
```

Agents on other machines enrol with that same address. A passkey belongs to one address: one created on `localhost` does not sign in under the Tailscale name, so run `hub passkey` and create one there.

## Codes from the console

`hub enrol` and `hub passkey` print a one-time code, for a machine or for a new device, when no signed-in page is at hand.
