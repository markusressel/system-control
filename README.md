# system-control

A utility to make common system actions a breeze.

## What?

On linux it can be cumbersome to do simple stuff via the command line, like f. ex.:

* changing system volume
* changing display brightness
* managing WiFi connections / Hotspots
* managing Bluetooth devices

In most cases these actions either require specific knowledge about a shell tool or even a custom-built script.

This project aims to simplify these actions on the CLI via **system-control** - a CLI tool that can do all the
things mentioned above through a unified syntax, as well as an extensive help system and documentation.

## DISCLAIMER: Highly opinionated

This project is highly opinionated and specialized for the tools I use myself (such as nmcli, pipewire, etc.), keeping
the codebase manageable and to ensure project focus. If you need support for other tools, feel free to open an
issue or a PR and I will consider adding it. Alternatively feel free to fork the project and add the tools you need
to your own version of the project.

# Installation

Note that you need a working Go environment to build this project.

```shell
> git clone https://github.com/markusressel/system-control.git
> cd system-control
> make deploy
```

If you like, generate shell completions for your shell:

```shell
system-control completion fish > ~/.config/fish/completions/system-control.fish
```

# Daemon (optional)

system-control can run a small background daemon. It makes frequent commands (volume keys, status bar widgets) fast
and serves `--watch`, which prints a new line whenever the value changes:

```shell
> system-control audio volume --watch
28
30
```

When the value can't be read (e.g. a watched device was unplugged), the error goes to stderr and the watch goes on:
the value follows once it is back.

Everything works without the daemon, it just takes longer. `make deploy` installs and starts it as a systemd
user service:

```shell
> systemctl --user status system-control.service
```

`make deploy` also installs `sysctrl`, a tiny client for key bindings and status bars. It takes the same
arguments as `system-control`, but starts in about 1 ms and uses very little memory, which adds up with many
`--watch` widgets. If the daemon does not handle a command (or is not running) it runs `system-control` instead.

```shell
> sysctrl audio volume inc
> sysctrl audio volume --watch
```

Commands the daemon handles today: `audio volume` (+ `inc`, `dec`, `set`, `mute`, `unmute`, `toggle-mute`,
`muted`, `save`, `restore`), `audio sink` and `audio source` (`active`, `switch`, sinks also `next`, `previous`),
`audio device profile`, `display backlight brightness` (+ `inc`, `dec`, `set`), `display redshift brightness`,
`color-temperature` and `gamma` (+ `inc`, `dec`, `reset`), `display redshift blackout`, `keyboard brightness` (+ `inc`, `dec`), `touchpad`
(`on`, `off`, `set`, `toggle`, `toggleVerticalScrollDirection`), `media` (`status`, `position`, `players`, `play`,
`pause`, `togglePlayPause`, `stop`, `next`, `previous`), `battery remaining`, `mouse battery`, `session locked`,
`bluetooth connected` and `fan mode`.

```shell
# what the daemon does right now
> system-control daemon status

# read the configuration file again (also done by `systemctl --user reload system-control`)
> kill -HUP "$(pgrep -xo system-control)"
```

Optional settings in the [config file](system-control.yaml):

```yaml
daemon:
  pollIntervals:
    display: 5s
    fan: 5s
```

# Usage

system-control is a command-line-interface (CLI) tool. To use it simply open a terminal and type in one
of the listed commands. If you want to see all available commands, type `system-control help`.

```shell
> system-control help
A utility to make common system actions a breeze.

Usage:
  system-control [command]

Available Commands:
  audio       Control System Audio
  battery     Control System Battery
  bluetooth   Control Bluetooth Devices
  completion  Generate the autocompletion script for the specified shell
  config      Print the configuration of the system-control tool
  cpu         Control CPU settings
  daemon      Start the system-control daemon
  disk        Display Disk info
  display     Control Displays
  fan         Control fan settings
  help        Help about any command
  keyboard    Control Keyboards
  media       Control media players via playerctl
  mouse       Control Mouse
  network     Control Network Devices and Networks
  restart     Reboot the System gracefully
  session     Control desktop session state
  shutdown    Shutdown the System gracefully
  touchpad    Control Touchpads
  video       Control Video Inputs (cameras)
  wifi        Control WiFi devices and networks

Flags:
      --configuration string   configuration file (default is $HOME/.system-control.yaml)
  -h, --help                   help for system-control

Use "system-control [command] --help" for more information about a command.
```

## Audio

system-control is optimized for pipewire. If currently you are not using pipewire already, I strongly recommend to
consider it.

