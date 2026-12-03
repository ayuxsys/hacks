package javascript

import "github.com/ayuxsys/hacks/burpminer/internal/parser"

var mockJSONJSMap = []byte(`{
  "version": 3,
  "file": "bundle.js",
  "mappings": "AAAA,SAASA,IAAI,CAAC",
  "sources": [
    "src/main.ts",
    "src/app.ts",
    "src/utils.ts",
    "src/config.ts",
    "src/api.ts",
    "src/models.ts",
    "src/index.ts"
  ],
  "sourcesContent": [
    "console.log('main');",
    "export const app = {};",
    "export const util = () => {};",
    "export const config = {};",
    "export const api = {};",
    "export interface Model {}",
    "export * from './main';"
  ],
  "names": [
    "main",
    "app",
    "util",
    "config",
    "api",
    "Model"
  ],
  "sourceRoot": "/src",
  "ignoreList": [
    0,
    1,
    2,
    3,
    4,
    5,
    6
  ]
}`)

var mockMinifiedJS = []byte(
	"HTTP/1.1 200 OK\r\n" +
		"Content-Type: application/javascript\r\n" +
		"Content-Length: 309\r\n" +
		"\r\n" +
		"!function(){const e=\"AIzaSyD3m0MockKey1234567890abcdef\",t=\"sk_test_51MockStripeSecretAbCdEfGhIjKlMnOpQrStUvWxYz123456\",o=\"ghp_mockGitHubToken1234567890abcdefghijklmnop\",n=\"https://api.example.com/v1\";fetch(n+\"/users\",{headers:{Authorization:\"Bearer \"+t,\"X-API-Key\":e,\"X-GitHub-Token\":o}}).then(e=>e.json()).then(console.log).catch(console.error)}();",
)

var mockItems = parser.Items{
	Items: []parser.Item{
		{Path: "/api/secret.js?foo=baz", Response: parser.Response{Data: mockMinifiedJS}},
	},
}
