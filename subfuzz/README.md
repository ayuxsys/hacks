## subfuzz

install:

```bash
go install "github.com/ayuxsys/hacks/subfuzz@latest"
```

usage:

```console
$ subfuzz -h
Usage of subfuzz:
  -i, --input string           input subdomains to fuzz (<file>|pg)
  -o, --output string          path to the output file to write fuzzed subs into
  -r, --resolvers-url string   url hosting dns resolvers (default "https://raw.githubusercontent.com/trickest/resolvers/refs/heads/main/resolvers-trusted.txt")
  -l, --rl int                 limit total dns queries per second (0 = unlimited) (default 1000)
      --stderr string          log stderr of commands executed to file (default = stderr of subfuzz)
```
