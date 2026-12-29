package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ───────────────────────── startup ─────────────────────────

type StartupItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Title   string `json:"title,omitempty"` // what people call the program
	Command string `json:"command"`
	Source  string `json:"source"` // HKCU | HKLM | Folder | CommonFolder
	Enabled bool   `json:"enabled"`
	Admin   bool   `json:"admin"`
	Advice  string `json:"advice"` // keep | optional | disable
	Note    L      `json:"note"`
	Icon    string `json:"icon,omitempty"`

	approvedKey string
}

const (
	runHKCU = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	runHKLM = `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Run`
	run32   = `HKLM\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`
	apprU   = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`
	apprM   = `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`
	apprOn  = "020000000000000000000000"
	apprOff = "030000000000000000000000"
)

type hint struct {
	match, advice string
	note          L
}

var startupHints = []hint{
	{"securityhealth", "keep", L{"Значок защиты Windows", "Windows Security tray icon"}},
	{"rtkaud", "keep", L{"Звуковой драйвер", "Audio driver"}},
	{"realtek", "keep", L{"Звуковой драйвер", "Audio driver"}},
	{"nvidia", "keep", L{"Компонент драйвера видеокарты", "GPU driver component"}},
	{"amd", "keep", L{"Компонент драйвера", "Driver component"}},
	{"lghub", "keep", L{"Профили мыши и клавиатуры Logitech", "Logitech mouse and keyboard profiles"}},
	{"logitech", "keep", L{"ПО периферии", "Peripheral software"}},
	{"steelseries", "keep", L{"ПО гарнитуры: без него пропадут профили звука", "Headset software: sound profiles stop working without it"}},
	{"processlasso", "keep", L{"Управляет схемой питания и приоритетами", "Manages the power plan and priorities"}},
	{"processgovernor", "keep", L{"Часть Process Lasso", "Part of Process Lasso"}},
	{"rtkaud", "keep", L{"Звук Realtek: значок и настройки", "Realtek sound: tray icon and settings"}},
	{"msiafterburner", "optional", L{"Нужен только для оверлея и кривой вентиляторов", "Needed only for the overlay and fan curve"}},
	{"rtss", "optional", L{"Оверлей и ограничитель кадров", "Overlay and frame limiter"}},
	{"faceit", "keep", L{"Античит должен стартовать с системой", "The anti-cheat must start with the system"}},
	{"discord", "disable", L{"Запускается вручную за секунды", "Opens by hand in seconds"}},
	{"steam", "optional", L{"Нужен в автозагрузке только ради фоновых обновлений", "Needed at startup only for background updates"}},
	{"epicgames", "disable", L{"Лаунчер можно открыть при необходимости", "The launcher can be opened when needed"}},
	{"onedrive", "optional", L{"Отключайте, если не синхронизируете файлы", "Disable if you do not sync files"}},
	{"teams", "disable", L{"Мессенджер, запускается вручную", "A messenger, opens by hand"}},
	{"spotify", "disable", L{"Запускается вручную", "Opens by hand"}},
	{"microsoftedgeautolaunch", "disable", L{"Фоновый запуск Edge", "Edge background launch"}},
	{"edgeupdate", "optional", L{"Обновление Edge", "Edge updater"}},
	{"googleupdate", "optional", L{"Обновление Chrome", "Chrome updater"}},
	{"adobe", "disable", L{"Фоновые компоненты Adobe", "Adobe background components"}},
	{"ccleaner", "disable", L{"Фоновый мониторинг не нужен", "Background monitoring is not needed"}},
	{"opera", "disable", L{"Автозапуск браузера", "Browser autostart"}},
	{"yandex", "disable", L{"Автозапуск браузера и сервисов", "Browser and services autostart"}},
	{"skype", "disable", L{"Запускается вручную", "Opens by hand"}},
	{"telegram", "optional", L{"Мессенджер", "Messenger"}},
	{"utorrent", "disable", L{"Торрент-клиент занимает канал", "A torrent client uses your bandwidth"}},
	{"qbittorrent", "optional", L{"Торрент-клиент занимает канал", "A torrent client uses your bandwidth"}},
	{"java", "disable", L{"Проверка обновлений Java", "Java update check"}},
	{"itunes", "disable", L{"Помощник iTunes", "iTunes helper"}},
	{"wallpaper", "optional", L{"Живые обои нагружают видеокарту", "Animated wallpapers load the GPU"}},
}

// startupNames turns registry value names into what people call the program.
var startupNames = []struct {
	match, title string
	note         L
}{
	{"bitwarden", "Bitwarden", L{"Менеджер паролей", "Password manager"}},
	{"rtkaud", "Realtek audio", L{"Звуковой драйвер", "Audio driver"}},
	{"securityhealth", "Windows Security", L{"Значок защиты Windows", "Windows Security tray icon"}},
	{"googledrivefs", "Google Drive", L{"Синхронизирует файлы Drive", "Keeps your Drive files in sync"}},
	{"epicgameslauncher", "Epic Games Launcher", L{"Лаунчер можно открыть при необходимости", "The launcher can be opened when needed"}},
	{"d5launcher", "D5 Launcher", L{"Лаунчер D5 Render", "Launcher for D5 Render"}},
	{"logidownloadassistant", "Logitech installer", L{"Предлагает поставить ПО Logitech", "Offers to install Logitech software"}},
	{"logi download assistant", "Logitech installer", L{"Предлагает поставить ПО Logitech", "Offers to install Logitech software"}},
	{"lghub", "Logitech G HUB", L{"Профили мыши и клавиатуры Logitech", "Logitech mouse and keyboard profiles"}},
	{"steelseries", "SteelSeries GG", L{"ПО гарнитуры: без него пропадут профили звука", "Headset software: sound profiles stop working without it"}},
	{"microsoftedgeautolaunch", "Microsoft Edge", L{"Фоновый запуск Edge", "Edge background launch"}},
}

func nameStartup(it *StartupItem) {
	s := strings.ToLower(it.Name + " " + it.Command)
	for _, n := range startupNames {
		if strings.Contains(s, n.match) {
			it.Title, it.Note = n.title, n.note
			return
		}
	}
}

func adviseStartup(name, cmd string) (string, L) {
	s := strings.ToLower(name + " " + cmd)
	for _, h := range startupHints {
		if strings.Contains(s, h.match) {
			return h.advice, h.note
		}
	}
	return "optional", L{}
}

func approvedEnabled(s Sys, key, name string) bool {
	v, ok, _ := s.RegGet(key, name)
	if !ok || len(v.S) < 2 {
		return true
	}
	return strings.ContainsAny(v.S[1:2], "02468aAcCeE")
}

func (e *Engine) Startup() []StartupItem {
	s := e.sys
	var out []StartupItem
	add := func(src, runKey, appr string, admin bool) {
		vals := s.RegValues(runKey)
		names := make([]string, 0, len(vals))
		for n := range vals {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if n == "" {
				continue
			}
			it := StartupItem{ID: runKey + "|" + n, Name: n, Command: vals[n].S, Source: src, Admin: admin, approvedKey: appr}
			it.Enabled = approvedEnabled(s, appr, n)
			it.Advice, it.Note = adviseStartup(n, it.Command)
			nameStartup(&it)
			out = append(out, it)
		}
	}
	add("HKCU", runHKCU, apprU+"Run", false)
	add("HKLM", runHKLM, apprM+"Run", true)
	add("HKLM", run32, apprM+"Run32", true)
	folder := func(src, dir, appr string, admin bool) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, en := range ents {
			if en.IsDir() || strings.EqualFold(en.Name(), "desktop.ini") {
				continue
			}
			it := StartupItem{ID: dir + "|" + en.Name(), Name: strings.TrimSuffix(en.Name(), filepath.Ext(en.Name())),
				Command: filepath.Join(dir, en.Name()), Source: src, Admin: admin, approvedKey: appr}
			it.Enabled = approvedEnabled(s, appr, en.Name())
			it.Advice, it.Note = adviseStartup(en.Name(), "")
			nameStartup(&it)
			out = append(out, it)
		}
	}
	if ad := s.Env("APPDATA"); ad != "" {
		folder("Folder", filepath.Join(ad, nat(`Microsoft\Windows\Start Menu\Programs\Startup`)), apprU+"StartupFolder", false)
	}
	if pd := s.Env("ProgramData"); pd != "" {
		folder("CommonFolder", filepath.Join(pd, nat(`Microsoft\Windows\Start Menu\Programs\Startup`)), apprM+"StartupFolder", true)
	}
	return out
}

func (e *Engine) StartupToggle(id string, enable bool) error {
	for _, it := range e.Startup() {
		if it.ID != id {
			continue
		}
		name := it.Name
		if it.Source == "Folder" || it.Source == "CommonFolder" {
			name = filepath.Base(it.Command)
		}
		val := apprOff
		verb := L{"Автозагрузка: отключено — ", "Startup: disabled — "}
		if enable {
			val = apprOn
			verb = L{"Автозагрузка: включено — ", "Startup: enabled — "}
		}
		return e.ApplyAdhoc(L{verb.RU + it.Name, verb.EN + it.Name},
			[]Action{reg(it.approvedKey, name, BIN(val))})
	}
	return errors.New("startup item not found")
}

// ───────────────────────── cleanup ─────────────────────────

type CleanItem struct {
	ID        string      `json:"id"`
	Title     L           `json:"title"`
	Desc      L           `json:"desc"`
	Default   bool        `json:"default"`
	Admin     bool        `json:"admin"`
	Roots     []string    `json:"-"`
	Match     string      `json:"-"` // optional file-name pattern; implies no recursion
	MinAgeH   int         `json:"-"`
	Kind      string      `json:"-"` // "" files | recycle
	Bytes     int64       `json:"bytes"`
	Files     int64       `json:"files"`
	Locations []string    `json:"locations"`
	Parts     []CleanPart `json:"parts"`
	Group     string      `json:"group"` // system | apps | games
}

// CleanPart is one folder inside a cleanup item; the user can exclude it.
type CleanPart struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Files int64  `json:"files"`
}

// CleanOpts makes cleanup flexible: a stricter age filter and excluded folders.
type CleanOpts struct {
	MinAgeDays int      `json:"minAgeDays"`
	Skip       []string `json:"skip"`
}

var cleanCatalog = []CleanItem{
	{ID: "temp_user", Default: true, MinAgeH: 24, Roots: []string{`%TEMP%`},
		Group: "system", Title: L{"Временные файлы пользователя", "User temporary files"},
		Desc: L{"Файлы старше суток. Открытые программами файлы пропускаются.", "Files older than one day. Files in use are skipped."}},
	{ID: "temp_win", Default: true, Admin: true, MinAgeH: 24, Roots: []string{`%SystemRoot%\Temp`},
		Group: "system", Title: L{"Временные файлы Windows", "Windows temporary files"},
		Desc: L{"Остатки установщиков и обновлений старше суток.", "Installer and update leftovers older than one day."}},
	{ID: "wu_cache", Default: true, Admin: true, MinAgeH: 72, Roots: []string{`%SystemRoot%\SoftwareDistribution\Download`},
		Group: "system", Title: L{"Кэш загрузок Windows Update", "Windows Update download cache"},
		Desc: L{"Уже установленные пакеты обновлений. Windows скачает нужное заново.", "Update packages that are already installed. Windows re-downloads what it needs."}},
	{ID: "do_cache", Default: true, Admin: true, Roots: []string{`%SystemRoot%\ServiceProfiles\NetworkService\AppData\Local\Microsoft\Windows\DeliveryOptimization\Cache`},
		Group: "system", Title: L{"Кэш оптимизации доставки", "Delivery Optimization cache"},
		Desc: L{"Копии обновлений для раздачи другим ПК.", "Copies of updates kept for sharing with other PCs."}},
	{ID: "dumps", Default: true, Admin: true, Roots: []string{`%LOCALAPPDATA%\CrashDumps`, `%SystemRoot%\Minidump`, `%SystemRoot%\LiveKernelReports`,
		`%ProgramData%\Microsoft\Windows\WER\ReportArchive`, `%ProgramData%\Microsoft\Windows\WER\ReportQueue`, `%LOCALAPPDATA%\Microsoft\Windows\WER\ReportArchive`},
		Group: "system", Title: L{"Дампы сбоев и отчёты об ошибках", "Crash dumps and error reports"},
		Desc: L{"Нужны только для разбора синих экранов и вылетов.", "Needed only to investigate blue screens and crashes."}},
	{ID: "thumbs", Default: false, Match: "*cache_*.db", Roots: []string{`%LOCALAPPDATA%\Microsoft\Windows\Explorer`},
		Group: "system", Title: L{"Кэш эскизов и значков", "Thumbnail and icon cache"},
		Desc: L{"Проводник создаст эскизы заново при первом открытии папок.", "Explorer rebuilds thumbnails the first time folders are opened."}},
	{ID: "browser", Default: false, Group: "apps", Roots: []string{
		`%LOCALAPPDATA%\Google\Chrome\User Data\*\Cache`, `%LOCALAPPDATA%\Google\Chrome\User Data\*\Code Cache`, `%LOCALAPPDATA%\Google\Chrome\User Data\*\GPUCache`,
		`%LOCALAPPDATA%\Microsoft\Edge\User Data\*\Cache`, `%LOCALAPPDATA%\Microsoft\Edge\User Data\*\Code Cache`, `%LOCALAPPDATA%\Microsoft\Edge\User Data\*\GPUCache`,
		`%LOCALAPPDATA%\BraveSoftware\Brave-Browser\User Data\*\Cache`, `%LOCALAPPDATA%\BraveSoftware\Brave-Browser\User Data\*\Code Cache`,
		`%LOCALAPPDATA%\Opera Software\Opera Stable\Cache`, `%LOCALAPPDATA%\Opera Software\Opera GX Stable\Cache`,
		`%LOCALAPPDATA%\Mozilla\Firefox\Profiles\*\cache2`, `%LOCALAPPDATA%\Vivaldi\User Data\*\Cache`},
		Title: L{"Кэш браузеров", "Browser caches"},
		Desc:  L{"Chrome, Edge, Brave, Opera, Opera GX, Firefox, Vivaldi — все профили. Пароли, вкладки, история и входы на сайты не затрагиваются.", "Chrome, Edge, Brave, Opera, Opera GX, Firefox, Vivaldi — every profile. Passwords, tabs, history and site sign-ins are not touched."}},
	{ID: "apps", Default: false, Group: "apps", Roots: []string{`%APPDATA%\discord\Cache`, `%APPDATA%\discord\Code Cache`, `%APPDATA%\discord\GPUCache`,
		`%APPDATA%\Spotify\Data`, `%LOCALAPPDATA%\Spotify\Data`, `%APPDATA%\Telegram Desktop\tdata\user_data\cache`,
		`%APPDATA%\Microsoft\Teams\Cache`, `%APPDATA%\Zoom\data\Cache`},
		Title: L{"Кэш Discord, Spotify, Telegram, Teams, Zoom", "Discord, Spotify, Telegram, Teams, Zoom caches"},
		Desc:  L{"Загруженные картинки и страницы. Программы скачают их заново; переписка не затрагивается.", "Downloaded images and pages. The apps fetch them again; chats are not touched."}},
	{ID: "steam", Default: false, Group: "games", MinAgeH: 24, Roots: []string{`%STEAM%\appcache\httpcache`, `%STEAM%\logs`, `%STEAM%\dumps`,
		`%LOCALAPPDATA%\Steam\htmlcache\Cache`, `%LOCALAPPDATA%\Steam\htmlcache\Code Cache`},
		Title: L{"Кэш и журналы Steam", "Steam cache and logs"},
		Desc:  L{"Кэш магазина и встроенного браузера, журналы и дампы клиента. Игры и сохранения не затрагиваются.", "Store and built-in browser cache, client logs and dumps. Games and saves are not touched."}},
	{ID: "launchers", Default: false, Group: "games", MinAgeH: 24, Roots: []string{`%LOCALAPPDATA%\EpicGamesLauncher\Saved\webcache*`,
		`%LOCALAPPDATA%\EpicGamesLauncher\Saved\Logs`, `%LOCALAPPDATA%\Battle.net\Cache`, `%ProgramData%\Battle.net\Agent\data\cache`,
		`%LOCALAPPDATA%\Riot Games\Riot Client\Logs`, `%LOCALAPPDATA%\FACEIT\Cache`},
		Title: L{"Кэш лаунчеров игр", "Game launcher caches"},
		Desc:  L{"Epic Games, Battle.net, Riot Client, FACEIT: веб-кэш и журналы.", "Epic Games, Battle.net, Riot Client, FACEIT: web cache and logs."}},
	{ID: "drivers", Default: false, Group: "system", Admin: true, MinAgeH: 72, Roots: []string{`%ProgramData%\NVIDIA Corporation\Downloader`,
		`%ProgramData%\NVIDIA Corporation\NetService`, `%LOCALAPPDATA%\NVIDIA Corporation\NvTmRep`, `%LOCALAPPDATA%\AMD\Radeonsoftware\cache`},
		Title: L{"Скачанные установщики драйверов", "Downloaded driver installers"},
		Desc:  L{"Копии установщиков NVIDIA и AMD, которые уже установлены. Сам драйвер не затрагивается.", "Copies of NVIDIA and AMD installers that are already installed. The driver itself is not touched."}},
	{ID: "winlogs", Default: false, Group: "system", Admin: true, MinAgeH: 168, Roots: []string{`%SystemRoot%\Logs\CBS`, `%SystemRoot%\Logs\DISM`,
		`%SystemRoot%\Logs\MeasuredBoot`, `%SystemRoot%\Logs\WindowsUpdate`},
		Title: L{"Журналы обслуживания Windows", "Windows servicing logs"},
		Desc:  L{"Журналы установки обновлений старше недели. Иногда занимают несколько гигабайт.", "Update installation logs older than a week. They sometimes take several gigabytes."}},
	{ID: "shaders", Default: false, Group: "games", Roots: []string{`%LOCALAPPDATA%\NVIDIA\DXCache`, `%LOCALAPPDATA%\NVIDIA\GLCache`, `%LOCALAPPDATA%\D3DSCache`,
		`%LOCALAPPDATA%\AMD\DxCache`, `%LOCALAPPDATA%\AMD\DxcCache`, `%LOCALAPPDATA%\AMD\VkCache`,
		`%LOCALAPPDATA%\NVIDIA\OptixCache`, `%LOCALAPPDATA%\Intel\ShaderCache`},
		Title: L{"Кэш шейдеров видеокарты", "GPU shader cache"},
		Desc:  L{"Чистите только после обновления драйвера или при графических артефактах: игры будут подтормаживать, пока кэш не соберётся заново.", "Clear only after a driver update or when you see graphical glitches: games stutter until the cache is rebuilt."}},
	{ID: "recycle", Default: false, Kind: "recycle", Group: "system",
		Title: L{"Корзина", "Recycle Bin"},
		Desc:  L{"Удаление из корзины необратимо.", "Emptying the Recycle Bin cannot be undone."}},
	// after "recycle": installers go into the bin and must survive emptying it
	{ID: "installers", Default: false, Kind: "installers", Group: "system",
		Title: L{"Старые установщики в Загрузках", "Old installers in Downloads"},
		Desc:  L{"Установщики старше 30 дней. Уходят в корзину.", "Setup files older than 30 days. They go to the Recycle Bin, so you can restore them."}},
}

var reEnv = regexp.MustCompile(`%([A-Za-z_]+)%`)

func expand(s Sys, p string) (string, bool) {
	ok := true
	out := reEnv.ReplaceAllStringFunc(p, func(m string) string {
		name := strings.Trim(m, "%")
		v := s.Env(name)
		if name == "STEAM" {
			if r, found, _ := s.RegGet(`HKCU\Software\Valve\Steam`, "SteamPath"); found {
				v = filepath.FromSlash(r.S)
			}
		}
		if v == "" {
			ok = false
		}
		return v
	})
	return filepath.Clean(nat(out)), ok
}

// nat converts a Windows-style relative path for the platform the code runs on.
func nat(p string) string {
	if filepath.Separator == '/' {
		return strings.ReplaceAll(p, `\`, "/")
	}
	return p
}

// guardRoot is the path guard: a cleanup root must be an absolute, real directory
// at least three levels deep, so a bad environment variable can never aim at a drive root.
func guardRoot(root string) error {
	if !filepath.IsAbs(root) {
		return fmt.Errorf("not absolute: %s", root)
	}
	parts := strings.FieldsFunc(filepath.ToSlash(root), func(r rune) bool { return r == '/' })
	if len(parts) < 3 {
		return fmt.Errorf("too shallow: %s", root)
	}
	fi, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !fi.IsDir() || fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return fmt.Errorf("not a plain directory: %s", root)
	}
	return nil
}

// sweep walks one root without following links. With del=true it deletes matching files
// and then empty sub-directories; the root itself is never removed.
func sweep(root, match string, minAge time.Duration, del bool) (bytes, files int64) {
	cutoff := time.Now().Add(-minAge)
	var walk func(dir string, depth int) bool // returns true if dir ended up empty
	walk = func(dir string, depth int) bool {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		empty := true
		for _, en := range ents {
			p := filepath.Join(dir, en.Name())
			fi, err := os.Lstat(p)
			if err != nil {
				empty = false
				continue
			}
			mode := fi.Mode()
			if mode&(os.ModeSymlink|os.ModeIrregular|os.ModeDevice) != 0 {
				empty = false
				continue
			}
			if mode.IsDir() {
				if match != "" || depth > 24 {
					empty = false
					continue
				}
				if walk(p, depth+1) && del {
					if os.Remove(p) != nil {
						empty = false
					}
				} else {
					empty = false
				}
				continue
			}
			if match != "" {
				if ok, _ := filepath.Match(match, strings.ToLower(en.Name())); !ok {
					empty = false
					continue
				}
			}
			if minAge > 0 && fi.ModTime().After(cutoff) {
				empty = false
				continue
			}
			if del {
				if os.Remove(p) != nil {
					empty = false
					continue
				}
			} else {
				empty = false
			}
			bytes += fi.Size()
			files++
		}
		return empty
	}
	walk(root, 0)
	return
}

// roots resolves a cleanup root pattern into real, guarded directories.
func (e *Engine) roots(pattern string) []string {
	root, ok := expand(e.sys, pattern)
	if !ok {
		return nil
	}
	cands := []string{root}
	if strings.ContainsAny(root, "*?[") {
		cands, _ = filepath.Glob(root)
	}
	var out []string
	for _, c := range cands {
		if guardRoot(c) == nil {
			out = append(out, c)
		}
	}
	return out
}

func (e *Engine) cleanRun(ids map[string]bool, del bool, o CleanOpts) []CleanItem {
	skip := map[string]bool{}
	for _, p := range o.Skip {
		skip[strings.ToLower(filepath.Clean(p))] = true
	}
	out := make([]CleanItem, 0, len(cleanCatalog))
	for _, it := range cleanCatalog {
		if ids != nil && !ids[it.ID] {
			continue
		}
		if it.Kind == "recycle" {
			it.Bytes, it.Files = e.sys.RecycleBin()
			if del && it.Bytes > 0 {
				if err := e.sys.EmptyRecycleBin(); err != nil {
					e.log("recycle bin: %v", err)
					it.Bytes, it.Files = 0, 0
				}
			}
			out = append(out, it)
			continue
		}
		if it.Kind == "installers" {
			out = append(out, e.installers(it, del, skip, time.Duration(o.MinAgeDays)*24*time.Hour))
			continue
		}
		age := time.Duration(it.MinAgeH) * time.Hour
		if d := time.Duration(o.MinAgeDays) * 24 * time.Hour; d > age {
			age = d
		}
		seen := map[string]bool{}
		for _, r := range it.Roots {
			for _, root := range e.roots(r) {
				k := strings.ToLower(root)
				if seen[k] || (del && skip[k]) {
					continue
				}
				seen[k] = true
				b, f := sweep(root, it.Match, age, del)
				it.Bytes += b
				it.Files += f
				if b > 0 || f > 0 {
					it.Locations = append(it.Locations, root)
					it.Parts = append(it.Parts, CleanPart{root, b, f})
				}
			}
		}
		sort.Slice(it.Parts, func(i, j int) bool { return it.Parts[i].Bytes > it.Parts[j].Bytes })
		if del {
			e.log("cleanup %s: %d files, %d bytes", it.ID, it.Files, it.Bytes)
		}
		out = append(out, it)
	}
	return out
}

func (e *Engine) CleanScan(o CleanOpts) []CleanItem { return e.cleanRun(nil, false, o) }

func (e *Engine) CleanDelete(ids []string, o CleanOpts) []CleanItem {
	m := map[string]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return e.cleanRun(m, true, o)
}

// ───────────────────────── findings ─────────────────────────

type Finding struct {
	Level string `json:"level"` // critical | warn | info | good
	Title L      `json:"title"`
	Text  L      `json:"text"`
	Go    string `json:"go,omitempty"`   // page or tweak to jump to
	Easy  *Easy  `json:"easy,omitempty"` // same finding in everyday words (simple mode)
	Row   *Row   `json:"row,omitempty"`  // critical and warn findings: the line in the check report
}

// Row is a finding as a line of the check report: what was checked, what it is now, what is normal.
type Row struct {
	Group string `json:"group"` // stab | speed
	What  L      `json:"what"`
	Sub   L      `json:"sub"`
	Now   L      `json:"now"`
	Note  L      `json:"note"`
	Norm  L      `json:"norm"`
	Act   L      `json:"act"`
}

// Easy is a finding told to someone who knows nothing about PCs.
type Easy struct {
	Title L `json:"title"`
	Text  L `json:"text"`
}

func Findings(si SystemInfo, views []TweakView) []Finding {
	var f []Finding
	add := func(level string, title, text L, goTo string) {
		f = append(f, Finding{Level: level, Title: title, Text: text, Go: goTo})
	}
	row := func(group string, what, sub, now, note, norm, act L) {
		f[len(f)-1].Row = &Row{group, what, sub, now, note, norm, act}
	}
	howTo, whatDo := L{"Как включить", "How to turn on"}, L{"Что делать", "What to do"}
	// easy attaches the everyday-words variant to the finding added just before it.
	easy := func(tr, te, xr, xe string) { f[len(f)-1].Easy = &Easy{L{tr, te}, L{xr, xe}} }
	d := si.Display
	if d.Hz > 0 && d.MaxHz > d.Hz+1 {
		add("critical", L{fmt.Sprintf("Монитор работает на %d Гц из %d", d.Hz, d.MaxHz), fmt.Sprintf("The monitor runs at %d Hz out of %d", d.Hz, d.MaxHz)},
			L{"Это самая большая потеря плавности на этом ПК. Параметры → Дисплей → Расширенные параметры дисплея → Частота обновления.", "This is the biggest smoothness loss on this PC. Settings → Display → Advanced display → Refresh rate."}, "display")
		ratio := fmt.Sprintf("%.1f", float64(d.MaxHz)/float64(d.Hz))
		row("speed", L{"Монитор", "Monitor"}, L{"Самая большая потеря плавности", "The biggest loss of smoothness"},
			L{fmt.Sprintf("%d Гц", d.Hz), fmt.Sprintf("%d Hz", d.Hz)}, L{"в " + strings.Replace(ratio, ".", ",", 1) + " раза ниже возможной", ratio + "× lower than it can"},
			L{fmt.Sprintf("%d Гц", d.MaxHz), fmt.Sprintf("%d Hz", d.MaxHz)}, L{fmt.Sprintf("Как включить %d Гц", d.MaxHz), fmt.Sprintf("How to set %d Hz", d.MaxHz)})
		easy("Экран обновляется реже, чем умеет", "The screen refreshes less often than it can",
			fmt.Sprintf("Из-за этого движение выглядит менее плавным: сейчас %d раз в секунду, а монитор умеет %d. Откройте Параметры → Дисплей → Расширенные параметры дисплея и выберите большее число.", d.Hz, d.MaxHz), fmt.Sprintf("%d Hz now, this monitor can do %d Hz.", d.Hz, d.MaxHz))
	}
	if n := len(si.Sticks); n == 1 {
		add("warn", L{"Память работает в одноканальном режиме", "Memory runs in single-channel mode"},
			L{"Установлена одна планка. Вторая такая же заметно поднимает минимальный FPS в играх, зависящих от процессора.", "One module is installed. A second identical one noticeably raises minimum FPS in CPU-bound games."}, "")
		row("speed", L{"Память", "Memory"}, L{"Одноканальный режим", "Single-channel mode"},
			L{"1 планка", "1 module"}, L{}, L{"2 планки", "2 modules"}, whatDo)
		easy("Стоит одна планка памяти", "Only one memory stick is installed",
			"С двумя одинаковыми игры идут ровнее. Это покупка и установка детали, программа сделать это не может: попросите того, кто разбирается.", "Games run more evenly with two matching sticks. This means buying and fitting a part, which the program cannot do: ask someone who knows PCs.")
	}
	for _, s := range si.Sticks {
		slow := (s.Type == 26 && s.Configured > 0 && s.Configured <= 2666) || (s.Type == 34 && s.Configured > 0 && s.Configured <= 4800)
		if slow {
			add("warn", L{fmt.Sprintf("Память работает на %d МГц", s.Configured), fmt.Sprintf("Memory runs at %d MHz", s.Configured)},
				L{"Похоже на базовую частоту без профиля XMP/EXPO. Включите профиль в BIOS: в открытом тесте CS2 это дало +2,3% P1, а вместе с настройкой таймингов +3,9% P1 и +6,6% P0.1.", "This looks like the base speed without an XMP/EXPO profile. Enable the profile in the BIOS: in the open CS2 test it gave +2.3% P1, and with timing tuning +3.9% P1 and +6.6% P0.1."}, "lab")
			row("speed", L{"Память", "Memory"}, L{"Профиль XMP или EXPO в BIOS", "XMP or EXPO profile in the BIOS"},
				L{fmt.Sprintf("%d МГц", s.Configured), fmt.Sprintf("%d MHz", s.Configured)}, L{"базовая частота", "base speed"},
				L{"паспортная частота памяти", "rated speed of the memory"}, howTo)
			easy("Оперативная память, похоже, работает не на полной скорости", "The memory seems to run below full speed",
				"Это включается в настройках платы до загрузки Windows (BIOS, пункт XMP или EXPO). Программа туда не заходит. Если не уверены, не меняйте сами.", "Turned on in the BIOS (XMP or EXPO). If unsure, leave it.")
			break
		}
	}
	for _, v := range si.Volumes {
		if v.SizeGB > 0 && strings.HasPrefix(strings.ToUpper(v.Letter), strings.ToUpper(sysDriveLetter(si))) {
			pct := v.FreeGB / v.SizeGB * 100
			if pct < 15 {
				add("warn", L{fmt.Sprintf("На системном диске свободно %.0f ГБ (%.0f%%)", v.FreeGB, pct), fmt.Sprintf("System drive has %.0f GB free (%.0f%%)", v.FreeGB, pct)},
					L{"SSD замедляется при заполнении выше 85%, а обновлениям Windows нужно место.", "An SSD slows down above 85% full, and Windows updates need room."}, "cleanup")
				row("speed", L{"Системный диск", "System drive"}, L{"Нужно место для обновлений и скорости", "Updates and speed need free room"},
					L{fmt.Sprintf("%.0f %% свободно", pct), fmt.Sprintf("%.0f%% free", pct)}, L{fmt.Sprintf("%.0f ГБ", v.FreeGB), fmt.Sprintf("%.0f GB", v.FreeGB)},
					L{"от 15 %", "15% or more"}, L{"Очистить", "Clean up"})
				easy("На главном диске мало места", "The main drive is running out of space",
					fmt.Sprintf("Свободно %.0f ГБ. Windows и играм нужен запас для обновлений.", v.FreeGB), fmt.Sprintf("%.0f GB free. Updates need room.", v.FreeGB))
			}
		}
	}
	for _, dk := range si.Disks {
		if dk.Health != "" && !strings.EqualFold(dk.Health, "Healthy") {
			state := L{dk.Health, dk.Health}
			switch strings.ToLower(dk.Health) {
			case "warning":
				state = L{"Предупреждение", "Warning"}
			case "unhealthy":
				state = L{"Неисправен", "Unhealthy"}
			}
			add("critical", L{"Диск сообщает о проблемах: " + dk.Name, "A drive reports problems: " + dk.Name},
				L{"Состояние по данным Windows: " + state.RU + ". Сначала скопируйте важные файлы на другой диск или в облако, потом замените этот диск.", "Windows reports: " + state.EN + ". First copy important files to another drive or the cloud, then replace this one."}, "backup")
			row("stab", L{"Диск " + dk.Name, "Drive " + dk.Name}, L{"Сделайте копию важных файлов", "Back up your important files"},
				state, L{"по данным Windows", "reported by Windows"}, L{"без предупреждений", "no warnings"}, whatDo)
			easy("Один из дисков сообщает о неисправности: "+dk.Name, "One of the drives reports a fault: "+dk.Name,
				"Сначала скопируйте с него важные файлы на другой диск или в облако, потом покажите компьютер мастеру.", "Copy your important files off it, then have the PC checked.")
		}
	}
	if si.HiberGB >= 1 && !si.Battery {
		add("info", L{strings.Replace(fmt.Sprintf("Файл гибернации занимает %.1f ГБ", si.HiberGB), ".", ",", 1), fmt.Sprintf("The hibernation file takes %.1f GB", si.HiberGB)},
			L{"На настольном ПК гибернация обычно не нужна. Её отключение сразу освобождает это место на системном диске.", "A desktop PC rarely needs hibernation. Turning it off frees this space on the system drive at once."}, "hibernate_off")
	}
	if si.VBS || si.HVCI {
		add("info", L{"Включена защита ядра VBS", "VBS kernel protection is on"},
			L{"В открытом тесте CS2 её отключение дало +15% среднего FPS, но только +0,7% минимального. Отключение снижает безопасность, ломает FACEIT и доступно только в профиле «Максимум».", "In the open CS2 test turning it off gave +15% average FPS but only +0.7% in the lows. Turning it off lowers security, breaks FACEIT and is offered only in the Maximum profile."}, "vbs_off")
	}
	for _, g := range si.GPUs {
		if g.Link > 0 && g.LinkMax > g.Link {
			add("warn", L{fmt.Sprintf("Видеокарта работает на PCIe x%d из x%d", g.Link, g.LinkMax), fmt.Sprintf("The GPU runs at PCIe x%d out of x%d", g.Link, g.LinkMax)},
				L{"Карта стоит не в основном слоте, или плата делит его линии с занятым слотом M.2. Проверьте по руководству к материнской плате.", "The card is not in the primary slot, or the board shares its lanes with an occupied M.2 slot. Check the motherboard manual."}, "lab")
			row("speed", L{"Видеокарта", "Graphics card"}, L{"Слот или общие линии платы", "Slot or shared board lanes"},
				L{fmt.Sprintf("PCIe x%d", g.Link), fmt.Sprintf("PCIe x%d", g.Link)}, L{}, L{fmt.Sprintf("x%d", g.LinkMax), fmt.Sprintf("x%d", g.LinkMax)}, whatDo)
			easy("Видеокарта подключена не на полную скорость", "The graphics card is not connected at full speed",
				"Чаще всего она стоит не в том разъёме на плате. Программа это не исправит: попросите того, кто разбирается в сборке.", "Usually it sits in the wrong slot on the board. The program cannot fix this: ask someone who builds PCs.")
			break
		}
	}
	pl := platformOf(si)
	if pl.Laptop {
		add("info", L{"Ноутбук: производительность ограничивает охлаждение", "Laptop: cooling limits performance"},
			L{"По словам автора теста, охлаждающая подставка сильно помогла его ноутбуку, который сбрасывал частоту от перегрева; записей этого замера в открытых данных нет.", "According to the test author, a cooling pad helped their overheating, throttling laptop a lot; the open data has no recordings of that measurement."}, "lab")
	}
	if pl.DualX3D {
		add("info", L{"Двухкристальный Ryzen X3D: нужна «Сбалансированная» схема питания", "Dual-CCD Ryzen X3D: use the Balanced power plan"},
			L{"Windows направляет игру на кристалл с 3D V-Cache через парковку ядер. Производительные схемы её отключают и снижают FPS.", "Windows steers the game to the 3D V-Cache die through core parking. Performance plans disable it and lower FPS."}, "lab")
	} else if pl.AM5 {
		add("info", L{"AMD AM5: основной резерв находится в BIOS", "AMD AM5: the main headroom is in the BIOS"},
			L{"В открытом тесте CS2 на этой платформе профиль памяти, тайминги и PBO дали больше, чем все настройки Windows. Список с цифрами в разделе «Замеры → Данные тестов».", "In the open CS2 test on this platform the memory profile, timings and PBO gave more than every Windows setting. The list with numbers is under Measure → Test data."}, "lab")
	}
	if si.PendingReboot {
		add("warn", L{"Windows ждёт перезагрузки", "Windows is waiting for a restart"},
			L{"Перезагрузитесь перед замерами: незавершённые обновления искажают результаты.", "Restart before measuring: unfinished updates distort results."}, "update")
		row("stab", L{"Windows", "Windows"}, L{"Обновления не закончены", "Updates are not finished"},
			L{"Ждёт перезагрузки", "Restart pending"}, L{}, L{"без ожидания", "nothing pending"}, whatDo)
		easy("Нужно перезагрузить компьютер", "The computer needs a restart",
			"Windows не закончила обновление. Нажмите Пуск → Перезагрузка.", "Windows has not finished an update. Choose Start → Restart.")
	}
	legacy := 0
	for _, v := range views {
		if v.Myth && (v.Status == "off" || v.Status == "partial") {
			legacy++
		}
	}
	if legacy > 0 {
		add("warn", L{fmt.Sprintf("Найдено старых твиков без пользы: %d", legacy), fmt.Sprintf("Old tweaks with no benefit found: %d", legacy)},
			L{"Следы прошлых оптимизаторов. Их можно вернуть к стандартным значениям Windows.", "Traces of earlier optimizers. They can be returned to Windows defaults."}, "legacy")
		row("speed", L{"Старые твики", "Old tweaks"}, L{"Следы прошлых оптимизаторов", "Left over from other optimizers"},
			L{fmt.Sprintf("%d", legacy), fmt.Sprintf("%d", legacy)}, L{"пользы нет", "no benefit"}, L{"стандарт Windows", "Windows default"}, L{"Сбросить к стандарту", "Reset to default"})
		easy("Остались настройки от других «ускорителей»", "Leftovers from other PC boosters",
			fmt.Sprintf("Найдено %d. Пользы от них нет, их можно вернуть к обычным значениям Windows.", legacy), fmt.Sprintf("%d found. They give no benefit and can be undone.", legacy))
	}
	if !si.Admin {
		add("info", L{"Запущено без прав администратора", "Running without administrator rights"},
			L{"Просмотр работает полностью. Для большинства изменений нужен перезапуск от имени администратора.", "Everything can be viewed. Most changes need a restart as administrator."}, "")
	}
	if len(f) == 0 {
		add("good", L{"Проблем не найдено", "No problems found"}, L{"Оборудование и Windows настроены нормально.", "Hardware and Windows are configured properly."}, "")
	}
	return f
}

func sysDriveLetter(si SystemInfo) string {
	for _, v := range si.Volumes {
		if strings.HasPrefix(strings.ToUpper(v.Letter), "C") {
			return "C"
		}
	}
	if len(si.Volumes) > 0 {
		return si.Volumes[0].Letter[:1]
	}
	return "C"
}

var levelRank = map[string]int{"critical": 0, "warn": 1, "info": 2, "good": 3}

func sortFindings(f []Finding) {
	stab := func(x Finding) bool { return x.Row != nil && x.Row.Group == "stab" }
	sort.SliceStable(f, func(i, j int) bool {
		if a, b := levelRank[f[i].Level], levelRank[f[j].Level]; a != b {
			return a < b
		}
		return stab(f[i]) && !stab(f[j])
	})
}
