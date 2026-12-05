# notify

install: `go install github.com/ayuxsys/hacks/notify@latest`

```console
$ notify -h
Usage: notify [flags]
  -c, --config string     path to the config file to use (default "/home/ayux/.config/notify/config.yaml")
  -f, --file string       path to the file to send as msg
  -i, --interval string   time duration interval at which keep sending the message (e.g. 1m,1s,1h)
  -m, --msg string        short msg to send (len < 4096)
╭─ayux at DESKTOP-DLRE4OP in /mnt/c/Users/ayux/ayux/hacks/no
```

config:

```yaml
notify:
  telegram:
    enabled: true
    bot_token: ""
    chat_id: 0
```
