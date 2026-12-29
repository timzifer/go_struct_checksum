# go_struct_checksum

A `go:generate` tool that writes a checksum method for the structs you mark.

Mark the struct with `// @checksum` and the fields that count with the tag `checksum`:

```go
//go:generate go_struct_checksum

// @checksum
type Config struct {
	Host string `checksum:"true"`
	Port int    `checksum:"true"`
	Note string // not part of the checksum
}
```

The tool writes `checksum.go` into the package, with a method for each marked struct:

```go
a := Config{Host: "localhost", Port: 80}
b := Config{Host: "localhost", Port: 80, Note: "the same"}
a.CalculateChecksum().Equals(b.CalculateChecksum()) // true
```

- A field whose type has a checksum method itself contributes that checksum.
- Only exported fields count. A struct that already has the method is left alone.
- `-func-name` gives the method another name.
- The checksum is a CRC-32: good for noticing changes, not for security.

## Install

The module is called `checksum`, so `go install` cannot fetch it by its address. Build it from a clone:

```sh
git clone https://github.com/timzifer/go_struct_checksum
cd go_struct_checksum
go build -o "$(go env GOPATH)/bin/go_struct_checksum" .
```

## License

[MIT](LICENSE)
