package ivms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
	"google.golang.org/protobuf/proto"
)

// benchmarkPayload returns a typical identity payload: an example with one
// natural person on each side and an originating VASP.
func benchmarkPayload(b *testing.B) IdentityPayload {
	b.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "examples", "business_example_001.json"))
	require.NoError(b, err, "the example should be readable")

	var payload IdentityPayload
	require.NoError(b, json.Unmarshal(data, &payload), "the example should decode")
	return payload
}

// BenchmarkEncode compares encoding a payload in each format, and reports the
// size of the result.
func BenchmarkEncode(b *testing.B) {
	payload := benchmarkPayload(b)

	formats := []struct {
		name   string
		encode func() ([]byte, error)
	}{
		{
			name:   "JSON",
			encode: func() ([]byte, error) { return json.Marshal(&payload) },
		},
		{
			name:   "MsgPack",
			encode: func() ([]byte, error) { return payload.MarshalMsg(nil) },
		},
		{
			// From the native types, as the other formats are.
			name: "Protobuf",
			encode: func() ([]byte, error) {
				msg, err := payload.Proto()
				if err != nil {
					return nil, err
				}
				return proto.Marshal(msg)
			},
		},
	}

	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			var (
				data []byte
				err  error
			)

			b.ReportAllocs()
			for b.Loop() {
				data, err = format.encode()
			}

			require.NoError(b, err, "the payload should encode")
			b.ReportMetric(float64(len(data)), "encoded-bytes")
		})
	}
}

// BenchmarkDecode compares decoding a payload from each format.
func BenchmarkDecode(b *testing.B) {
	payload := benchmarkPayload(b)

	jsonData, err := json.Marshal(&payload)
	require.NoError(b, err, "the payload should encode as JSON")
	msgpackData, err := payload.MarshalMsg(nil)
	require.NoError(b, err, "the payload should encode as MsgPack")
	msg, err := payload.Proto()
	require.NoError(b, err, "the payload should convert to protobuf")
	protoData, err := proto.Marshal(msg)
	require.NoError(b, err, "the payload should encode as protobuf")

	formats := []struct {
		name   string
		decode func(*IdentityPayload) error
	}{
		{
			name:   "JSON",
			decode: func(p *IdentityPayload) error { return json.Unmarshal(jsonData, p) },
		},
		{
			name: "MsgPack",
			decode: func(p *IdentityPayload) error {
				_, err := p.UnmarshalMsg(msgpackData)
				return err
			},
		},
		{
			// To the native types, as the other formats are.
			name: "Protobuf",
			decode: func(p *IdentityPayload) error {
				msg := &pb.IdentityPayload{}
				if err := proto.Unmarshal(protoData, msg); err != nil {
					return err
				}
				return p.FromProto(msg)
			},
		},
	}

	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			var err error

			b.ReportAllocs()
			for b.Loop() {
				// Start empty, so that no memory is reused between messages.
				var decoded IdentityPayload
				err = format.decode(&decoded)
			}

			require.NoError(b, err, "the payload should decode")
		})
	}
}
