// Package sensor measures microphone loudness through WASAPI.
package sensor

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	pollInterval   = 5 * time.Millisecond
	bufferDuration = 100 * 10_000 // 100 ms in WASAPI's 100 ns units

	clsctxAll    = 0x17
	eCapture     = 1
	eConsole     = 0
	bufferSilent = 0x2

	hrChangedMode       = 0x80010106
	hrAccessDenied      = 0x80070005
	hrNotFound          = 0x80070490
	hrDeviceInvalidated = 0x88890004
	hrDeviceInUse       = 0x8889000A
)

// Errors a user can act on. Match them with errors.Is.
var (
	ErrNoMicrophone = errors.New("no microphone found")
	ErrAccessDenied = errors.New("Windows is blocking microphone access")
	ErrDisconnected = errors.New("the microphone was disconnected or changed")
	ErrInUse        = errors.New("another app has exclusive use of the microphone")
)

var (
	ole32            = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx   = ole32.NewProc("CoInitializeEx")
	coUninitialize   = ole32.NewProc("CoUninitialize")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
	coTaskMemFree    = ole32.NewProc("CoTaskMemFree")

	clsidDeviceEnumerator = syscall.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidDeviceEnumerator   = syscall.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidAudioClient        = syscall.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidCaptureClient      = syscall.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
)

// Vtable slots, counted from IUnknown.
const (
	slotRelease = 2

	enumeratorGetDefaultEndpoint = 4
	deviceActivate               = 3

	clientInitialize   = 3
	clientGetMixFormat = 8
	clientStart        = 10
	clientStop         = 11
	clientGetService   = 14

	captureGetBuffer         = 3
	captureReleaseBuffer     = 4
	captureGetNextPacketSize = 5
)

// comObject is any COM interface: a pointer to a table of methods.
type comObject struct {
	vtbl *[15]uintptr
}

// call invokes a method. The directive keeps pointers passed as uintptr alive
// and in place for the duration of the call.
//
//go:uintptrescapes
func (o *comObject) call(slot int, args ...uintptr) uint32 {
	hr, _, _ := syscall.SyscallN(o.vtbl[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return uint32(hr)
}

func (o *comObject) release() { o.call(slotRelease) }

// check turns a failed HRESULT into an error.
func check(action string, hr uint32) error {
	if int32(hr) >= 0 {
		return nil
	}
	switch hr {
	case hrNotFound:
		return ErrNoMicrophone
	case hrAccessDenied:
		return ErrAccessDenied
	case hrDeviceInvalidated:
		return ErrDisconnected
	case hrDeviceInUse:
		return ErrInUse
	}
	return fmt.Errorf("%s failed (0x%08X)", action, hr)
}

// Microphone is the default Windows recording device.
type Microphone struct{}

// Listen calls emit with the peak level (0..1) of every captured packet. It
// blocks until ctx is cancelled, returning nil, or until capture fails.
func (Microphone) Listen(ctx context.Context, emit func(peak float64)) error {
	// COM initialisation belongs to an OS thread, so stay on one.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	r, _, _ := coInitializeEx.Call(0, 0)
	if hr := uint32(r); hr != hrChangedMode {
		if err := check("starting COM", hr); err != nil {
			return err
		}
		defer coUninitialize.Call()
	}

	client, f, err := openMicrophone()
	if err != nil {
		return err
	}
	defer client.release()

	var capture *comObject
	hr := client.call(clientGetService, uintptr(unsafe.Pointer(&iidCaptureClient)), uintptr(unsafe.Pointer(&capture)))
	if err := check("opening the capture stream", hr); err != nil {
		return err
	}
	defer capture.release()

	if err := check("starting the microphone", client.call(clientStart)); err != nil {
		return err
	}
	defer client.call(clientStop)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := drain(capture, f, emit); err != nil {
				return err
			}
		}
	}
}

// openMicrophone returns an initialised IAudioClient and its sample format.
func openMicrophone() (*comObject, format, error) {
	var enumerator *comObject
	r, _, _ := coCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
	if err := check("listing audio devices", uint32(r)); err != nil {
		return nil, format{}, err
	}
	defer enumerator.release()

	var device *comObject
	hr := enumerator.call(enumeratorGetDefaultEndpoint, eCapture, eConsole, uintptr(unsafe.Pointer(&device)))
	if err := check("finding the default microphone", hr); err != nil {
		return nil, format{}, err
	}
	defer device.release()

	var client *comObject
	hr = device.call(deviceActivate, uintptr(unsafe.Pointer(&iidAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&client)))
	if err := check("opening the microphone", hr); err != nil {
		return nil, format{}, err
	}

	f, err := initialize(client)
	if err != nil {
		client.release()
		return nil, format{}, err
	}
	return client, f, nil
}

func initialize(client *comObject) (format, error) {
	var wave *byte
	hr := client.call(clientGetMixFormat, uintptr(unsafe.Pointer(&wave)))
	if err := check("reading the microphone format", hr); err != nil {
		return format{}, err
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(wave)))

	// WAVEFORMATEX is 18 bytes; its last field says how many more follow.
	const headerSize = 18
	extra := *(*uint16)(unsafe.Add(unsafe.Pointer(wave), 16))
	f, err := parseFormat(unsafe.Slice(wave, headerSize+int(extra)))
	if err != nil {
		return format{}, err
	}

	hr = client.call(clientInitialize, 0, 0, bufferDuration, 0, uintptr(unsafe.Pointer(wave)), 0)
	return f, check("configuring the microphone", hr)
}

// drain emits one peak for each packet waiting in the capture buffer.
func drain(capture *comObject, f format, emit func(float64)) error {
	for {
		var pending uint32
		hr := capture.call(captureGetNextPacketSize, uintptr(unsafe.Pointer(&pending)))
		if err := check("reading the microphone", hr); err != nil {
			return err
		}
		if pending == 0 {
			return nil
		}

		var data *byte
		var frames, flags uint32
		hr = capture.call(captureGetBuffer, uintptr(unsafe.Pointer(&data)),
			uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0)
		if err := check("reading the microphone", hr); err != nil {
			return err
		}
		if frames == 0 {
			return nil
		}

		var p float64
		if flags&bufferSilent == 0 && data != nil {
			p = f.peak(unsafe.Slice(data, int(frames)*f.blockAlign))
		}
		if err := check("reading the microphone", capture.call(captureReleaseBuffer, uintptr(frames))); err != nil {
			return err
		}
		emit(p)
	}
}
