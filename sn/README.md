# scopes normalizer

see [types.go](scope/types.go)

```console
> cat tests/mock.txt
hackerone.com
support.hackerone.com
api.hackerone.com
www.hackerone.com
https://sidefx-*.com/
https://*.hackerone-user-content.com/
Cloudflare Pages
CDNJS
https://gitlab.com/gitlab
*.vpn.hackerone.net
*.wordpress.org
com.snapchat.android
https://github.com/slack
https://play.google.com/store/apps/details?id=com.myntra.android
https://apps.apple.com/us/app/quip-docs-chat-sheets/id647922896
com.linkedin.android
203.0.113.7
https://www.npmjs.com/package/lodash
https://hackerone.com
app-staging-qa.apk

> cat tests/mock.txt | go run .
{"scope":"hackerone.com","type":"domain"}
{"scope":"support.hackerone.com","type":"domain"}
{"scope":"api.hackerone.com","type":"domain"}
{"scope":"www.hackerone.com","type":"domain"}
{"scope":"https://sidefx-*.com/","type":"wildcard"}
{"scope":"https://*.hackerone-user-content.com/","type":"wildcard"}
{"scope":"Cloudflare Pages","type":"other"}
{"scope":"CDNJS","type":"other"}
{"scope":"https://gitlab.com/gitlab","type":"git"}
{"scope":"*.vpn.hackerone.net","type":"wildcard"}
{"scope":"*.wordpress.org","type":"wildcard"}
{"scope":"com.snapchat.android","type":"android"}
{"scope":"https://github.com/slack","type":"git"}
{"scope":"https://play.google.com/store/apps/details?id=com.myntra.android","type":"android"}
{"scope":"https://apps.apple.com/us/app/quip-docs-chat-sheets/id647922896","type":"ios"}
{"scope":"com.linkedin.android","type":"android"}
{"scope":"203.0.113.7","type":"ipv4"}
{"scope":"https://www.npmjs.com/package/lodash","type":"npm"}
{"scope":"https://hackerone.com","type":"url"}
{"scope":"app-staging-qa.apk","type":"android"}
```
