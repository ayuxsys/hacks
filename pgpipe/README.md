# pgpipe

```console
> echo "test" | go run . -c mock_schema.json --fid "1"

2026/12/24 06:22:26 /mnt/c/Users/ayux/Desktop/hacks/pgpipe/main.go:62 SLOW SQL >= 200ms
[590.677ms] [rows:0] CREATE TABLE IF NOT EXISTS "test" (
            "test" TEXT UNIQUE,
            "test_id" INT,
            tags TEXT
        )

2026/12/24 06:22:28 /mnt/c/Users/ayux/Desktop/hacks/pgpipe/main.go:91 SLOW SQL >= 200ms
[1157.922ms] [rows:0] INSERT INTO "test" ("tags","test","test_id") VALUES ('','test',1) ON CONFLICT DO NOTHING

> cat mock_schema.json
{
  "schema": {
    "table": "test",
    "column": "test",
    "foreign_key": "test_id"
  }
}

> echo -e "test\nexample\nh3llow3ld\npushed_quickly" | go run . -c mock_schema.json --fid "1" --tags "test,new"

2026/12/24 06:32:27 /mnt/c/Users/ayux/Desktop/hacks/pgpipe/main.go:62 SLOW SQL >= 200ms
[593.121ms] [rows:0] CREATE TABLE IF NOT EXISTS "test" (
            "test" TEXT UNIQUE,
            "test_id" INT,
            tags TEXT
        )

2026/12/24 06:32:28 /mnt/c/Users/ayux/Desktop/hacks/pgpipe/main.go:91 SLOW SQL >= 200ms
[1228.419ms] [rows:3] INSERT INTO "test" ("tags","test","test_id") VALUES ('test,new','test',1),('test,new','example',1),('test,new','h3llow3ld',1),('test,new','pushed_quickly',1) ON CONFLICT DO NOTHING
```
