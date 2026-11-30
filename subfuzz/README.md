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
  -e, --env string              path to the env file to load (default "/home/ayux/.config/subfuzz/.env")
  -i, --input string            input subdomains to fuzz (<file>|pg)
  -o, --output string           path to the output file to write fuzzed subs into
  -r, --resolve[=true|false]    skip creating permutations with alterx and only resolve the input hosts instead
  -f, --resolvers-file string   path to save fetched DNS resolvers to and load DNS resolvers from (default "/home/ayux/.config/puredns/resolvers.txt")
  -u, --resolvers-url string    URL to fetch DNS resolvers from (loads RESOLVERS_URL in .env if not set)
  -l, --rl int                  limit total dns queries per second (0 = unlimited) (default 500)
  -s, --silent[=true|false]     run in silent mode
      --stderr string           log stderr of commands executed to file (default = stderr of subfuzz; use -s flag to discard)
  -v, --version[=true|false]    show version and exit
╭─ayux at DESKTOP-DLRE4OP in /mnt/c/Users/ayux/ayux/hacks/subfu
```

scan database (tl;dr - fetches previously enumerated passive subs by [subfind](https://github.com/ayuxsys/hacks/blob/main/subfind/model/model.go) in the psql database fuzzes updates new subs in the same table):

```sh
DB_URL="" subfuzz -i pg
```

or provide `.env` file

```sh
$ cat .env_tmp
DB_URL=""
RESOLVERS_URL=""

$ subfind -e .env -i pg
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
