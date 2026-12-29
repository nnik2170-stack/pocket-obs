package main

import (
	"golang.org/x/sys/windows"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"
)

func protect(b []byte, enc bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, windows.ERROR_INVALID_DATA
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if enc {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if e != nil {
		return nil, e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}
func openPC() {
	windows.ShellExecute(0, nil, windows.StringToUTF16Ptr("http://localhost:17891/#phone"), nil, nil, 1)
}
func problem(msg string) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(msg), windows.StringToUTF16Ptr("Pocket OBS"), 16)
}
func testLocal(ip string) bool { return false }

func install() bool {
	path, err := os.Executable()
	if err != nil {
		problem(err.Error())
		return false
	}
	root, e := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if e != nil {
		problem(e.Error())
		return false
	}
	dir := filepath.Join(root, "Pocket OBS")
	target := filepath.Join(dir, "Pocket OBS.exe")
	if strings.EqualFold(path, target) {
		return true
	}
	if l, e := net.Listen("tcp4", "127.0.0.1:17891"); e != nil {
		problem("Порт 17891 уже занят. В старой панели открой настройки и нажми «Остановить сервер». Затем запусти установщик снова.")
		return false
	} else {
		l.Close()
	}
	msg := "Установить Pocket OBS 0.6.0 для текущего пользователя в меню «Пуск»?\n\nПанель будет использовать порт и пароль локального OBS WebSocket для подключения на этом ПК. Телефон подключается по QR-коду через HTTP в локальной сети. Используй только доверенную сеть.\n\nПри обновлении программа заменит прежнюю версию в меню «Пуск», сохранив настройки."
	result, _ := windows.MessageBox(0, windows.StringToUTF16Ptr(msg), windows.StringToUTF16Ptr("Установка Pocket OBS"), windows.MB_YESNO|windows.MB_ICONQUESTION)
	if result != 6 {
		return false
	}
	if e = os.MkdirAll(dir, 0700); e == nil {
		var b []byte
		b, e = os.ReadFile(path)
		if e == nil {
			e = os.WriteFile(target+".new", b, 0700)
		}
		if e == nil {
			e = os.Rename(target+".new", target)
		}
		if e == nil {
			e = os.WriteFile(filepath.Join(dir, "PocketOBS.lua"), lua, 0600)
			if e == nil {
				e = exec.Command(target, "--installed").Start()
			}
		}
	}
	if e != nil {
		problem("Ошибка установки. " + e.Error())
	}
	return false
}
func obsClosed() bool {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	e = windows.Process32First(h, &p)
	for e == nil {
		n := strings.ToLower(windows.UTF16ToString(p.ExeFile[:]))
		if n == "obs64.exe" || n == "obs32.exe" || n == "obs.exe" {
			return false
		}
		e = windows.Process32Next(h, &p)
	}
	return e == windows.ERROR_NO_MORE_FILES
}

func phoneIP() string {
	size := uint32(15000)
	for tries := 0; tries < 4; tries++ {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_INET, windows.GAA_FLAG_INCLUDE_GATEWAYS, 0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return ""
		}
		var options []adapter
		for a := first; a != nil; a = a.Next {
			if a.OperStatus != windows.IfOperStatusUp || (a.IfType != 6 && a.IfType != 71) {
				continue
			} // Ethernet or Wi-Fi
			name := windows.UTF16PtrToString(a.FriendlyName) + " " + windows.UTF16PtrToString(a.Description)
			for u := a.FirstUnicastAddress; u != nil; u = u.Next {
				ip := u.Address.IP().To4()
				if ip == nil {
					continue
				}
				subnet := net.IPNet{IP: ip, Mask: net.CIDRMask(int(u.OnLinkPrefixLength), 32)}
				gateway := false
				for g := a.FirstGatewayAddress; g != nil; g = g.Next {
					if gw := g.Address.IP(); gw != nil && !gw.IsUnspecified() && subnet.Contains(gw) {
						gateway = true
						break
					}
				}
				options = append(options, adapter{ip, name, gateway, a.Ipv4Metric})
			}
		}
		return chooseLAN(options)
	}
	return ""
}
