package forwarder

import (
	"packetpath/internal/config"
	"packetpath/internal/interceptor"
	"testing"

	"github.com/one-api/godivert"
)

func TestIHLConversion(t *testing.T) {
	data := []byte{69} // 0100 0101, Version: 4, Header Length: 20 bytes (5)
	got := int(data[0]&0x0f) * 4
	want := 20

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func BenchmarkForward_Outbound_Unknown(b *testing.B) {
	conn, err := godivert.New("false", godivert.LayerNetwork, 0, 0)
	if err != nil {
		b.Skipf("skipping benchmark (cannot open WinDivert handle): %v", err)
	}
	defer conn.Close()

	cfg := config.Config{}
	basePacket := []byte{
		69, 0, 0, 52, 24, 42, 64, 0, 128, 6, 0, 0,
		192, 168, 110, 79, 111, 111, 11, 111,
		42, 233, 9, 19, 207, 158, 59, 252, 0, 0, 0, 0,
		128, 2, 255, 255, 187, 162, 0, 0,
		2, 4, 5, 180, 1, 3, 3, 8, 1, 1, 4, 2,
		99, 99, 99, 99,
	}
	addr := &godivert.Address{Flags: uint8(0x02)}

	// Copy per iteration if processOutbound/processInbound mutates packet in place.
	pkt := make([]byte, len(basePacket))
	readLen := uint32(52)

	b.ReportAllocs()
	b.SetBytes(int64(readLen))
	b.ResetTimer()

	for b.Loop() {
		copy(pkt, basePacket)
		forward(cfg, readLen, pkt, conn, addr)
	}
}

func BenchmarkForward_Outbound_Known(b *testing.B) {
	conn, err := godivert.New("false", godivert.LayerNetwork, 0, 0)
	if err != nil {
		b.Skipf("skipping benchmark (cannot open WinDivert handle): %v", err)
	}
	defer conn.Close()

	cfg := config.Config{}
	basePacket := []byte{
		69, 0, 0, 52, 24, 42, 64, 0, 128, 6, 0, 0,
		192, 168, 110, 79, 111, 111, 11, 111,
		42, 233, 9, 19, 207, 158, 59, 252, 0, 0, 0, 0,
		128, 2, 255, 255, 187, 162, 0, 0,
		2, 4, 5, 180, 1, 3, 3, 8, 1, 1, 4, 2,
		99, 99, 99, 99,
	}
	addr := &godivert.Address{Flags: uint8(0x02)}

	key := interceptor.MakeSocketProgramKey("192.168.110.79", 10985, "111.111.11.111", 2323)
	interceptor.SocketProgramMap.Store(key, "example.exe")
	b.Cleanup(
		func() {
			interceptor.SocketProgramMap.Delete(key)
		},
	)

	pkt := make([]byte, len(basePacket))
	readLen := uint32(52)

	b.ReportAllocs()
	b.SetBytes(int64(readLen))
	b.ResetTimer()

	for b.Loop() {
		copy(pkt, basePacket)
		forward(cfg, readLen, pkt, conn, addr)
	}
}
