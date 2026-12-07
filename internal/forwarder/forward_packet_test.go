package forwarder

import (
	"encoding/binary"
	"net"
	"packetpath/internal/config"
	"packetpath/internal/interceptor"
	"testing"

	"github.com/one-api/godivert"
)

func newTestDivertConn(tb testing.TB) *godivert.Divert {
	tb.Helper()
	conn, err := godivert.New("false", godivert.LayerNetwork, 0, 0)
	if err != nil {
		tb.Skipf("skipping test (cannot open WinDivert handle): %v", err)
	}
	tb.Cleanup(
		func() {
			conn.Close()
		},
	)
	return conn
}

func newOutboundPacket() []byte {
	return []byte{
		69, 0, 0, 52, 24, 42, 64, 0, 128, 6, 0, 0,
		192, 168, 110, 79, 111, 111, 11, 111,
		42, 233, 9, 19, 207, 158, 59, 252, 0, 0, 0, 0,
		128, 2, 255, 255, 187, 162, 0, 0,
		2, 4, 5, 180, 1, 3, 3, 8, 1, 1, 4, 2,
		99, 99, 99, 99,
	}
}

func TestIHLConversion(t *testing.T) {
	data := []byte{69} // 0100 0101, Version: 4, Header Length: 20 bytes (5)
	got := int(data[0]&0x0f) * 4
	want := 20

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestForward_Outbound_Unknown(t *testing.T) {
	conn := newTestDivertConn(t)
	cfg := config.Config{}
	basePacket := newOutboundPacket()
	addr := &godivert.Address{Flags: uint8(0x02)}

	srcPort := uint16(10985)
	dstIP := []byte{111, 111, 11, 111}
	dstPort := uint16(2323)

	pkt := make([]byte, len(basePacket))
	readLen := uint32(len(basePacket))
	copy(pkt, basePacket)

	ctx := &PacketContext{
		IHL:          20,
		TcpHeaderLen: 32,
		ReadLen:      readLen,
		Packet:       pkt,
		Addr:         addr,
		Conn:         conn,
		Cfg:          cfg,
	}

	processOutbound(ctx)

	if gotDst := ctx.Packet[16:20]; !net.IP(gotDst).Equal(dstIP) {
		t.Errorf("got %v, want %v", gotDst, dstIP)
	}
	if gotPort := binary.BigEndian.Uint16(ctx.Packet[ctx.IHL+2 : ctx.IHL+4]); gotPort != dstPort {
		t.Errorf("got %v, want %v", gotPort, srcPort)
	}
	if _, ok := OriginTargetMap.Load(srcPort); ok {
		t.Errorf("got %v, want nil", srcPort)
	}
}

func TestForward_Outbound_Known(t *testing.T) {
	conn := newTestDivertConn(t)
	basePacket := newOutboundPacket()
	addr := &godivert.Address{Flags: uint8(0x02)}

	srcPort := uint16(10985)

	relayIp := "10.0.0.5"
	relayPort := uint16(9000)
	cfg := config.Config{
		RelayIp:   relayIp,
		RelayPort: relayPort,
	}

	pkt := make([]byte, len(basePacket))
	readLen := uint32(len(pkt))
	copy(pkt, basePacket)

	key := interceptor.MakeSocketProgramKey(net.IP(pkt[12:16]).String(), srcPort, net.IP(pkt[16:20]).String(), 2323)

	interceptor.SocketProgramMap.Store(key, "example.exe")
	t.Cleanup(
		func() {
			interceptor.SocketProgramMap.Delete(key)
		},
	)

	ctx := &PacketContext{
		IHL:          20,
		TcpHeaderLen: 32,
		ReadLen:      readLen,
		Packet:       pkt,
		Addr:         addr,
		Conn:         conn,
		Cfg:          cfg,
	}

	processOutbound(ctx)

	wantIp := net.ParseIP(relayIp).To4()
	if gotDst := ctx.Packet[16:20]; !net.IP(gotDst).Equal(wantIp) {
		t.Fatalf("got %v, want %v", gotDst, wantIp)
	}
	if gotPort := binary.BigEndian.Uint16(ctx.Packet[ctx.IHL+2 : ctx.IHL+4]); gotPort != relayPort {
		t.Fatalf("got %v, want %v", gotPort, relayPort)
	}
	if _, ok := OriginTargetMap.Load(srcPort); !ok {
		t.Fatalf("expected OriginTargetMap entry for srcPort %d", srcPort)
	}
}

func BenchmarkForward_Outbound_Unknown_RealSend(b *testing.B) {
	conn := newTestDivertConn(b)

	cfg := config.Config{}
	basePacket := newOutboundPacket()
	addr := &godivert.Address{Flags: uint8(0x02)}

	// Copy per iteration if processOutbound/processInbound mutates packet in place.
	pkt := make([]byte, len(basePacket))
	readLen := uint32(len(pkt))

	b.ReportAllocs()
	b.SetBytes(int64(readLen))
	b.ResetTimer()

	for b.Loop() {
		copy(pkt, basePacket)
		forward(cfg, readLen, pkt, conn, addr)
	}
}

func BenchmarkForward_Outbound_Unknown_NoopSend(b *testing.B) {

	cfg := config.Config{}
	basePacket := newOutboundPacket()
	addr := &godivert.Address{Flags: uint8(0x02)}

	// Copy per iteration if processOutbound/processInbound mutates packet in place.
	pkt := make([]byte, len(basePacket))
	readLen := uint32(len(pkt))

	b.ReportAllocs()
	b.SetBytes(int64(readLen))
	b.ResetTimer()

	for b.Loop() {
		copy(pkt, basePacket)
		forward(cfg, readLen, pkt, nil, addr)
	}
}

func BenchmarkForward_Outbound_Known_RealSend(b *testing.B) {
	conn := newTestDivertConn(b)

	cfg := config.Config{}
	basePacket := newOutboundPacket()
	addr := &godivert.Address{Flags: uint8(0x02)}

	pkt := make([]byte, len(basePacket))
	copy(pkt, basePacket)
	readLen := uint32(len(pkt))

	key := interceptor.MakeSocketProgramKey(net.IP(pkt[12:16]).String(), 10985, net.IP(pkt[16:20]).String(), 2323)
	interceptor.SocketProgramMap.Store(key, "example.exe")
	b.Cleanup(
		func() {
			interceptor.SocketProgramMap.Delete(key)
		},
	)

	b.ReportAllocs()
	b.SetBytes(int64(readLen))
	b.ResetTimer()

	for b.Loop() {
		copy(pkt, basePacket)
		forward(cfg, readLen, pkt, conn, addr)
	}
}

func BenchmarkForward_Outbound_Known_NoopSend(b *testing.B) {
	cfg := config.Config{}
	basePacket := newOutboundPacket()
	addr := &godivert.Address{Flags: uint8(0x02)}

	pkt := make([]byte, len(basePacket))
	copy(pkt, basePacket)
	readLen := uint32(len(pkt))

	key := interceptor.MakeSocketProgramKey(net.IP(pkt[12:16]).String(), 10985, net.IP(pkt[16:20]).String(), 2323)
	interceptor.SocketProgramMap.Store(key, "example.exe")
	b.Cleanup(
		func() {
			interceptor.SocketProgramMap.Delete(key)
		},
	)

	b.ReportAllocs()
	b.SetBytes(int64(readLen))
	b.ResetTimer()

	for b.Loop() {
		copy(pkt, basePacket)
		forward(cfg, readLen, pkt, nil, addr)
	}
}
