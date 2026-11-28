# shader-scout

Sends a notification via Discord bot whenever it detects a shader that you don't own is at Ada or available for bright dust. 

## Usage

```
shader-scout [-config PATH] [--ignore] [--auth-only] [--test-message]
```

- `--config` — path to the TOML config (default `./config.toml`). A template is
  written and the program exits if the file doesn't exist yet.
- `--auth-only` — run the OAuth flow, save the tokens, exit.
- `--test-message` — send a Discord DM to verify the bot token + user ID, no
  Bungie calls.
- `--ignore` — mute shaders, see below.

## Ignoring shaders

Some shaders you just don't want to be told about, ever. Run:

```
shader-scout --ignore
```

That does the normal scout check, then writes every unowned shader it found into
`[shaders].ignore` in your config and exits — no Discord message is sent, so the
flag works even without a working bot token.

Only shaders the tool reports as **unowned** can end up on the list. A shader
that's already collected account-wide (Collections UI) or still sitting in your
inventory/vault never becomes an alert, so `--ignore` has nothing to write for
it. The one exception: legacy shaders with no collectible entry can't be marked
as collected, so they always alert and are always eligible to be muted.

```toml
[shaders]
[[shaders.ignore]]
item_hash = 2640469514
name = 'Tonic Chrome'
```

Matching is on `item_hash`; `name` is only there so the file stays readable.
Re-running `--ignore` is idempotent — already-muted shaders aren't re-added and
the config is left untouched when there's nothing new to mute.

On later runs, ignored shaders are still reported on stdout but never sent:

```
INFO: Seen, but ignored (on ignore list): Tonic Chrome at Eververse Bright Dust Shaders
INFO: No new shaders to notify — everything found is on the ignore list.
```

To un-mute a shader, delete its `[[shaders.ignore]]` block by hand.

Vibed to hell.