**Requirements:**

* `pw-dump`
* `pw-cli`
* `wpctl`

```shell
> system-control audio volume mute
> system-control audio volume unmute
> system-control audio volume toggle-mute
```

```shell
> system-control audio volume
28
> system-control audio volume inc
> system-control audio volume dec
> system-control audio volume set 100 --channel Master
> system-control audio volume muted
no
```

Save and Restore Audio State, f.ex. before and after reboot:

```shell
> system-control audio volume save
> system-control audio volume restore
```

## Media

**Requirements:**

* `playerctl`

```shell
> system-control media
Playing

> system-control media status
Paused

> system-control media players
firefox
spotify
```

```shell
> system-control media play
> system-control media pause
> system-control media togglePlayPause
> system-control media stop
> system-control media next
> system-control media previous
> system-control media position
```

Without `--player`, `play` and `togglePlayPause` resume only the paused player that was playing last (as seen by the daemon),
not every paused one. Stopped players (e.g. a closed browser tab) are skipped. The other commands apply to all players.

Filter/select a player with `-p` / `--player` (supports simple regex matching):

```shell
> system-control media status --player spotify
> system-control media status -p "spot.*"
> system-control media play -p firefox
> system-control media players -p "fire.*"
```

### Device

```shell
> system-control audio device --device "Starship" profile
Digital Stereo (IEC958) Output

> system-control audio device --device "Starship" profile "Digital Stereo (IEC958) Output"
```

### Sink

```shell
// list sinks
> system-control audio sink
Sink #64
	State: SUSPENDED
	Name: alsa_output.pci-0000_11_00.4.analog-stereo
	Description: Starship/Matisse HD Audio Controller Analog Stereo
	Driver: PipeWire
	Sample Specification: s32le 2ch 48000Hz
	Channel Map: front-left,front-right
[...]

// get active sink
> system-control audio sink active
46

// check if the current active sink contains "nvidia" in its name
> system-control audio sink active "NVIDIA"
0

// switch active sink to a sink which contains the given text: the running streams move along and keep following
// the default, f.e. back to Bluetooth headphones that reconnect. A sink that isn't there yet (a profile that was
// just activated) is waited for up to 2 seconds.
> system-control audio sink switch "Built-in"
> system-control audio sink switch "X-Fi"
> system-control audio sink switch "NVIDIA"

> system-control audio sink next
> system-control audio sink previous
// leave out sinks whose name or description matches a glob (case-insensitive)
> system-control audio sink next --skip "*loudness*" --skip "bluez_output.*"

// the same for the default source (input, f.e. a microphone); switching moves the recording streams along
> system-control audio source active -c name
alsa_input.pci-0000_11_00.4.analog-stereo
> system-control audio source switch "Headset"
```

## Battery

**Requirements:**
None

```shell
> system-control battery list
hidpp_battery_0
  Path:         /sys/class/power_supply/hidpp_battery_0
  Type:         Battery
  Manufacturer: Logitech
  Model:        MX Keys Wireless Keyboard
  Serial:       a8-bc-3a-a5
  Capacity:     Full
  Online:       true
  Status:       Discharging
  Scope:        Device

> system-comtrol battery remaining

> system-control battery threshold --name BAT0
100
> system-control battery threshold --name BAT0 75

> system-control battery threshold --name BAT0 save       # run this after changing the threshold
> system-control battery threshold --name BAT0 restore    # run this f.ex. right after boot
```

### Mouse

**Requirements:**

* UPower (D-Bus)

```shell
> system-control mouse battery
80%
> system-control mouse battery --type number
80
```

## Bluetooth

**Requirements:**

* BlueZ (`bluetoothd`), talked to over D-Bus

```shell
> system-control bluetooth on
> system-control bluetooth off
```

```shell
> system-control bluetooth devices
```

```shell
> system-control bluetooth pair "LG-TONE-FP9"
> system-control bluetooth pair "00:1D:43:6D:03:1A"
> system-control bluetooth pair --remove-existing --connect "00:1D:43:6D:03:1A"
```

```shell
> system-control bluetooth remove "LG-TONE-FP9"
> system-control bluetooth remove "00:1D:43:6D:03:1A"
```

```shell
> system-control bluetooth connect "LG-TONE-FP9"
> system-control bluetooth connect "00:1D:43:6D:03:1A"
```

```shell
> system-control bluetooth disconnect "LG-TONE-FP9"
> system-control bluetooth disconnect "00:1D:43:6D:03:1A"

# disconnect all devices
> system-control bluetooth disconnect
```

