# hyprset

Settings CLI (and maybe gui in the future) for hyprland.

## Supported environemnts

Any hyprland system, as long as it uses the newer hyprland Lua config (> v0.55) and the config
is in the defualt location (~/.config/hypr/hyprland.lua) - customizable path coming soon.

## Installation

To install hyprset, follow the steps below.

### 1. Download binary

One line script (downloads binary and puts it in /usr/local/bin):

```bash
bash -c "curl -fsSL https://github.com/martinpetrdev/hyprset/releases/latest/download/hyprset -o /usr/local/bin/hyprset && chmod +x /usr/local/bin/hyprset"
```

> [!NOTE]
> You may need to add `sudo` in front of the command, if you don't have write access to `/usr/local/bin`.

Go:

```bash
go install github.com/martinpetrdev/hyprset
```

### 2. Register in hyprland config

Add the following line to the end of your hyprland config (`~/.config/hypr/hyprland.lua`):

```lua
require("hyprset")
```

### 3. Initialize hyprset

Run the following command to initialize hyprset:

```bash
hyprset init
```

> [!IMPORTANT]
> Hyprset will currently set the defaults, after you initialize it. Don't worry, your hyprland config file was
> not overwritten. Hyprset creates its own file, which overrides your hyprland config (while not touching your config file).
> Hyprset does currently not support reading your existing configuration, as such, you will have to
> configure everything again via hyprset, after you initialize it. This will be solved in future releases.

## Available commands

To list all commands, flags, ... execute:

```bash
hyprset --help
```

### Keyboard (`hyprset keyboard`)

#### Layout (`hyprset keyboard layout`)

##### Set (`hyprset keyboard layout set <id>`)

Set's the active keyboard layout to the one with the given id (xkb).

##### Get (`hyprset keyboard layout get`)

Returns the active keyboard layout id (xkb).

##### Toggle (`hyprset keyboard layout toggle <id>,<id>,...`)

Toggles between the given keyboard layout ids (comma separated), starting with the
currently active one, or first one if active is not in the list. Returns the newly
active layout id.

## Author

- Martin Petr [GitHub](https://github.com/martinpetrdev), [Website](https://martinpetr.dev)

## License

MIT
