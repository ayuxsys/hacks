# notify

install: `go install github.com/ayuxsys/hacks/notify@latest`

```console
$ notify -h
Usage: notify [flags]
  -c, --config string      path to the config file to use (default "/home/ayux/.config/notify/config.yaml")
  -f, --files string       path to the comma seperated files (file1,file2)
  -g, --git[=true|false]   push to the github repo
  -i, --interval string    time duration interval at which keep sending the message (e.g. 1m,1s,1h)
  -m, --msg string         short msg to send (len < 4096 for telegram and acts as commit msg for git)
```

config:

```yaml
notify:
  telegram:
    enabled: false
    bot_token: ""
    chat_id: 0
```
