package ivms

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tinylib/msgp/msgp"
)

// The fuzz tests look for input that makes a decoder, [IdentityPayload.Validate],
// or an encoder of what was decoded panic. Without -fuzz, such as in CI, they
// run only their seeds, which are the fixtures.

// jsonSeeds is every payload fixture, valid or not.
func jsonSeeds(f *testing.F) (seeds [][]byte) {
	f.Helper()

	for _, dir := range []string{"examples", "valid", "invalid"} {
		for _, name := range fixtureNames(f, dir) {
			seeds = append(seeds, readFixture(f, dir, name))
		}
	}
	for _, name := range []string{"identity_payload.json", "identity_payload_alt.json", "identity_payload.pb.json"} {
		seeds = append(seeds, readFixture(f, "trisa", name))
	}
	return append(seeds, readFixture(f, "trisa", "deprecations", "identity_payload.pb.json"))
}

// useDecoded does everything with a payload that a receiver of one might. Any of
// it may fail for an invalid payload, but none of it may panic.
func useDecoded(payload IdentityPayload) {
	_ = payload.Validate()
	_, _ = json.Marshal(payload)
	_, _ = payload.MarshalMsg(nil)
	_, _ = payload.Proto()
}

func FuzzUnmarshalJSON(f *testing.F) {
	for _, seed := range jsonSeeds(f) {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var payload IdentityPayload
		if err := json.Unmarshal(data, &payload); err == nil {
			useDecoded(payload)
		}
	})
}

func FuzzUnmarshalLegacyJSON(f *testing.F) {
	for _, seed := range jsonSeeds(f) {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var payload IdentityPayload
		if err := UnmarshalLegacyJSON(data, &payload); err == nil {
			useDecoded(payload)
		}
	})
}

func FuzzUnmarshalMsg(f *testing.F) {
	// The fixtures that decode, as MsgPack.
	for _, seed := range jsonSeeds(f) {
		var payload IdentityPayload
		if err := UnmarshalLegacyJSON(seed, &payload); err != nil {
			continue
		}

		data, err := payload.MarshalMsg(nil)
		require.NoError(f, err, "the seed should marshal as MsgPack")
		f.Add(data)
	}

	f.Add(hugeListHeader())

	// Both of the ways that the generated code reads MsgPack are tried.
	f.Fuzz(func(t *testing.T, data []byte) {
		var unmarshaled IdentityPayload
		if _, err := unmarshaled.UnmarshalMsg(data); err == nil {
			useDecoded(unmarshaled)
		}

		var decoded IdentityPayload
		if err := msgp.Decode(bytes.NewReader(data), &decoded); err == nil {
			useDecoded(decoded)
		}
	})
}
