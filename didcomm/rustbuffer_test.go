package didcomm

import (
	"bytes"
	"io"
	"testing"
)

func TestRustBufferNativeRoundTrip(t *testing.T) {
	for _, value := range [][]byte{nil, {}, {0, 1, 0, 255}, []byte("DIDComm \u2713")} {
		buffer := bytesToRustBuffer(value)
		if buffer.Len() != len(value) || buffer.Capacity() < buffer.Len() {
			t.Fatalf("invalid native buffer dimensions: len=%d capacity=%d", buffer.Len(), buffer.Capacity())
		}
		if !bytes.Equal(buffer.ToGoBytes(), value) {
			t.Fatal("native allocation changed the payload")
		}
		read, err := io.ReadAll(buffer.AsReader())
		if err != nil || !bytes.Equal(read, value) {
			t.Fatalf("native reader round trip failed: %v", err)
		}
		buffer.Free()
	}
}

func TestRustBufferStringConverterRoundTrip(t *testing.T) {
	for _, value := range []string{"", "plain text", "DIDComm \u2713\x00tail"} {
		if got := FfiConverterStringINSTANCE.Lift(FfiConverterStringINSTANCE.Lower(value)); got != value {
			t.Fatalf("string round trip: got %q, want %q", got, value)
		}
	}
}
