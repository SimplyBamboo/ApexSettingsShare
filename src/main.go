package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const appID = "1172470"

var (
	dir    string
	cfg    string
	reader = bufio.NewReader(os.Stdin)
)

func main() {
	exe, _ := os.Executable()
	dir = filepath.Dir(exe)
	cfg = filepath.Join(dir, "config")

	fmt.Println("ApexConfig")
	fmt.Println()
	fmt.Println("1 - Apply")
	fmt.Println("2 - Save current settings")
	fmt.Print("> ")

	switch input() {
	case "1":
		apply()
	case "2":
		save()
	default:
		return
	}

	fmt.Print("\nPress Enter to close")
	input()
}

func apply() {
	if running("r5apex.exe") || running("r5apex_dx12.exe") {
		fmt.Println("Close Apex first")
		return
	}

	steam := steamPath()
	if steam == "" {
		fmt.Println("Steam not found")
		return
	}

	fmt.Print("Apply keybinds and game settings (settings.cfg)? y/n: ")
	binds := strings.ToLower(input()) == "y"

	backup := filepath.Join(dir, "backups", time.Now().Format("2006-01-02_150405"))
	local := localPath()

	if opts := readText(filepath.Join(cfg, "launch_options.txt")); opts != "" {
		if closeSteam(steam) {
			setLaunchOptions(steam, opts, backup)
		}
	}

	if apex := apexPath(steam); apex != "" {
		copyOver(filepath.Join(cfg, "autoexec.cfg"), filepath.Join(apex, "cfg", "autoexec.cfg"), backup, false)
	} else {
		fmt.Println("Apex folder not found, skipped autoexec.cfg")
	}

	copyOver(filepath.Join(cfg, "videoconfig.txt"), filepath.Join(local, "videoconfig.txt"), backup, true)

	if binds {
		mergeSettings(filepath.Join(cfg, "settings.cfg"), filepath.Join(local, "settings.cfg"), backup)
	}

	fmt.Println("\nDone")
}

