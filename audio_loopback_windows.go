//go:build windows

package main

// Meeluisteren met een uitgang (WASAPI-loopback).
//
// Windows neemt alleen op van ingangen. De audio van een online SDR komt uit
// een uitgang — je luidsprekers — en die staat daarom niet in de lijst met
// opnameapparaten. WASAPI kent daarvoor "loopback": je opent een uitgang als
// opnameapparaat en krijgt precies de samples die eruit gaan. Dat werkt op
// elke Windows sinds Vista, zonder Stereo Mix en zonder extra software.
//
// Alles hieronder is rechtstreeks COM via syscall; er is geen cgo nodig. Een
// COM-object is een pointer naar een pointer naar een tabel met functies, dus
// een aanroep is: tabel ophalen, functie op plek n pakken, aanroepen met het
// object zelf als eerste argument.

import (
	"fmt"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"kogge/modem"
)

var (
	ole32             = syscall.NewLazyDLL("ole32.dll")
	pCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	pCoUninitialize   = ole32.NewProc("CoUninitialize")
	pCoCreateInstance = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
)

type comGUID struct {
	D1     uint32
	D2, D3 uint16
	D4     [8]byte
}

type propertyKey struct {
	fmtid comGUID
	pid   uint32
}

var (
	clsidMMDeviceEnumerator = comGUID{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = comGUID{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient         = comGUID{0x1CB9AD4C, 0xDBFA, 0x4C32, [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidIAudioCaptureClient  = comGUID{0xC8ADBD64, 0xE71E, 0x48A0, [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
	pkeyDeviceFriendlyName  = propertyKey{comGUID{0xA45C254E, 0xDF1C, 0x4EFD, [8]byte{0x80, 0x20, 0x67, 0xD1, 0x46, 0xA8, 0x50, 0xE0}}, 14}
)

const (
	eRender             = 0
	deviceStateActive   = 1
	clsctxAll           = 23
	shareModeShared     = 0
	streamFlagsLoopback = 0x00020000
	// vaste tekst achter de naam van een uitgang in de keuzelijst
	loopbackSuffix = " [meeluisteren]"
)

// vtable-plekken (0,1,2 zijn altijd QueryInterface, AddRef en Release)
const (
	mEnumEndpoints = 3 // IMMDeviceEnumerator
	mCollCount     = 3 // IMMDeviceCollection
	mCollItem      = 4
	mDevActivate   = 3 // IMMDevice
	mDevPropStore  = 4
	mStoreGetValue = 5 // IPropertyStore
	mAcInitialize  = 3 // IAudioClient
	mAcGetMixFmt   = 8
	mAcStart       = 10
	mAcStop        = 11
	mAcGetService  = 14
	mCapGetBuffer  = 3 // IAudioCaptureClient
	mCapRelease    = 4
)

func comCall(obj uintptr, idx int, a ...uintptr) uintptr {
	vtbl := *(*uintptr)(ptrVan(obj))
	fn := *(*uintptr)(ptrVan(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, a...)...)
	return r
}

func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2)
	}
}

// waveFormatEx zoals WASAPI hem teruggeeft; bij WAVE_FORMAT_EXTENSIBLE
// (tag 0xFFFE) staat het echte formaat in de eerste twee bytes van de
// SubFormat-GUID, 24 bytes verderop.
type wfx struct {
	Tag            uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	Bits           uint16
	CbSize         uint16
}

func wfxTag(p uintptr) uint16 {
	f := (*wfx)(ptrVan(p))
	if f.Tag == 0xFFFE && f.CbSize >= 22 {
		return *(*uint16)(ptrVan(p + 18 + 6))
	}
	return f.Tag
}

// renderDevice is één uitgang die als opnamebron gebruikt kan worden.
type renderDevice struct {
	name string
	idx  uint32
}

// listRenderDevices somt de uitgangen op. Een mislukking is geen fout: dan
// valt het programma gewoon terug op de gewone opnameapparaten.
func listRenderDevices() []renderDevice {
	pCoInitializeEx.Call(0, 6)
	var enum uintptr
	if r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0,
		clsctxAll, uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enum))); r != 0 || enum == 0 {
		return nil
	}
	defer comRelease(enum)

	var coll uintptr
	if comCall(enum, mEnumEndpoints, eRender, deviceStateActive, uintptr(unsafe.Pointer(&coll))) != 0 {
		return nil
	}
	defer comRelease(coll)

	var n uint32
	comCall(coll, mCollCount, uintptr(unsafe.Pointer(&n)))
	var out []renderDevice
	for i := uint32(0); i < n; i++ {
		var dev uintptr
		if comCall(coll, mCollItem, uintptr(i), uintptr(unsafe.Pointer(&dev))) != 0 {
			continue
		}
		name := deviceName(dev)
		comRelease(dev)
		if name != "" {
			out = append(out, renderDevice{name: name, idx: i})
		}
	}
	// twee gelijke uitgangen uit elkaar houden, anders wint altijd de eerste
	namen := make([]string, len(out))
	for i := range out {
		namen[i] = out[i].name
	}
	for i, n := range uniekeNamen(namen) {
		out[i].name = n
	}
	return out
}