```shell
# scan for nearby devices for 5 seconds (default)
> system-control bluetooth scan
> system-control bluetooth scan --duration 15s

# yes/no, can be watched
> system-control bluetooth connected "LG-TONE-FP9" --watch
```

## Display / Screen

#### List Screens

```shell
> system-control display list
DisplayPort-2
DisplayPort-1
````

#### Power State (DPMS)

**Requirements:**

* `xset`

```shell
> system-control display sleep
> system-control display wakeup
> system-control display awake
```

#### Configuration

**Requirements:**

* `xrandr`

Per display options are matched to `--display` by position:

```shell
> system-control display config -d DisplayPort-1 -d DisplayPort-2 -m 3840x2160 -m 2560x1440
> system-control display config -d DisplayPort-2 --off true
```

#### Backlight

**Requirements:**
None

```shell
> system-control display backlight list

> system-control display backlight brightness set 100
> system-control display backlight brightness inc
> system-control display backlight brightness dec
```

#### RedShift

**Requirements:**

* `redshift`

```shell
> system-control display redshift
Display: DisplayPort-2
  Color Temperature: 4500
  Brightness: 0.70
  Gamma: -1.00
Display: DisplayPort-1
  Color Temperature: 4500
  Brightness: 0.70
  Gamma: -1.00
