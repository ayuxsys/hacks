# gomd

TL;DR: A Go implementation of [github-markdown-css](https://github.com/sindresorhus/github-markdown-css) that I use to host my notes as HTML pages

install: `go install github.com/ayuxsys/hacks/gomd@latest`

## Usage

```console
$ gomd -h
Usage of gomd:
      --assets-ext string     comma seperated file extension to allow in assets (default "png,svg,jpg,jpeg,webp,gif,ico,avif,bmp,tiff,apng,mp4,webm,mp3,wav,ogg,woff,woff2,ttf,otf,eot,json,xml,txt,pdf")
      --marked[=true|false]   explictly use marked as markdown parser (otherwise used as fallback when github API fails)
  -o, --output string         path to the output folder to write html files into or serve webserver (default "gomd-output")
  -p, --port string           target port to start the webserver on (default "8000")
  -s, --serve[=true|false]    start a webserver on the provided port to serve the converted html files
      --skip string           comma seperated list to directories to skip (default ".git")
  -t, --target string         target folder containing markdown files

$ gomd -t AI
[ok] created directory gomd-output/AI
[ok] created directory gomd-output/AI/prompt-engineering
[ok] created file gomd-output/AI/prompt-engineering/README.html
[ok] created directory gomd-output/AI/prompt-engineering/images
[ok] copied "AI/prompt-engineering/images/marker.png" to "gomd-output/AI/prompt-engineering/images/marker.png"
[ok] copied "AI/prompt-engineering/images/niah.png" to "gomd-output/AI/prompt-engineering/images/niah.png"
[ok] copied "AI/prompt-engineering/images/persona.png" to "gomd-output/AI/prompt-engineering/images/persona.png"
[ok] copied "AI/prompt-engineering/images/pmpt-tmplt-example.png" to "gomd-output/AI/prompt-engineering/images/pmpt-tmplt-example.png"
[ok] copied "AI/prompt-engineering/images/providing-example.png" to "gomd-output/AI/prompt-engineering/images/providing-example.png"
[ok] copied "AI/prompt-engineering/images/providing-optimized-example.png" to "gomd-output/AI/prompt-engineering/images/providing-optimized-example.png"

$ gomd -s
[info] serving folder gomd-output
[info] server running at http://localhost:8000
```

Preview:

![preview](assets/preview.png)
