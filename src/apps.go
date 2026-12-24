package main

import (
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
)

// Preinstalled Store apps. Only packages matched by this allowlist can ever be removed;
// system parts (Store, Photos, Calculator, Terminal, Game Bar…) are not in it.
type appRule struct {
	match  string // package name prefix (case-insensitive)
	title  L
	advice string // remove | optional
	note   L
}

var appRules = []appRule{
	{"MicrosoftWindows.Client.WebExperience", L{"Виджеты", "Widgets"}, "remove", L{"Панель новостей и погоды с фоновыми процессами WebView2. Возвращается из Store («Windows Web Experience Pack»).", "News and weather panel with background WebView2 processes. Reinstall from the Store (\"Windows Web Experience Pack\")."}},
	{"Microsoft.BingNews", L{"Новости", "News"}, "remove", L{"Лента новостей MSN.", "MSN news feed."}},
	{"Microsoft.BingWeather", L{"Погода", "Weather"}, "remove", L{"Погода MSN.", "MSN weather."}},
	{"Microsoft.BingSearch", L{"Поиск Bing", "Bing Search"}, "remove", L{"Отдельное приложение поиска Bing.", "Standalone Bing search app."}},
	{"Microsoft.GetHelp", L{"Техническая поддержка", "Get Help"}, "remove", L{"Чат с поддержкой Microsoft.", "Microsoft support chat."}},
	{"Microsoft.Getstarted", L{"Советы", "Tips"}, "remove", L{"Подсказки по Windows.", "Windows tips."}},
	{"Microsoft.MicrosoftSolitaireCollection", L{"Пасьянсы", "Solitaire Collection"}, "remove", L{"Игры с рекламой.", "Games with ads."}},
	{"Microsoft.People", L{"Люди", "People"}, "remove", L{"Устаревшая адресная книга.", "Legacy address book."}},
	{"Microsoft.PowerAutomateDesktop", L{"Power Automate", "Power Automate"}, "remove", L{"Автоматизация для офиса.", "Office automation."}},
	{"Microsoft.Todos", L{"Microsoft To Do", "Microsoft To Do"}, "optional", L{"Список дел. Оставьте, если пользуетесь.", "To-do list. Keep it if you use it."}},
	{"Microsoft.WindowsFeedbackHub", L{"Центр отзывов", "Feedback Hub"}, "remove", L{"Отправка отзывов в Microsoft.", "Sends feedback to Microsoft."}},
	{"Microsoft.ZuneVideo", L{"Кино и ТВ", "Movies & TV"}, "remove", L{"Магазин фильмов; видео открывает «Медиаплеер».", "Movie store; Media Player opens videos."}},
	{"Microsoft.MicrosoftOfficeHub", L{"Microsoft 365 (Office)", "Microsoft 365 (Office)"}, "remove", L{"Рекламный лаунчер Office, сам Office не затрагивается.", "An Office promo launcher; Office itself is not affected."}},
	{"Clipchamp.Clipchamp", L{"Clipchamp", "Clipchamp"}, "remove", L{"Видеоредактор с подпиской.", "Subscription video editor."}},
	{"MicrosoftCorporationII.MicrosoftFamily", L{"Семейная безопасность", "Family Safety"}, "remove", L{"Нужен только для родительского контроля.", "Needed only for parental controls."}},
	{"MSTeams", L{"Microsoft Teams", "Microsoft Teams"}, "optional", L{"Оставьте, если нужен для учёбы или работы.", "Keep it if you need it for school or work."}},
	{"MicrosoftTeams", L{"Teams (личный)", "Teams (personal)"}, "remove", L{"Чат для личных аккаунтов.", "Chat for personal accounts."}},
	{"Microsoft.OutlookForWindows", L{"Новый Outlook", "New Outlook"}, "optional", L{"Почта. Оставьте, если пользуетесь.", "Mail. Keep it if you use it."}},
	{"Microsoft.Windows.DevHome", L{"Dev Home", "Dev Home"}, "remove", L{"Панель для разработчиков, снята с поддержки.", "Developer dashboard, discontinued."}},
	{"Microsoft.MixedReality.Portal", L{"Портал смешанной реальности", "Mixed Reality Portal"}, "remove", L{"Только для VR-шлемов Windows MR.", "Only for Windows MR headsets."}},
	{"Microsoft.Microsoft3DViewer", L{"Просмотр 3D", "3D Viewer"}, "remove", L{"Просмотр 3D-моделей.", "3D model viewer."}},
	{"Microsoft.SkypeApp", L{"Skype", "Skype"}, "remove", L{"Сервис закрыт.", "The service has shut down."}},
	{"Microsoft.WindowsMaps", L{"Карты", "Maps"}, "remove", L{"Офлайн-карты Windows.", "Windows offline maps."}},
	{"Microsoft.549981C3F5F10", L{"Cortana", "Cortana"}, "remove", L{"Снята с поддержки.", "Discontinued."}},
	{"Microsoft.Copilot", L{"Copilot", "Copilot"}, "optional", L{"ИИ-помощник Microsoft.", "Microsoft AI assistant."}},
	{"Microsoft.YourPhone", L{"Связь с телефоном", "Phone Link"}, "optional", L{"Уведомления и звонки с телефона на ПК.", "Phone notifications and calls on the PC."}},
	{"MicrosoftCorporationII.QuickAssist", L{"Быстрая помощь", "Quick Assist"}, "optional", L{"Удалённая помощь. Мошенники часто просят её открыть.", "Remote help. Scammers often ask you to open it."}},
	{"Microsoft.GamingApp", L{"Xbox", "Xbox"}, "optional", L{"Нужен для Game Pass и игр из Microsoft Store.", "Needed for Game Pass and Microsoft Store games."}},
	{"Microsoft.Xbox.TCUI", L{"Xbox TCUI", "Xbox TCUI"}, "optional", L{"Окна входа Xbox в играх.", "Xbox sign-in dialogs in games."}},
	{"king.com.", L{"Игры King (Candy Crush и др.)", "King games (Candy Crush etc.)"}, "remove", L{"Рекламная установка.", "Promotional install."}},
	{"Disney.", L{"Disney+", "Disney+"}, "optional", L{"Рекламная установка, если не подписаны.", "Promotional install unless you subscribe."}},
	{"SpotifyAB.SpotifyMusic", L{"Spotify", "Spotify"}, "optional", L{"Оставьте, если пользуетесь.", "Keep it if you use it."}},
	{"BytedancePte.Ltd.TikTok", L{"TikTok", "TikTok"}, "remove", L{"Рекламная установка.", "Promotional install."}},
	{"Facebook.", L{"Facebook / Instagram", "Facebook / Instagram"}, "remove", L{"Рекламная установка.", "Promotional install."}},
	{"AmazonVideo.PrimeVideo", L{"Prime Video", "Prime Video"}, "optional", L{"Рекламная установка, если не подписаны.", "Promotional install unless you subscribe."}},
}

