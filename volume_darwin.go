//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework CoreAudio
#include <CoreAudio/CoreAudio.h>
#include <AudioToolbox/AudioHardwareService.h>
static OSStatus outputVolume(int target, Float32 *volume) {
 AudioDeviceID device = kAudioObjectUnknown;
 AudioObjectPropertyAddress address = {kAudioHardwarePropertyDefaultOutputDevice,kAudioObjectPropertyScopeGlobal,kAudioObjectPropertyElementMain};
 UInt32 size = sizeof(device);
 OSStatus result=AudioObjectGetPropertyData(kAudioObjectSystemObject,&address,0,NULL,&size,&device);
 if(result)return result;
 address.mSelector=kAudioHardwareServiceDeviceProperty_VirtualMainVolume;
 address.mScope=kAudioDevicePropertyScopeOutput;
 Boolean writable=false;
 result=AudioObjectIsPropertySettable(device,&address,&writable);
 if(result||!writable)return kAudioHardwareUnsupportedOperationError;
 size=sizeof(*volume);
 if(target>=0){
 *volume=target/100.0f;
 result=AudioObjectSetPropertyData(device,&address,0,NULL,size,volume);
 if(result)return result;
 }
 return AudioObjectGetPropertyData(device,&address,0,NULL,&size,volume);
}
*/
import "C"
import "fmt"

func systemVolume(target int) (int, error) {
	var level C.Float32
	if status := C.outputVolume(C.int(target), &level); status != 0 {
		return 0, fmt.Errorf("CoreAudio: %d", status)
	}
	return int(level*100 + 0.5), nil
}
