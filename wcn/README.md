# wildcard normalizer

```console
$ wcn "staging-uat.*.example.com"
example.com

$ echo "staging-*.uat.*.example.com" | wcn
example.com
```

example usage:

```console
$ wcn "staging-uat.*.example.com" | subfinder | wcf -w "staging-uat.*.example.com"
staging-uat.test.example.com
staging-uat.app.example.com
```

this will find subdomains for `example.com` then pipe it to [wcf](../wcf/README.md) which will filter subdomains and only give back results which matches "staging-uat.*.example.com"
