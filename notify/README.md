# notify

install: `go install github.com/ayuxsys/hacks/notify@latest`

```console
$ notify -h
Usage: notify [flags]
  -c, --config string     path to the config file to use (default "/home/ayux/.config/notify/config.yaml")
  -f, --file string       path to the file to send as msg
  -i, --interval string   time duration interval at which keep sending the message (e.g. 1m,1s,1h)
  -m, --msg string        short msg to send (len < 4096)
```

config:

```yaml
notify:
  telegram:
    enabled: false
    bot_token: ""
    chat_id: 0

  git:
    remote: "" # upstream remote alias

    commit:
      author: ""
      email: ""

    basic_auth:
      username: ""
      password: "" # password or token
```
