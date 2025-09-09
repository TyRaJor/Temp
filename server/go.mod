module github.com/example/textsvc

go 1.23

require (
	connectrpc.com/connect v1.18.1
	github.com/example/textsvc/proto/gen/go v0.0.0
	github.com/rs/cors v1.11.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	google.golang.org/protobuf v1.36.9 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/example/textsvc/proto/gen/go => ./proto/gen/go
