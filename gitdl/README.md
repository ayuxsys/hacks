## gitdl

install: `go install github.com/ayuxsys/hacks/gitdl@latest`

a small wrapper to downloads files from Git hosting platforms that needs authentication

```console
$ gitdl
Usage: gitdl [flags] <url>
  -c, --config string   path to the config file to load tokens from (default "/home/ayux/.config/gitdl/config.yaml")
  -x, --exe[=true|false]   give executable permission to the downloaded file (chmod u+x or 0100)
  -o, --output string   path to the output file (default: same as target asset)

$ cat config.yaml
token:
  github: "xxx"
  codeberg: "xxx"

$ gitdl "https://example.com/<user>/<repo>/releases/download/<tag>/file.linux.amd64" -c config.yaml

Downloading "file.linux.amd64"

██████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░  17%


$ gitdl "https://example.com/<user>/<repo>/releases/download/<tag>/file.linux.amd64" -c config.yaml -x -o ~/go/bin/file
```
