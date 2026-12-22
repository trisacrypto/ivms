// Package pb contains the Go code generated from the IVMS 101.2023 protocol
// buffer definitions in proto/ivms101. Regenerate it with go generate, using
// protoc 37.1 and protoc-gen-go v1.36.12.
package pb

//go:generate protoc -I=../proto --go_out=.. --go_opt=module=go.trisa.dev/ivms ivms101/enum.proto ivms101/ivms101.proto ivms101/identity.proto