func deviceName(dev uintptr) string {
	var store uintptr
	if comCall(dev, mDevPropStore, 0 /* STGM_READ */, uintptr(unsafe.Pointer(&store))) != 0 {
		return ""
	}
	defer comRelease(store)
	var pv [16]byte // PROPVARIANT: vt op 0, de pointer op 8
	if comCall(store, mStoreGetValue, uintptr(unsafe.Pointer(&pkeyDeviceFriendlyName)),
		uintptr(unsafe.Pointer(&pv))) != 0 {
		return ""
	}
	p := *(*uintptr)(unsafe.Pointer(&pv[8]))
	if p == 0 {
		return ""
	}
	return syscall.UTF16ToString((*[512]uint16)(ptrVan(p))[:])
}

// openRender pakt de uitgang met dit nummer opnieuw op.
func openRender(idx uint32) (dev uintptr, err error) {
	var enum uintptr
	if r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0,
		clsctxAll, uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enum))); r != 0 || enum == 0 {
		return 0, fmt.Errorf("WASAPI niet beschikbaar")
	}
	defer comRelease(enum)
	var coll uintptr
	if comCall(enum, mEnumEndpoints, eRender, deviceStateActive, uintptr(unsafe.Pointer(&coll))) != 0 {
		return 0, fmt.Errorf("geen uitgangen gevonden")
	}
	defer comRelease(coll)
	if comCall(coll, mCollItem, uintptr(idx), uintptr(unsafe.Pointer(&dev))) != 0 {
		return 0, fmt.Errorf("die uitgang bestaat niet meer")
	}
	return dev, nil
}

// wasapiFout vertaalt de foutcodes die er bij meeluisteren echt toe doen naar
// iets waar je wat aan hebt. Lukt het niet, dan moet duidelijk zijn wat de
// andere wegen zijn, anders staat de gebruiker stil.
func wasapiFout(r uintptr) string {
	const anders = " Gebruik anders \"SDR-tabblad delen\" als de SDR in de browser staat, " +
		"of zet Stereo Mix aan in het geluidsmenu van Windows."
	switch r {
	case 0x88890003: // AUDCLNT_E_WRONG_ENDPOINT_TYPE
		return "deze Windows laat meeluisteren met een uitgang niet toe." + anders
	case 0x8889000A: // AUDCLNT_E_DEVICE_IN_USE
		return "deze uitgang is door een ander programma in beslag genomen (exclusieve modus)." + anders
	case 0x88890008: // AUDCLNT_E_UNSUPPORTED_FORMAT
		return "het formaat van deze uitgang wordt niet ondersteund." + anders
	case 0x88890004: // AUDCLNT_E_DEVICE_INVALIDATED
		return "deze uitgang is verdwenen; kies hem opnieuw."
	case 0x80070005: // E_ACCESSDENIED
		return "Windows weigert toegang tot dit geluidsapparaat. Kijk bij Instellingen > " +
			"Privacy > Microfoon of toegang voor bureaubladprogramma's aanstaat."
	}
	return fmt.Sprintf("meeluisteren met deze uitgang lukt niet (0x%x).%s", r, anders)
}

// loopIn neemt op van een uitgang.
type loopIn struct {
	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
}

// IsLoopbackName meldt of deze keuze een uitgang is in plaats van een ingang.
func IsLoopbackName(dev string) bool { return strings.HasSuffix(dev, loopbackSuffix) }

func (a *loopIn) Start(dev string, cb func([]float64, int)) error {
	a.Stop()
	naam := strings.TrimSuffix(dev, loopbackSuffix)
	var idx uint32
	gevonden := false
	for _, d := range listRenderDevices() {
		if d.name == naam {
			idx, gevonden = d.idx, true
			break
		}
	}
	if !gevonden {
		return fmt.Errorf("uitgang %q niet gevonden", naam)
	}
	a.stop, a.done = make(chan struct{}), make(chan struct{})
	start := make(chan error, 1)
	go a.run(idx, cb, start)
	return <-start
}

