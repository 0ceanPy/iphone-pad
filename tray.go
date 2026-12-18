//go:build (darwin && cgo) || windows

package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"

	"fyne.io/systray"
)

func trayIcon() []byte {
	// 32 px BGRA Windows icon with transparency and a split trackpad button.
	const size = 32
	data := make([]byte, 22+40+size*size*4+128)
	put := binary.LittleEndian.PutUint32
	data[2], data[4], data[6], data[7], data[10], data[12] = 1, 1, size, size, 1, 32
	put(data[14:], uint32(len(data)-22))
	put(data[18:], 22)
	put(data[22:], 40)
	put(data[26:], size)
	put(data[30:], size*2)
	data[34], data[36] = 1, 32
	for y := 2; y < 30; y++ {
		for x := 2; x < 30; x++ {
			i := 62 + (y*size+x)*4
			col := uint32(0xff1c3036)
			if x < 5 || x >= 27 || y < 5 || y >= 27 || y == 10 || y == 11 || (y < 10 && (x == 15 || x == 16)) {
				col = 0xff95f1cc
			}
			put(data[i:], col)
		}
	}
	return data
}

func candidates() []*net.IPNet {
	var list []*net.IPNet
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if n, ok := addr.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			list = append(list, n)
		}
	}
	slices.SortFunc(list, func(a, b *net.IPNet) int { return slices.Compare(a.IP.To4(), b.IP.To4()) })
	return list
}

func run(apply func(event) error) error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "PocketPad", appID())
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "running.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = lockInstance(lock); err != nil {
		return fmt.Errorf("请检查已运行的 Pocket Pad 托盘图标：%w", err)
	}
	login := slices.Contains(os.Args, "--login")
	systray.Run(func() {
		if runtime.GOOS == "darwin" {
			systray.SetTitle("Pad")
		} else {
			systray.SetIcon(trayIcon())
		}
		systray.SetTooltip("Pocket Pad 2.4")
		title := "Pocket Pad · HTTPS"
		if directBuild {
			title = "Pocket Pad · HTTP 未加密"
		}
		heading := systray.AddMenuItem(title, "")
		heading.Disable()
		status := systray.AddMenuItem("正在检查网络…", "")
		status.Disable()
		device := systray.AddMenuItem("等待配对", "")
		device.Disable()
		view := systray.AddMenuItem("显示二维码与地址", "")
		change := systray.AddMenuItem("切换到下一网卡", "")
		forget := systray.AddMenuItem("撤销设备并重置配对", "")
		systray.AddSeparator()
		clip := systray.AddMenuItemCheckbox("本次允许手机读取剪贴板", "仅在可信网络开启", false)
		auto := systray.AddMenuItemCheckbox("登录时自动启动", "", startsAtLogin())
		quit := systray.AddMenuItem("退出 Pocket Pad", "")
		go func() {
			var host *hostService
			var failed <-chan error
			var paused bool
			previous, _ := os.ReadFile(filepath.Join(dir, "address"))
			preferred, _, _ := net.SplitHostPort(string(previous))
			first := !login
			stop := func() {
				if host != nil {
					clip.Uncheck()
					host.close()
					host = nil
					failed = nil
				}
			}
			update := func(next bool) {
				list := candidates()
				if len(list) == 0 {
					stop()
					status.SetTitle("等待局域网连接…")
					return
				}
				idx := slices.IndexFunc(list, func(n *net.IPNet) bool { return n.IP.String() == preferred })
				if next {
					idx = (idx + 1) % len(list)
					paused = false
				}
				if idx < 0 && preferred != "" {
					stop()
					status.SetTitle("原地址不可用，点击切换网卡")
					return
				}
				if idx < 0 {
					idx = 0
				}
				n := list[idx]
				if host != nil && host.s.network.String() == n.String() {
					return
				}
				stop()
				if paused {
					return
				}
				var startErr error
				host, startErr = startHost(dir, n, apply)
				if startErr != nil {
					status.SetTitle("启动失败：" + startErr.Error())
					return
				}
				preferred = n.IP.String()
				failed = host.err
				status.SetTitle(host.s.origin())
				if first || next {
					openLocal(host.url)
					first = false
				}
			}
			tick := time.NewTicker(3 * time.Second)
			defer tick.Stop()
			defer stop()
			update(false)
			for {
				if host != nil {
					host.s.Lock()
					label := "等待配对"
					if len(host.s.device) > 0 {
						label = "已记住 1 台设备"
					}
					if len(host.s.streams) > 0 {
						label += " · 在线"
					}
					host.s.Unlock()
					device.SetTitle(label)
				} else {
					device.SetTitle("离线")
				}
				select {
				case <-tick.C:
					update(false)
				case <-view.ClickedCh:
					if host != nil {
						openLocal(host.url)
					} else {
						paused = false
						update(false)
					}
				case <-change.ClickedCh:
					update(true)
				case <-clip.ClickedCh:
					if host != nil {
						host.s.Lock()
						host.s.allowRead = !host.s.allowRead
						enabled := host.s.allowRead
						host.s.Unlock()
						if enabled {
							clip.Check()
						} else {
							clip.Uncheck()
						}
					}
				case <-forget.ClickedCh:
					if host != nil {
						clip.Uncheck()
						if err := host.s.forget(); err != nil {
							status.SetTitle("重置失败：" + err.Error())
						} else {
							openLocal(host.url)
						}
					} else {
						err := os.Remove(filepath.Join(dir, "device.pub"))
						if err != nil && !os.IsNotExist(err) {
							status.SetTitle("撤销失败：" + err.Error())
						} else {
							status.SetTitle("已撤销设备")
						}
					}
				case <-auto.ClickedCh:
					on := !auto.Checked()
					if err := setLogin(on); err != nil {
						auto.SetTitle("登录设置失败，点击重试")
					} else {
						auto.SetTitle("登录时自动启动")
						if on {
							auto.Check()
						} else {
							auto.Uncheck()
						}
					}
				case <-failed:
					stop()
					paused = true
					status.SetTitle("服务停止，点击显示二维码重试")
				case <-quit.ClickedCh:
					stop()
					systray.Quit()
					return
				}
			}
		}()
	}, nil)
	return nil
}
