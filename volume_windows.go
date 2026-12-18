package main

import (
	"github.com/go-ole/go-ole"
	"github.com/moutend/go-wca/pkg/wca"
	"runtime"
	"syscall"
	"unsafe"
)

func systemVolume(target int) (int, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		if e, ok := err.(*ole.OleError); !ok || e.Code() != 1 {
			return 0, err
		}
	}
	defer ole.CoUninitialize()
	var devices *wca.IMMDeviceEnumerator
	if err := wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &devices); err != nil {
		return 0, err
	}
	defer devices.Release()
	var device *wca.IMMDevice
	if err := devices.GetDefaultAudioEndpoint(wca.ERender, wca.EConsole, &device); err != nil {
		return 0, err
	}
	defer device.Release()
	var endpoint *wca.IAudioEndpointVolume
	// IMMDevice::Activate takes CLSCTX by value. go-wca v0.3.0 passes its address.
	hr, _, _ := syscall.SyscallN(device.VTable().Activate, uintptr(unsafe.Pointer(device)), uintptr(unsafe.Pointer(wca.IID_IAudioEndpointVolume)), uintptr(wca.CLSCTX_ALL), 0, uintptr(unsafe.Pointer(&endpoint)))
	if hr != 0 {
		return 0, ole.NewError(hr)
	}
	defer endpoint.Release()
	if target >= 0 {
		if runtime.GOARCH == "arm64" {
			// ARM64 syscall calls do not marshal scalar float arguments into FP registers.
			var step, count uint32
			if err := endpoint.GetVolumeStepInfo(&step, &count); err != nil {
				return 0, err
			}
			if count < 2 || count > 1024 || step >= count {
				return 0, syscall.EINVAL
			}
			goal := (uint32(target)*(count-1) + 50) / 100
			for step < goal {
				if err := endpoint.VolumeStepUp(nil); err != nil {
					return 0, err
				}
				step++
			}
			for step > goal {
				if err := endpoint.VolumeStepDown(nil); err != nil {
					return 0, err
				}
				step--
			}
		} else if err := endpoint.SetMasterVolumeLevelScalar(float32(target)/100, nil); err != nil {
			return 0, err
		}
	}
	var v float32
	if err := endpoint.GetMasterVolumeLevelScalar(&v); err != nil {
		return 0, err
	}
	return int(v*100 + 0.5), nil
}