func setLaunchOptions(steam, opts, backup string) {
	files, _ := filepath.Glob(filepath.Join(steam, "userdata", "*", "config", "localconfig.vdf"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		root := readVdf(string(data))
		if len(root.list) == 0 {
			continue
		}
		value := strings.ReplaceAll(strings.ReplaceAll(opts, `\`, `\\`), `"`, `\"`)
		root.list[0].path("Software", "Valve", "Steam", "apps", appID).set("LaunchOptions", value)
		keep(f, backup, filepath.Base(filepath.Dir(filepath.Dir(f)))+"_localconfig.vdf")
		os.WriteFile(f, []byte(writeVdf(root)), 0666)
	}
	fmt.Println("Launch options:", opts)
}

func closeSteam(steam string) bool {
	if !running("steam.exe") {
		return true
	}
	fmt.Print("Steam needs to close to set launch options. Close it? y/n: ")
	if strings.ToLower(input()) != "y" {
		fmt.Println("Skipped launch options")
		return false
	}
	exec.Command(filepath.Join(steam, "steam.exe"), "-shutdown").Start()
	for i := 0; i < 60; i++ {
		time.Sleep(500 * time.Millisecond)
		if !running("steam.exe") {
			time.Sleep(time.Second)
			return true
		}
	}
	fmt.Println("Steam did not close, skipped launch options")
	return false
}

func copyOver(src, dst, backup string, lock bool) {
	data, err := os.ReadFile(src)
	if err != nil {
		return
	}
	keep(dst, backup, filepath.Base(dst))
	os.MkdirAll(filepath.Dir(dst), 0755)
	os.Chmod(dst, 0666)
	if err := os.WriteFile(dst, data, 0666); err != nil {
		fmt.Println("Failed:", dst)
		return
	}
	if lock {
		os.Chmod(dst, 0444)
	}
	fmt.Println("Copied:", dst)
}

func mergeSettings(src, dst, backup string) {
	data, err := os.ReadFile(src)
	if err != nil {
		return
	}
	old, _ := os.ReadFile(dst)
	lines := split(string(old))
	pos := map[string]int{}
	for i, l := range lines {
		pos[settingName(l)] = i
	}
	for _, l := range split(string(data)) {
		name := settingName(l)
		if name == "" {
			continue
		}
		if i, ok := pos[name]; ok {
			lines[i] = l
		} else {
			pos[name] = len(lines)
			lines = append(lines, l)
		}
	}
	keep(dst, backup, "settings.cfg")
	os.WriteFile(dst, []byte(strings.Join(lines, "\n")+"\n"), 0666)
	fmt.Println("Updated:", dst)
}

func settingName(line string) string {
	f := strings.Fields(line)
	if len(f) == 0 || strings.HasPrefix(f[0], "//") {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(f[0]), "bind") && len(f) > 1 {
		return strings.ToLower(f[0] + " " + f[1])
	}
	return strings.ToLower(f[0])
}

func save() {
	os.MkdirAll(cfg, 0755)
	steam := steamPath()
	local := localPath()

	if steam != "" {
		files, _ := filepath.Glob(filepath.Join(steam, "userdata", "*", "config", "localconfig.vdf"))
		for _, f := range files {
			data, _ := os.ReadFile(f)
			root := readVdf(string(data))
			if len(root.list) == 0 {
				continue
			}
			opt := root.list[0].path("Software", "Valve", "Steam", "apps", appID).get("LaunchOptions")
			if opt != nil && opt.value != "" {
				value := strings.ReplaceAll(strings.ReplaceAll(opt.value, `\"`, `"`), `\\`, `\`)
				os.WriteFile(filepath.Join(cfg, "launch_options.txt"), []byte(value+"\n"), 0644)
				fmt.Println("Saved launch options")
				break
			}
		}
		if apex := apexPath(steam); apex != "" {
			if copyFile(filepath.Join(apex, "cfg", "autoexec.cfg"), filepath.Join(cfg, "autoexec.cfg")) {
				fmt.Println("Saved autoexec.cfg")
			}
		}
	}

	if copyFile(filepath.Join(local, "videoconfig.txt"), filepath.Join(cfg, "videoconfig.txt")) {
		fmt.Println("Saved videoconfig.txt")
	}

	if data, err := os.ReadFile(filepath.Join(local, "settings.cfg")); err == nil {
		var out []string
		for _, l := range split(string(data)) {
			switch settingName(l) {
			case "name", "miles_output_device", "voice_input_device":
				continue
			}
			out = append(out, l)
		}
		os.WriteFile(filepath.Join(cfg, "settings.cfg"), []byte(strings.Join(out, "\n")+"\n"), 0644)
		fmt.Println("Saved settings.cfg")
	}
}

func steamPath() string {
	out, err := exec.Command("reg", "query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath").Output()
	if err == nil {
		for _, l := range strings.Split(string(out), "\n") {
			if i := strings.Index(l, "REG_SZ"); i >= 0 {
				p := filepath.Clean(strings.TrimSpace(l[i+6:]))
				if exists(p) {
					return p
				}
			}
		}
	}
	for _, p := range []string{`C:\Program Files (x86)\Steam`, `C:\Program Files\Steam`} {
		if exists(p) {
			return p
		}
	}
	return ""
}

func apexPath(steam string) string {
	libs := []string{steam}
	data, err := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf"))
	if err == nil {
		root := readVdf(string(data))
		if len(root.list) > 0 {
			for _, lib := range root.list[0].list {
				if p := lib.get("path"); p != nil {
					libs = append(libs, strings.ReplaceAll(p.value, `\\`, `\`))
				}
			}
		}
	}
	for _, l := range libs {
		p := filepath.Join(l, "steamapps", "common", "Apex Legends")
		if exists(filepath.Join(p, "cfg")) || exists(filepath.Join(p, "r5apex.exe")) {
			return p
		}
	}
	return ""
}

func localPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Saved Games", "Respawn", "Apex", "local")
}

func running(name string) bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name, "/NH").Output()
	return err == nil && strings.Contains(strings.ToLower(string(out)), name)
}

func keep(path, backup, name string) {
	if !exists(path) {
		return
	}
	os.MkdirAll(backup, 0755)
	copyFile(path, filepath.Join(backup, name))
}

func copyFile(src, dst string) bool {
	data, err := os.ReadFile(src)
	if err != nil {
		return false
	}
	return os.WriteFile(dst, data, 0644) == nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func readText(p string) string {
	data, _ := os.ReadFile(p)
	return strings.TrimSpace(string(data))
}

func split(s string) []string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func input() string {
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}
