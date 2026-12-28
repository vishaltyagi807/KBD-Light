package driver

import (
	"encoding/binary"
	"io"
	"net"
	"testing"

	"kbdlight/internal/light"
)

// controller builds a protocol 1 controller data packet with two LEDs.
func controller() []byte {
	le := binary.LittleEndian
	var p []byte
	str := func(s string) {
		p = le.AppendUint16(p, uint16(len(s)+1))
		p = append(append(p, s...), 0)
	}
	p = le.AppendUint32(p, 0)
	p = le.AppendUint32(p, orgbTypeKeyboard)
	str("Test Keyboard")
	for range 5 {
		str("x")
	}
	p = le.AppendUint16(p, 1) // modes
	p = le.AppendUint32(p, 0)
	str("Direct")
	p = append(p, make([]byte, 36)...)
	p = le.AppendUint16(p, 1)
	p = le.AppendUint32(p, 0)
	p = le.AppendUint16(p, 1) // zones
	str("Board")
	p = append(p, make([]byte, 16)...)
	p = le.AppendUint16(p, 0)
	p = le.AppendUint16(p, 2) // LEDs
	for _, n := range []string{"Esc", "F1"} {
		str(n)
		p = le.AppendUint32(p, 0)
	}
	return p
}

func TestOpenRGB(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	updates := make(chan []byte, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		srv := &orgbConn{conn: conn}
		for {
			head := make([]byte, 16)
			if _, err := io.ReadFull(conn, head); err != nil {
				return
			}
			dev := binary.LittleEndian.Uint32(head[4:])
			id := binary.LittleEndian.Uint32(head[8:])
			body := make([]byte, binary.LittleEndian.Uint32(head[12:]))
			io.ReadFull(conn, body)
			switch id {
			case orgbVersion, orgbCount:
				srv.send(dev, id, []byte{1, 0, 0, 0})
			case orgbData:
				srv.send(dev, id, controller())
			case orgbUpdateLEDs:
				updates <- body
			}
		}
	}()
	devs, err := OpenRGB(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if info := devs[0].Info(); info.Name != "Test Keyboard" || len(info.Zones) != 2 || info.Zones[1] != "F1" {
		t.Fatalf("%+v", info)
	}
	if err := devs[0].Apply([]light.Color{{R: 200}, {B: 100}}, 50); err != nil {
		t.Fatal(err)
	}
	want := []byte{14, 0, 0, 0, 2, 0, 100, 0, 0, 0, 0, 0, 50, 0}
	if got := <-updates; string(got) != string(want) {
		t.Fatalf("got %v", got)
	}
}

func TestParseTruncated(t *testing.T) {
	full := controller()
	for n := range len(full) {
		if _, _, err := parseController(full[:n], 1); err == nil {
			t.Fatalf("truncation at %d accepted", n)
		}
	}
}
