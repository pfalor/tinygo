//go:build (nrf52 || nrf52833 || nrf52840) && softdevice

package deepsleep

import _ "unsafe"

//go:linkname softDeviceEnabled runtime.isSoftDeviceEnabled
func softDeviceEnabled() bool