func (a *loopIn) run(idx uint32, cb func([]float64, int), start chan error) {
	defer close(a.done)
	// COM wil per draad geïnitialiseerd worden, en de opname draait hier
	syscall.Syscall(pCoInitializeEx.Addr(), 2, 0, 6, 0)
	defer pCoUninitialize.Call()

	dev, err := openRender(idx)
	if err != nil {
		start <- err
		return
	}
	defer comRelease(dev)

	var client uintptr
	if r := comCall(dev, mDevActivate, uintptr(unsafe.Pointer(&iidIAudioClient)), clsctxAll, 0,
		uintptr(unsafe.Pointer(&client))); r != 0 {
		start <- fmt.Errorf("uitgang openen mislukt (0x%x)", r)
		return
	}
	defer comRelease(client)

	var pfmt uintptr
	if r := comCall(client, mAcGetMixFmt, uintptr(unsafe.Pointer(&pfmt))); r != 0 || pfmt == 0 {
		start <- fmt.Errorf("formaat van de uitgang onbekend (0x%x)", r)
		return
	}
	defer pCoTaskMemFree.Call(pfmt)
	f := (*wfx)(ptrVan(pfmt))
	tag := wfxTag(pfmt)
	ch, rate, bits := int(f.Channels), int(f.SamplesPerSec), int(f.Bits)
	if ch < 1 || rate < 4000 {
		start <- fmt.Errorf("onwerkbaar formaat van de uitgang")
		return
	}

	// buffer van een halve seconde, in eenheden van 100 ns
	if r := comCall(client, mAcInitialize, shareModeShared, streamFlagsLoopback,
		uintptr(5_000_000), 0, pfmt, 0); r != 0 {
		start <- fmt.Errorf("%s", wasapiFout(r))
		return
	}
	var cap uintptr
	if r := comCall(client, mAcGetService, uintptr(unsafe.Pointer(&iidIAudioCaptureClient)),
		uintptr(unsafe.Pointer(&cap))); r != 0 {
		start <- fmt.Errorf("%s", wasapiFout(r))
		return
	}
	defer comRelease(cap)
	if r := comCall(client, mAcStart); r != 0 {
		start <- fmt.Errorf("opname starten mislukt (0x%x)", r)
		return
	}
	defer comCall(client, mAcStop)
	start <- nil

	// Alles wordt hier al naar 12 kHz gebracht: de mixer van Windows levert
	// meestal 44,1 of 48 kHz, en 44,1 is geen geheel veelvoud daarvan.
	var res *modem.Resampler
	if rate != modem.FS {
		res = modem.NewResampler(rate)
	}
	for {
		select {
		case <-a.stop:
			return
		default:
		}
		var pData uintptr
		var frames, flags uint32
		r := comCall(cap, mCapGetBuffer, uintptr(unsafe.Pointer(&pData)),
			uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0)
		if r != 0 || frames == 0 {
			// AUDCLNT_S_BUFFER_EMPTY (0x08890001) is normaal: even wachten
			time.Sleep(10 * time.Millisecond)
			if r != 0 && r != 0x08890001 {
				return
			}
			continue
		}
		x := make([]float64, frames)
		silent := flags&0x2 != 0 // AUDCLNT_BUFFERFLAGS_SILENT
		if !silent && pData != 0 {
			bp := uintptr(bits / 8)
			for i := uint32(0); i < frames; i++ {
				fr := pData + uintptr(i)*uintptr(ch)*bp
				s := 0.0
				for c := 0; c < ch; c++ { // kanalen middelen: dit is weergave-audio
					o := fr + uintptr(c)*bp
					switch {
					case tag == 3 && bits == 32: // IEEE drijvende komma
						s += float64(*(*float32)(ptrVan(o)))
					case tag == 3 && bits == 64:
						s += *(*float64)(ptrVan(o))
					case tag == 1 && bits == 16:
						s += float64(*(*int16)(ptrVan(o))) / 32768
					case tag == 1 && bits == 32:
						s += float64(*(*int32)(ptrVan(o))) / 2147483648
					case tag == 1 && bits == 24:
						b := (*[3]byte)(ptrVan(o))
						v := int32(b[0])<<8 | int32(b[1])<<16 | int32(b[2])<<24
						s += float64(v>>8) / 8388608
					}
				}
				x[i] = s / float64(ch)
			}
		}
		comCall(cap, mCapRelease, uintptr(frames))
		if res != nil {
			x = res.Process(x)
		}
		if len(x) > 0 {
			cb(x, modem.FS)
		}
	}
}

func (a *loopIn) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stop == nil {
		return
	}
	close(a.stop)
	<-a.done
	a.stop, a.done = nil, nil
}
