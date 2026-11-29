## subfuzz

`subdomains -> alterx -> fetch resolver URL -> puredns -> fuzzed subs`

install:

```bash
go install "github.com/ayuxsys/hacks/subfuzz@latest"
```

dependecies:

```bash
go install github.com/projectdiscovery/alterx/cmd/alterx@latest
go install github.com/d3mondev/puredns/v2@latest  # requires massdns: https://github.com/blechschmidt/massdns

# install massdns
git clone "https://github.com/blechschmidt/massdns" --depth=1
cd massdns
make
mv bin/massdns ~/go/bin
cd ..
rm -rf massdns
```

usage:

```console
$ subfuzz -h
Usage of subfuzz:
  -e, --env string             path to the env file to load (default "/home/ayux/.config/subfuzz/.env")
  -i, --input string           input subdomains to fuzz (<file>|pg)
  -o, --output string          path to the output file to write fuzzed subs into
  -r, --resolvers-url string   url hosting dns resolvers (default "https://raw.githubusercontent.com/trickest/resolvers/refs/heads/main/resolvers-trusted.txt")
  -l, --rl int                 limit total dns queries per second (0 = unlimited) (default 1000)
      --stderr string          log stderr of commands executed to file (default = stderr of subfuzz)
```

scan database (tl;dr - fetches previously enumerated passive subs by [subfind](https://github.com/ayuxsys/hacks/blob/main/subfind/model/model.go) in the psql database fuzzes updates new subs in the same table):

```sh
DB_URL="" subfuzz -i pg
```

pipe subs:

```console
$ echo -e "example.com\ntest.org\nhackerone.com" | subfuzz -s
api.test.org
www.example.com
docs.hackerone.com
www.hackerone.com
api.hackerone.com
mta-sts.hackerone.com
origin.test.org
```
