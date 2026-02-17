module nyt_api/mcp-server

go 1.25.7

require (
	github.com/modelcontextprotocol/go-sdk v1.2.0
	nyt_api/api v0.0.0-00010101000000-000000000000
)

require (
	github.com/google/jsonschema-go v0.3.0 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/oauth2 v0.30.0 // indirect
	golang.org/x/time v0.14.0 // indirect
)

replace nyt_api/api => ../api
