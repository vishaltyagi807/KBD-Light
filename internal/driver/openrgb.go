package driver

// A minimal client for the OpenRGB SDK server, which already supports a large
// range of RGB keyboards on Linux and Windows.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"kbdlight/internal/light"
)

const (
	orgbCount         = 0
	orgbData          = 1
	orgbVersion       = 40
	orgbClientName    = 50
	orgbUpdateLEDs    = 1050
	orgbCustomMode    = 1100
	orgbTypeKeyboard  = 5
	orgbMaxPacket     = 16 << 20
	orgbOurProtocol   = 1
	orgbTimeout       = 2 * time.Second
	orgbDefaultServer = "127.0.0.1:6742"
)

func openRGBAddr() string {
	if a := os.Getenv("OPENRGB_ADDR"); a != "" {
		return a
	}
	return orgbDefaultServer
}

type orgbConn struct {
	mu   sync.Mutex
	conn net.Conn
}

func (c *orgbConn) send(dev, id uint32, data []byte) error {
	c.conn.SetDeadline(time.Now().Add(orgbTimeout))
	p := append([]byte("ORGB"), make([]byte, 12)...)
	binary.LittleEndian.PutUint32(p[4:], dev)
	binary.LittleEndian.PutUint32(p[8:], id)
	binary.LittleEndian.PutUint32(p[12:], uint32(len(data)))
	_, err := c.conn.Write(append(p, data...))
	return err
}

// recv returns the payload of the next packet with the given id, skipping
// unsolicited notifications from the server.
func (c *orgbConn) recv(id uint32) ([]byte, error) {
	for {
		head := make([]byte, 16)
		if _, err := io.ReadFull(c.conn, head); err != nil {
			return nil, err
		}
		size := binary.LittleEndian.Uint32(head[12:])
		if string(head[:4]) != "ORGB" || size > orgbMaxPacket {
			return nil, errors.New("invalid packet from server")
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(c.conn, data); err != nil {
			return nil, err
		}
		if binary.LittleEndian.Uint32(head[8:]) == id {
			return data, nil
		}
	}
}

func (c *orgbConn) request(dev, id uint32, data []byte) ([]byte, error) {
	if err := c.send(dev, id, data); err != nil {
		return nil, err
	}
	return c.recv(id)
}

// OpenRGB lists the keyboards known to an OpenRGB server.
func OpenRGB(addr string) ([]light.Device, error) {
	conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("no server at %s (start OpenRGB with its SDK server to use it)", addr)
	}
	c := &orgbConn{conn: conn}
	devs, err := c.keyboards()
	if err != nil || len(devs) == 0 {
		conn.Close()
		if err == nil {
			err = errors.New("server is running but reports no keyboard")
		}
		return nil, err
	}
	return devs, nil
}

func (c *orgbConn) keyboards() ([]light.Device, error) {
	if err := c.send(0, orgbClientName, []byte("kbdlight\x00")); err != nil {
		return nil, err
	}
	u32 := binary.LittleEndian.AppendUint32
	reply, err := c.request(0, orgbVersion, u32(nil, orgbOurProtocol))
	if err != nil || len(reply) < 4 {
		return nil, fmt.Errorf("version request failed: %v", err)
	}
	version := min(orgbOurProtocol, binary.LittleEndian.Uint32(reply))
	reply, err = c.request(0, orgbCount, nil)
	if err != nil || len(reply) < 4 {
		return nil, fmt.Errorf("controller count failed: %v", err)
	}
	var out []light.Device
	for i := range binary.LittleEndian.Uint32(reply) {
		var arg []byte
		if version > 0 {
			arg = u32(nil, version)
		}
		data, err := c.request(i, orgbData, arg)
		if err != nil {
			return nil, err
		}
		info, kind, err := parseController(data, version)
		if err != nil {
			return nil, err
		}
		lower := strings.ToLower(info.Name)
		if (kind != orgbTypeKeyboard && !strings.Contains(lower, "keyboard") && !strings.Contains(lower, "laptop")) || len(info.Zones) == 0 {
			continue
		}
		info.ID = fmt.Sprintf("openrgb:%d:%s", i, info.Name)
		out = append(out, &orgbDevice{conn: c, index: i, info: info})
	}
	return out, nil
}

// reader walks a packet, remembering the first out-of-bounds access.
type reader struct {
	b   []byte
	bad bool
}

func (r *reader) take(n int) []byte {
	if r.bad || n > len(r.b) {
		r.bad = true
		return make([]byte, min(n, 8))
	}
	out := r.b[:n]
	r.b = r.b[n:]
	return out
}
func (r *reader) u16() int { return int(binary.LittleEndian.Uint16(r.take(2))) }
func (r *reader) u32() int { return int(binary.LittleEndian.Uint32(r.take(4))) }
func (r *reader) str() string {
	n := r.u16()
	return strings.TrimRight(string(r.take(n)), "\x00")
}

// parseController reads the name and LED list from a controller data packet.
func parseController(data []byte, version uint32) (light.Info, int, error) {
	r := &reader{b: data}
	info := light.Info{Driver: "OpenRGB", RGB: true, MaxFPS: 20}
	r.u32() // data size
	kind := r.u32()
	info.Name = r.str()
	if version >= 1 {
		r.str() // vendor
	}
	for range 4 { // description, version, serial, location
		r.str()
	}
	modes := r.u16()
	r.u32() // active mode
	for range modes {
		if r.bad {
			break
		}
		r.str()
		r.take(9 * 4) // value, flags, speeds, colour limits, speed, direction, colour mode
		r.take(4 * r.u16())
	}
	zones := r.u16()
	for range zones {
		if r.bad {
			break
		}
		r.str()
		r.take(4 * 4)
		r.take(r.u16()) // matrix map
	}
	leds := r.u16()
	for range leds {
		if r.bad {
			break
		}
		info.Zones = append(info.Zones, r.str())
		r.u32()
	}
	if r.bad {
		return info, 0, errors.New("malformed controller data")
	}
	return info, kind, nil
}

type orgbDevice struct {
	conn   *orgbConn
	index  uint32
	info   light.Info
	custom bool
}

// Close drops the server connection, which all its devices share.
func (d *orgbDevice) Close() error { return d.conn.conn.Close() }

func (d *orgbDevice) Info() light.Info { return d.info }

func (d *orgbDevice) Apply(colors []light.Color, brightness int) error {
	d.conn.mu.Lock()
	defer d.conn.mu.Unlock()
	if !d.custom {
		if err := d.conn.send(d.index, orgbCustomMode, nil); err != nil {
			return err
		}
		d.custom = true
	}
	n := len(colors)
	p := binary.LittleEndian.AppendUint32(nil, uint32(4+2+4*n))
	p = binary.LittleEndian.AppendUint16(p, uint16(n))
	for _, c := range colors {
		c = c.Scale(brightness)
		p = append(p, c.R, c.G, c.B, 0)
	}
	return d.conn.send(d.index, orgbUpdateLEDs, p)
}
