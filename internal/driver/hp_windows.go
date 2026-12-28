package driver

// Four-zone keyboards on HP Omen and Victus laptops, driven through the HP
// firmware WMI interface. The command numbers and buffer layout follow what the
// OmenMon project documents.

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows/registry"

	"kbdlight/internal/light"
)

const (
	hpKeyboard     = 0x20009
	hpGetColors    = 0x02
	hpSetColors    = 0x03
	hpSetBacklight = 0x05
	hpHasBacklight = 0x01

	hpBacklightOn  = 0xE4
	hpBacklightOff = 0x64

	hpTableSize   = 128
	hpColorOffset = 25
)

// Firmware zone numbers, listed left to right for display.
var hpZones = []struct {
	name  string
	index int
}{{"Left", 2}, {"WASD", 3}, {"Middle", 1}, {"Right", 0}}

type wmiRequest struct {
	command, kind uint32
	in            []byte
	outSize       int
	reply         chan wmiReply
}

type wmiReply struct {
	data []byte
	err  error
}

// COM objects belong to the thread that created them, so one goroutine locked
// to its thread serves every request.
func startWMI() (chan<- wmiRequest, error) {
	requests := make(chan wmiRequest)
	ready := make(chan error)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
			// S_FALSE means COM was already initialised on this thread.
			var oleErr *ole.OleError
			if !errors.As(err, &oleErr) || oleErr.Code() != 1 {
				ready <- err
				return
			}
		}
		defer ole.CoUninitialize()

		service, err := connectWMI()
		ready <- err
		if err != nil {
			return
		}
		for r := range requests {
			data, err := hpCall(service, r)
			r.reply <- wmiReply{data, err}
		}
		service.Release()
	}()
	return requests, <-ready
}

func connectWMI() (*ole.IDispatch, error) {
	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return nil, err
	}
	defer unknown.Release()
	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, err
	}
	defer locator.Release()
	v, err := oleutil.CallMethod(locator, "ConnectServer", nil, `root\wmi`)
	if err != nil {
		return nil, err
	}
	return v.ToIDispatch(), nil
}

// object calls a method or reads a property that yields a COM object.
func object(v *ole.VARIANT, err error) (*ole.IDispatch, error) {
	if err != nil {
		return nil, err
	}
	d := v.ToIDispatch()
	if d == nil {
		return nil, errors.New("WMI returned no object")
	}
	return d, nil
}

func hpCall(service *ole.IDispatch, r wmiRequest) ([]byte, error) {
	dataClass, err := object(oleutil.CallMethod(service, "Get", "hpqBDataIn"))
	if err != nil {
		return nil, fmt.Errorf("HP firmware interface: %w", err)
	}
	defer dataClass.Release()
	data, err := object(oleutil.CallMethod(dataClass, "SpawnInstance_"))
	if err != nil {
		return nil, err
	}
	defer data.Release()
	for _, p := range []struct {
		name  string
		value any
	}{
		{"Sign", []byte("SECU")},
		{"Command", int32(r.command)},
		{"CommandType", int32(r.kind)},
		{"Size", int32(len(r.in))},
		{"hpqBData", r.in},
	} {
		if _, err := oleutil.PutProperty(data, p.name, p.value); err != nil {
			return nil, fmt.Errorf("set %s: %w", p.name, err)
		}
	}

	method := fmt.Sprintf("hpqBIOSInt%d", r.outSize)
	bios, err := object(oleutil.CallMethod(service, "Get", `hpqBIntM.InstanceName='ACPI\\PNP0C14\\0_0'`))
	if err != nil {
		return nil, fmt.Errorf("HP firmware interface: %w", err)
	}
	defer bios.Release()
	methods, err := object(oleutil.GetProperty(bios, "Methods_"))
	if err != nil {
		return nil, err
	}
	defer methods.Release()
	item, err := object(oleutil.CallMethod(methods, "Item", method))
	if err != nil {
		return nil, err
	}
	defer item.Release()
	inClass, err := object(oleutil.GetProperty(item, "InParameters"))
	if err != nil {
		return nil, err
	}
	defer inClass.Release()
	in, err := object(oleutil.CallMethod(inClass, "SpawnInstance_"))
	if err != nil {
		return nil, err
	}
	defer in.Release()
	if _, err := oleutil.PutProperty(in, "InData", data); err != nil {
		return nil, err
	}

	result, err := object(oleutil.CallMethod(bios, "ExecMethod_", method, in))
	if err != nil {
		return nil, fmt.Errorf("HP firmware call (run as administrator): %w", err)
	}
	defer result.Release()
	out, err := object(oleutil.GetProperty(result, "OutData"))
	if err != nil {
		return nil, err
	}
	defer out.Release()
	code, err := oleutil.GetProperty(out, "rwReturnCode")
	if err != nil {
		return nil, err
	}
	if code.Val != 0 {
		return nil, fmt.Errorf("HP firmware returned error %d", code.Val)
	}
	if r.outSize == 0 {
		return nil, nil
	}
	v, err := oleutil.GetProperty(out, "Data")
	if err != nil {
		return nil, err
	}
	defer v.Clear()
	array := v.ToArray()
	if array == nil {
		return nil, errors.New("HP firmware returned no data")
	}
	return array.ToByteArray(), nil
}

