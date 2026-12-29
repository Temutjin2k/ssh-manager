# ssh-manager

Pick an SSH connection from a menu with the arrow keys and get straight into the server.

## Install

Works on Linux, macOS and Windows. Requires Go and an `ssh` client (preinstalled on macOS and Windows 10+). Connections with a password use `sshpass` if it is installed (`brew install sshpass` needs a third-party tap, e.g. `brew install hudochenkov/sshpass/sshpass`); otherwise a built-in SSH client is used, so `sshpass` is optional.

```bash
go install github.com/Temutjin2k/ssh-manager@latest
```

The binary lands in `$(go env GOPATH)/bin` (usually `~/go/bin`, `%USERPROFILE%\go\bin` on Windows); make sure it is in your `PATH`.

On Windows there is no `sshpass`, so password connections go through the built-in SSH client (host keys are stored in `%USERPROFILE%\.ssh\known_hosts`; the terminal is not resized mid-session). Use SSH keys where you can. The config lives in `%USERPROFILE%\.config\ssh-manager\conf.yaml`.

## Config

```bash
mkdir -p ~/.config/ssh-manager
curl -o ~/.config/ssh-manager/conf.yaml https://raw.githubusercontent.com/Temutjin2k/ssh-manager/main/conf.example.yaml
chmod 600 ~/.config/ssh-manager/conf.yaml
```

Edit the file and list your connections (`port` and `sudo` are optional). Use `-c path` for another config file.

## Usage

```bash
ssh-manager
```

↑/↓ (or j/k) to move, Enter to connect, q to quit.

The first entry, `+ add new connection?`, asks for name, user, host, port, password and whether to run sudo, then appends the connection to the config file. If no config exists yet, `~/.config/ssh-manager/conf.yaml` is created.

On the selected connection, `[edit]` (yellow), `[delete]` (red), `[copy]` (green) and `[↑]` `[↓]` (cyan) appear to the right. Press → / ← to focus them and Enter to run. `[edit]` opens a screen with all fields (name, user, host, port, password, sudo): pick one with ↑/↓ and Enter to change it, then choose `Save` (or press `s`). `Esc`/`q`/`Back` returns without saving. In the password field an empty value keeps the current password and `-` clears it. `[delete]` asks for confirmation. `[copy]` duplicates the connection right below, adding ` copy` to its name. `[↑]` / `[↓]` move it one position up or down; the button stays focused, so press Enter again to keep moving. The new order is saved to the config file.

## Sudo

For connections with a `password`, right after login the tool runs `sudo -S -v` with that password, then drops you into a normal shell. Sudo's credentials are cached for the session, so later `sudo` commands don't ask for the password again (until the server's sudo timeout expires).

This assumes the sudo password is the same as the SSH password. To turn it off for a connection, set `sudo: false`:

```yaml
connections:
  my_server:
    user: user
    host: 192.168.2.80
    password: qwerty
    sudo: false
```

## Disclaimer

This project was fully generated with AI.

Passwords in the config are stored in plain text — keep the file private (`chmod 600`) and prefer SSH keys where possible.