```

```shell
> system-control display redshift reset
> system-control display redshift update
```

```shell
> system-control display redshift brightness
0.7
> system-control display redshift brightness -b 0.7 -d DisplayPort-2
> system-control display redshift brightness -b 0.7 --fade
> system-control display redshift brightness inc
> system-control display redshift brightness dec --fade
> system-control display redshift brightness reset
```

`-b <value>`, `inc`, `dec` and `reset` set the brightness at once and end a running fade of that display, so `--watch`
reports the value once. With `--fade` and the daemon running, they fade from the current value to the new one in the
background and the command returns at once. The fade eases in and out.
`redshift.brightnessFadeDuration` (default `1s`, `0` turns it off) is the time for the whole range from
`minimumBrightness` to `maximumBrightness`. Smaller changes take the square root of their share: a tenth of the range
takes about a third of it, so small steps stay quick. A change during a fade turns from where it is at the speed it
has, `inc`/`dec` add to its target, and `--watch` prints every step. Without the daemon the brightness is set at once.

```shell
> system-control display redshift color-temperature
4500
> system-control display redshift color-temperature -t 4500 -d DisplayPort-2
> system-control display redshift color-temperature inc
> system-control display redshift color-temperature dec
> system-control display redshift color-temperature reset
```

A blackout turns a display black (gamma 0, below the lowest brightness) and back. Color temperature and gamma
changes meanwhile apply when it comes back; setting a brightness or `redshift reset` also brings it back.

```shell
> system-control display redshift blackout -d DisplayPort-1
off
> system-control display redshift blackout toggle -d DisplayPort-1
on
> system-control display redshift blackout -d DisplayPort-1 --watch
on
```

```shell
> system-control display redshift gamma
1.0
> system-control display redshift gamma -g 1.0 -d DisplayPort-2
> system-control display redshift gamma inc
> system-control display redshift gamma dec
> system-control display redshift gamma reset
```

## Disk

```shell
> system-control disk list
> system-control disk list --all
```

## Fan

**Requirements:**

* ASUS WMI thermal policy sysfs files (`/sys/devices/platform/asus-nb-wmi/hwmon/*/device/throttle_thermal_policy`)
* `root` privileges for `rotate` and `set`

```shell
# get current fan mode as text (default)
> system-control fan mode
Default

# get current fan mode as number
> system-control fan mode --type number
0
```

```shell
# rotate mode: 0 -> 1 -> 2 -> 0
> sudo system-control fan mode rotate

# set mode directly (0=Default, 1=Boost, 2=Silent)
> sudo system-control fan mode set 2
```

## Input

### Keyboard

**Requirements:**
None

```shell
> system-control keyboard brightness 100
> system-control keyboard brightness inc
> system-control keyboard brightness dec
```

### Touchpad

**Requirements:**
* `synclient`
* `xinput`

```shell
> system-control touchpad on
> system-control touchpad off
> system-control touchpad set true
> system-control touchpad toggle
> system-control touchpad toggleVerticalScrollDirection
```

## Network

**Requirements:**
* `nmcli`

```shell
# Open Network Management UI
> system-control network manage
```

### device

```shell
> system-control network device list
enp8s0
  Name:              enp8s0                                             
  Type:              ethernet                                           
  State:             connected (externally)                             
  IPv4-Connectivity: full                                               
  IPv6-Connectivity: limited                                            
  DBus-Path:         /org/freedesktop/NetworkManager/Devices/3          
  Connection:        enp8s0                                             
  Con-UUID:          b8284ffa-bd6b-481f-af3b-a15adc08526d               
  Con-Path:          /org/freedesktop/NetworkManager/ActiveConnection/2 
```

#### WiFi

```shell
> system-control network wifi on
> system-control network wifi off
```

```shell
> system-control network wifi list
FRITZ!Box 6591 Cable NM
  Connected: false                   
  SSID:      FRITZ!Box 6591 Cable NM 
  BSSID:     1A:2B:3C:4D:5E:6F       
  Mode:      Infra                   
  Channel:   6                       
  Bandwidth: 20 MHz                  
  Frequency: 2437 MHz                
  Rate:      260 Mbit/s              
  Signal:    54                      
  Bars:      ▂▄__                    
  Security:  WPA3
```

```shell
> system-control network wifi connect "MyNetwork"
> system-control network wifi disconnect
```

#### Hotspot

```shell
> system-control network wifi hotspot on
> system-control network wifi hotspot on --ssid "MyHotspot" --password "secret123" --interface wlan0
```

```shell
> system-control network wifi hotspot off
> system-control network wifi hotspot off --force
```

```shell
> system-control network wifi hotspot clients
```

Without options the first WiFi device and the hostname are used, and NetworkManager generates a password.
Defaults can be set in the [config file](system-control.yaml):

```yaml
hotspot:
  interface: wlan0
  ssid: MyHotspot
  password: secret123
```

## Session

**Requirements:**

* `i3lock`, or the locker set in `session.lock.command`
* `pgrep` / `pkill`

`session lock` runs in the current process by default. Use `--detached` when you want
the command to return immediately while lock handling continues in a background process.

The session of the user that invoked `sudo` (or the current user) on `$DISPLAY` (or `:0`) is controlled.
Use `--user` and `--display` to select another one.

The locker is configurable. It must stay in the foreground until the session is unlocked:

```yaml
session:
  lock:
    command: ["xsecurelock"]
    environment:
      - "XSECURELOCK_PAM_SERVICE=xsecurelock"
```

```shell
> system-control session lock
> system-control session lock --detached
> system-control session locked
yes

> system-control session unlock
> system-control session locked
no
```

## Shutdown/Restart

All windows are asked to close first. If one does not close within `--timeout` (default 30s, e.g. a
"save changes?" dialog), nothing happens, unless `--force` is given.

```shell
> system-control shutdown
> system-control shutdown --timeout 10s --force
```

```shell
> system-control restart
```

## Video (Webcam)

```shell
> system-control video load    # loads the kernel driver for webcam support
> system-control video unload  # unloads the kernel driver for webcam support
```

# FAQ

## Why use Golang instead of simple Shell scripts?

Yes, you could write scripts for all the things
`system-control` can do and be happy with that. In fact, that was also my initial approach.
When I wrote my first script I tried to use Bash since it is more close to the system, but:

* Bash scripting syntax is exhausting (imho)
* Parsing or extracting text from command output can be very tricky/hacky when compared to a "real" programming language
* Combining and maintaining multiple commands is tricky since the commands are possibly in separate files

Because of those downsides I started to use Python scripts, but python also has its downsides:

* Python is relatively slow (especially when compared to pure bash) since it has to start a python environment every
  time
* Dependency management can be tricky when not using something like [Poetry](https://github.com/python-poetry/poetry)
* If you don't want to write a massive one-file script there are still lots of files to manage

To fix the dependency and file management you could use any packaging tool. But since this would
not address the performance concerns I had, I decided to give golang a try. Go allows me to build
a single binary file that includes everything necessary and provides the best possible performance
(without using bash). The performance aspect is crucial for my usage, because some of these commands
get executed on a regular basis through [Polybar](https://github.com/polybar/polybar) and other applications. Of course
it also has its downsides, the main one being that it is the least flexible solution since it is a compiled
binary, but history has shown that this is mostly non-issue, because commands on linux tend to have a
very stable API or CLI interface (even when its explicitly stated that its not).

# Dependencies

See [go.mod](go.mod)

# License

```
system-control
Copyright (C) 2024  Markus Ressel

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published
by the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
```