type StoreApp struct {
	Name   string `json:"name"`
	Full   string `json:"full"`
	Family string `json:"family"`
	Ver    string `json:"ver"`
	Title  L      `json:"title"`
	Advice string `json:"advice"`
	Note   L      `json:"note"`
}

func ruleFor(name string) *appRule {
	for i := range appRules {
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(appRules[i].match)) {
			return &appRules[i]
		}
	}
	return nil
}

const appsScript = `$ErrorActionPreference='SilentlyContinue'; # vxApps
@(Get-AppxPackage | Where-Object { -not $_.IsFramework -and $_.SignatureKind -ne 'System' } | ForEach-Object {
 [pscustomobject]@{ name=$_.Name; full=$_.PackageFullName; family=$_.PackageFamilyName; ver=[string]$_.Version } }) | ConvertTo-Json -Compress`

// Apps lists installed Store apps that the allowlist knows about.
func (e *Engine) Apps() ([]StoreApp, error) {
	out, code, err := e.sys.Run("powershell", "-NoProfile", "-NonInteractive", "-Command", appsScript)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, errors.New("Get-AppxPackage failed")
	}
	out = strings.TrimSpace(out)
	var raw []StoreApp
	if strings.HasPrefix(out, "{") { // a single object is not wrapped in an array
		out = "[" + out + "]"
	}
	if i := strings.Index(out, "["); i >= 0 {
		_ = json.Unmarshal([]byte(out[i:]), &raw)
	}
	var list []StoreApp
	for _, a := range raw {
		r := ruleFor(a.Name)
		if r == nil {
			continue
		}
		a.Title, a.Advice, a.Note = r.title, r.advice, r.note
		list = append(list, a)
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Advice != list[j].Advice {
			return list[i].Advice == "remove"
		}
		return list[i].Title.EN < list[j].Title.EN
	})
	if list == nil {
		list = []StoreApp{}
	}
	return list, nil
}

var rePkg = regexp.MustCompile(`^[A-Za-z0-9._~+-]+$`)

// AppsRemove removes packages for the current user. Each must be installed and on the allowlist.
func (e *Engine) AppsRemove(full []string) (removed []string, err error) {
	cur, err := e.Apps()
	if err != nil {
		return nil, err
	}
	known := map[string]StoreApp{}
	for _, a := range cur {
		known[a.Full] = a
	}
	var errs []string
	for _, f := range full {
		a, ok := known[f]
		if !ok || !rePkg.MatchString(f) {
			errs = append(errs, f+": not removable")
			continue
		}
		out, code, rerr := e.sys.Run("powershell", "-NoProfile", "-NonInteractive", "-Command", "Remove-AppxPackage -Package '"+f+"' -ErrorAction Stop")
		if rerr != nil || code != 0 {
			errs = append(errs, a.Title.EN+": "+strings.TrimSpace(out))
			continue
		}
		e.log("removed store app %s", f)
		removed = append(removed, f)
		e.mu.Lock()
		e.journal = append(e.journal, Entry{ID: nowID(), Title: L{"Удалено приложение: " + a.Title.RU, "Removed app: " + a.Title.EN},
			Time: nowStr(), Manual: a.Family, Changes: []Change{{Action: Action{Kind: "appx", Name: a.Family},
				Before: State{Exists: true, Val: *SZ(a.Full)}, After: State{}}}})
		if err := e.saveJournal(); err != nil {
			e.log("journal save failed: %v", err)
		}
		e.mu.Unlock()
	}
	if len(errs) > 0 {
		return removed, errors.New(strings.Join(errs, "; "))
	}
	return removed, nil
}
