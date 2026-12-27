package main

import (
	"image/color"
	"runtime"
	"strings"
	"syscall"
	"unicode"
	"unsafe"
)

const siocgiwessid = 0x8B1B // Linux wireless extensions, get current ESSID.

// The Linux ARM64/AMD64 iwreq layout: interface name (16 bytes), then a
// 16-byte iw_point (pointer, length, flags and alignment padding).
// This is a read-only local ioctl; it does not scan, connect or set Wi-Fi.
func queryWiFiSSID(iface string) string {
	if iface == "" || len(iface) >= 16 {
		return ""
	}
	var buf [33]byte
	var req struct {
		Name   [16]byte
		Data   unsafe.Pointer
		Length uint16
		Flags  uint16
		Pad    [4]byte
	}
	if unsafe.Sizeof(req) != 32 {
		return ""
	}
	copy(req.Name[:], iface)
	req.Data = unsafe.Pointer(&buf[0])
	req.Length = 32
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return ""
	}
	defer syscall.Close(fd)
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(siocgiwessid), uintptr(unsafe.Pointer(&req)))
	runtime.KeepAlive(&buf)
	if errno != 0 {
		return ""
	}
	return decodeSSID(buf[:], req.Length, req.Flags)
}

// SSID is bytes (not necessarily UTF-8); render control/format runes safely.
func decodeSSID(b []byte, length, flags uint16) string {
	if flags == 0 || length == 0 || int(length) > len(b) {
		return ""
	}
	raw := strings.TrimRight(string(b[:length]), string(rune(0)))
	if raw == "" || len(raw) > 32 {
		return ""
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '�'
		}
		return r
	}, strings.ToValidUTF8(raw, "�"))
}

func netLabel(m metrics) string {
	if !m.Online {
		return "SEM REDE"
	}
	switch m.If {
	case "wlan0":
		return "WI-FI"
	case "usb0":
		return "USB"
	case "eth0":
		return "ETHERNET"
	default:
		return strings.ToUpper(m.If)
	}
}
func netStatus(m metrics) string {
	if !m.Online {
		return "OFFLINE"
	}
	switch m.If {
	case "wlan0":
		return "WI-FI ATIVO"
	case "usb0":
		return "USB ATIVO"
	case "eth0":
		return "ETHERNET ATIVA"
	default:
		return "REDE ATIVA"
	}
}
func netDetail(m metrics) string {
	if !m.Online {
		return "SEM CONEXÃO LOCAL"
	}
	if m.If == "wlan0" {
		if m.SSID == "" {
			return "SSID: INDISPONÍVEL"
		}
		return "SSID: " + m.SSID
	}
	return "INTERFACE: " + strings.ToUpper(m.If)
}
func netCaption(m metrics) string {
	if m.Online && m.If == "wlan0" {
		return netLabel(m) + " / " + netDetail(m)
	}
	return netLabel(m)
}
func netSignal(m metrics) string {
	if m.Online && m.If == "wlan0" {
		return "SINAL " + m.Signal
	}
	if m.Online {
		return "CONEXÃO COM FIO"
	}
	return "SEM SINAL DE REDE"
}
func netColor(m metrics) color.RGBA {
	if !m.Online {
		return warn
	}
	return neon
}
func netIcon(m metrics) string {
	if m.Online && m.If == "wlan0" {
		return "wifi"
	}
	return "network"
}
