# pgpipe

```console
> echo "example.com\ntest.org" | go run . --table "subdomains" -c "subs"

2026/12/20 10:43:32 /mnt/c/Users/ayux/Desktop/hacks/pgpipe/main.go:59 SLOW SQL >= 200ms
[641.387ms] [rows:0] CREATE TABLE IF NOT EXISTS "subdomains" (
            id BIGSERIAL PRIMARY KEY,
            "subs" TEXT UNIQUE
        )

2026/12/20 10:43:33 /mnt/c/Users/ayux/Desktop/hacks/pgpipe/main.go:86 SLOW SQL >= 200ms
[1242.732ms] [rows:0] INSERT INTO "subdomains" ("subs") VALUES ('example.com'),('test.org') ON CONFLICT DO NOTHING
```
