# TetraPod🦎
This is a TUI podcast player written in Go. It allows users to search
for and browse podcasts using the [itunes API](https://itunes.apple.com/search?). It also
provides the ability to "subscribe" to podcast feeds by storing them in a local sqlite
database. Its TUI is implemented using [bubbletea](https://github.com/charmbracelet/bubbletea)
and can be built for multiple platforms using Go and installs with completions in one
simple command.


# Install
Clone the repo and enter the directory
```bash
git clone https://github.com/argotnaut/Tetrapod.git
cd TetraPod
```
Build for your platform using Go
```bash
go build .
```
Install the binary and its completions using the built-in command
```bash
./pod --install
```
Run the version command to check everything is working
```bash
pod -v
```


# Usage
You can get a command list and usage information for each command using the `help` command or
the `-h` flag with the binary itself:
```
$ pod -h
pod can be used to find, play, and store podcasts

Usage:
  pod [flags]
  pod [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  feed        Show the feed for the given podcast
  help        Help about any command
  nowplaying  Show the podcast episode that is currently being played
  search      Search the Itunes API for a given podcast
  sub         Manage saved podcasts

Flags:
  -h, --help         help for pod
      --install      Installs this binary on the current system
  -p, --play-pause   Toggles the play/pause state of the current podcast
  -s, --start        Starts the podcast player in a background process
  -S, --stop         Stops the podcast player and kills the background process
      --uninstall    Uninstalls this binary from the current system
  -v, --version      Prints the current version
  -w, --welcome      Prints the pod welcome message

Use "pod [command] --help" for more information about a command.
```

Searching for and playing a particular podcast is demonstrated below:
<img width="1440" height="673" alt="tetrapod-demo-small" src="https://github.com/user-attachments/assets/bde54dbd-a52f-4d62-a279-dc6a6b3d1813" />


