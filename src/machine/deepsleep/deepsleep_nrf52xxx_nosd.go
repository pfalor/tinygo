//go:build (nrf52 || nrf52833 || nrf52840) && !softdevice

package deepsleep

func softDeviceEnabled() bool {
	return false
}
