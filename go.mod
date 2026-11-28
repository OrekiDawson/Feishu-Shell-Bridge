module github.com/oreki/feishu-shell-bridge

go 1.27

require (
	github.com/creack/pty v1.1.21
	github.com/larksuite/oapi-sdk-go/v3 v3.14.0
	github.com/qsocket/conpty-go v0.0.0-20230315180542-d8f8596877dc
	github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e
	golang.org/x/sys v0.30.0
	golang.org/x/term v0.29.0
	gopkg.in/yaml.v3 v3.0.1
)

replace github.com/qsocket/conpty-go => ./third_party/conpty-go

require (
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/gorilla/websocket v1.5.0 // indirect
)