type hpDevice struct {
	requests chan<- wmiRequest
	table    []byte
}

func (d *hpDevice) call(kind uint32, in []byte, outSize int) ([]byte, error) {
	r := wmiRequest{hpKeyboard, kind, in, outSize, make(chan wmiReply, 1)}
	d.requests <- r
	reply := <-r.reply
	return reply.data, reply.err
}

func platformDevices() ([]light.Device, []string) {
	d, err := newHP()
	if err != nil {
		return nil, []string{"HP Omen/Victus: " + err.Error()}
	}
	return []light.Device{d}, nil
}

func newHP() (*hpDevice, error) {
	requests, err := startWMI()
	if err != nil {
		return nil, err
	}
	d := &hpDevice{requests: requests}
	support, err := d.call(hpHasBacklight, make([]byte, 4), 4)
	if err == nil && (len(support) == 0 || support[0]&1 == 0) {
		err = errors.New("firmware reports no controllable RGB backlight")
	}
	if err == nil {
		d.table, err = d.call(hpGetColors, make([]byte, 4), hpTableSize)
	}
	if err == nil && len(d.table) < hpTableSize {
		err = errors.New("colour table too short")
	}
	if err != nil {
		close(requests)
		return nil, err
	}
	return d, nil
}

func (d *hpDevice) Info() light.Info {
	info := light.Info{ID: "hp-wmi", Name: "HP Omen/Victus keyboard", Driver: "HP firmware (WMI)", RGB: true, MaxFPS: 10}
	if key, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, registry.QUERY_VALUE); err == nil {
		board, _, _ := key.GetStringValue("BaseBoardProduct")
		key.Close()
		info.DefaultLayout = hpLayout(board)
	}
	for _, z := range hpZones {
		info.Zones = append(info.Zones, z.name)
	}
	return info
}

func (d *hpDevice) Apply(colors []light.Color, brightness int) error {
	state := byte(hpBacklightOn)
	if brightness == 0 {
		state = hpBacklightOff
	}
	if _, err := d.call(hpSetBacklight, []byte{state, 0, 0, 0}, 0); err != nil {
		return err
	}
	// The firmware has no brightness levels, so dim the colours instead.
	for i, z := range hpZones {
		if i < len(colors) {
			c := colors[i].Scale(brightness)
			copy(d.table[hpColorOffset+3*z.index:], []byte{c.R, c.G, c.B})
		}
	}
	_, err := d.call(hpSetColors, d.table, 0)
	return err
}
