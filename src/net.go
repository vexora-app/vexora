package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

// ───────────────────────── network: discovery ─────────────────────────

const tcpipIf = `HKLM\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces\`

type Adapter struct {
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	GUID    string   `json:"guid"`
	Status  string   `json:"status"` // Up | Disconnected | Disabled ...
	Mbps    int64    `json:"mbps"`
	Wifi    bool     `json:"wifi"`
	IPv4    []string `json:"ipv4"`
	Gateway []string `json:"gateway"`
	DNS     []string `json:"dns"`
	Static  bool     `json:"static"` // DNS servers set by hand rather than by DHCP
}

type NetInfo struct {
	Adapters   []Adapter `json:"adapters"`
	AutoTuning string    `json:"autoTuning"` // Normal | Disabled | Restricted ... ("" = unknown)
	Err        string    `json:"err,omitempty"`
}

// Active returns the adapter that carries traffic: up and with a default gateway, wired first.
func (n NetInfo) Active() *Adapter {
	var best *Adapter
	for i := range n.Adapters {
		a := &n.Adapters[i]
		if !strings.EqualFold(a.Status, "Up") || len(a.Gateway) == 0 {
			continue
		}
		if best == nil || (best.Wifi && !a.Wifi) {
			best = a
		}
	}
	return best
}

const netScript = `$ErrorActionPreference='SilentlyContinue'
$a = @(Get-NetAdapter -Physical | ForEach-Object {
 $c = Get-NetIPConfiguration -InterfaceIndex $_.ifIndex
 [pscustomobject]@{ name=$_.Name; desc=$_.InterfaceDescription; guid=[string]$_.InterfaceGuid; status=[string]$_.Status;
  bps=[int64]$_.ReceiveLinkSpeed; media=[string]$_.PhysicalMediaType; ndis=[string]$_.NdisPhysicalMedium;
  ipv4=@($c.IPv4Address | ForEach-Object { $_.IPAddress }); gw=@($c.IPv4DefaultGateway | ForEach-Object { $_.NextHop });
  dns=@(Get-DnsClientServerAddress -InterfaceIndex $_.ifIndex -AddressFamily IPv4 | ForEach-Object { $_.ServerAddresses }) } })
$t = Get-NetTCPSetting -SettingName Internet
[pscustomobject]@{ vxNet=1; adapters=$a; autotuning=[string]$t.AutoTuningLevelLocal } | ConvertTo-Json -Depth 4 -Compress`

func (e *Engine) NetDiscover() NetInfo {
	out, _, err := e.sys.Run("powershell", "-NoProfile", "-NonInteractive", "-Command", netScript)
	var ni NetInfo
	if err != nil {
		ni.Err = err.Error()
		return ni
	}
	var raw struct {
		Adapters []struct {
			Name, Desc, GUID, Status, Media, Ndis string
			Bps                                   int64
			IPv4, Gw, DNS                         []string
		} `json:"adapters"`
		AutoTuning string `json:"autotuning"`
	}
	i := strings.Index(out, "{")
	if i < 0 || json.Unmarshal([]byte(out[i:]), &raw) != nil {
		ni.Err = "network discovery returned no data"
		return ni
	}
	for _, r := range raw.Adapters {
		a := Adapter{Name: r.Name, Desc: r.Desc, GUID: strings.ToUpper(r.GUID), Status: r.Status, Mbps: r.Bps / 1e6,
			IPv4: r.IPv4, Gateway: r.Gw, DNS: r.DNS}
		a.Wifi = strings.Contains(r.Media, "802.11") || strings.EqualFold(r.Ndis, "9") || strings.Contains(strings.ToLower(r.Desc), "wi-fi") ||
			strings.Contains(strings.ToLower(r.Desc), "wireless")
		if v, ok, _ := e.sys.RegGet(tcpipIf+a.GUID, "NameServer"); ok && strings.TrimSpace(v.S) != "" {
			a.Static = true
		}
		ni.Adapters = append(ni.Adapters, a)
	}
	ni.AutoTuning = raw.AutoTuning
	sort.SliceStable(ni.Adapters, func(i, j int) bool {
		ui, uj := strings.EqualFold(ni.Adapters[i].Status, "Up"), strings.EqualFold(ni.Adapters[j].Status, "Up")
		return ui && !uj
	})
	return ni
}

// NetFindings turns network facts into findings for the overview.
func NetFindings(ni NetInfo) []Finding {
	var f []Finding
	act := ni.Active()
	if act == nil {
		return f
	}
	wired := false
	for _, a := range ni.Adapters {
		if !a.Wifi {
			wired = true
		}
	}
	if act.Wifi {
		if wired {
			f = append(f, Finding{Level: "warn", Title: L{"Интернет идёт через Wi‑Fi, хотя есть сетевая карта", "Traffic goes over Wi‑Fi although a network card is present"},
				Text: L{"Wi‑Fi добавляет задержку и скачки пинга. Кабель к роутеру — самое заметное улучшение сети для игр.", "Wi‑Fi adds latency and ping spikes. A cable to the router is the biggest network improvement for games."}, Go: "network"})
			f[len(f)-1].Row = &Row{"speed", L{"Сеть", "Network"}, L{"Есть сетевая карта, а идёт Wi‑Fi", "A network card is there, traffic uses Wi‑Fi"}, L{"Wi‑Fi", "Wi‑Fi"}, L{}, L{"кабель", "cable"}, L{"Открыть", "Open"}}
			f[len(f)-1].Easy = &Easy{L{"Интернет идёт по Wi‑Fi, а не по проводу", "The internet goes over Wi‑Fi, not a cable"}, L{"В играх по сети это даёт рывки. Если можете дотянуть провод до роутера, будет ровнее.", "This causes stutter in online games. A cable to the router is steadier."}}
		} else {
			f = append(f, Finding{Level: "info", Title: L{"Подключение по Wi‑Fi", "Connected over Wi‑Fi"},
				Text: L{"Для соревновательных игр кабель стабильнее: меньше джиттер и потерь. Проверьте пинг на странице «Сеть».", "For competitive games a cable is steadier: less jitter and loss. Check ping on the Network page."}, Go: "network"})
		}
	} else if act.Mbps > 0 && act.Mbps < 1000 {
		f = append(f, Finding{Level: "warn", Title: L{fmt.Sprintf("Сетевая карта работает на %d Мбит/с", act.Mbps), fmt.Sprintf("The network card runs at %d Mbit/s", act.Mbps)},
			Text: L{"Обычно это повреждённый кабель или кабель с 4 жилами вместо 8. Гигабитной карте нужен кабель Cat5e или лучше.", "This is usually a damaged cable or one with 4 wires instead of 8. A gigabit card needs a Cat5e cable or better."}, Go: "network"})
		f[len(f)-1].Row = &Row{"speed", L{"Сеть", "Network"}, L{"Проверьте кабель", "Check the cable"}, L{fmt.Sprintf("%d Мбит/с", act.Mbps), fmt.Sprintf("%d Mbit/s", act.Mbps)}, L{}, L{"1000 Мбит/с", "1000 Mbit/s"}, L{"Открыть", "Open"}}
		f[len(f)-1].Easy = &Easy{L{"Интернет по проводу работает медленнее, чем мог бы", "The wired internet is slower than it could be"}, L{"Чаще всего виноват старый или повреждённый провод. Попробуйте другой.", "Usually an old or damaged cable is to blame. Try another one."}}
	}
	return f
}

// ───────────────────────── network: latency and DNS tests ─────────────────────────

type PingResult struct {
	Target string  `json:"target"`
	Label  L       `json:"label"`
	Sent   int     `json:"sent"`
	Lost   int     `json:"lost"`
	Avg    float64 `json:"avg"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	Jitter float64 `json:"jitter"` // mean absolute difference between consecutive replies
}

func pingStats(target string, label L, samples []float64) PingResult {
	r := PingResult{Target: target, Label: label, Sent: len(samples), Min: math.Inf(1)}
	var ok []float64
	for _, s := range samples {
		if s < 0 {
			r.Lost++
			continue
		}
		ok = append(ok, s)
	}
	if len(ok) == 0 {
		r.Min = 0
		return r
	}
	sum := 0.0
	for i, s := range ok {
		sum += s
		r.Min = math.Min(r.Min, s)
		r.Max = math.Max(r.Max, s)
		if i > 0 {
			r.Jitter += math.Abs(s - ok[i-1])
		}
	}
	r.Avg = round(sum/float64(len(ok)), 1)
	if len(ok) > 1 {
		r.Jitter = round(r.Jitter/float64(len(ok)-1), 1)
	}
	r.Min, r.Max = round(r.Min, 1), round(r.Max, 1)
	return r
}

type pingTarget struct {
	ip    string
	label L
}

// NetPing measures latency to the router, the current DNS server and two public anchors.
func (e *Engine) NetPing(ni NetInfo, count int) []PingResult {
	var ts []pingTarget
	seen := map[string]bool{}
	add := func(ip string, l L) {
		if net.ParseIP(ip).To4() == nil || seen[ip] {
			return
		}
		seen[ip] = true
		ts = append(ts, pingTarget{ip, l})
	}
	if a := ni.Active(); a != nil {
		for _, g := range a.Gateway {
			add(g, L{"Роутер", "Router"})
		}
		for _, d := range a.DNS {
			add(d, L{"Текущий DNS", "Current DNS"})
		}
	}
	add("1.1.1.1", L{"Cloudflare (интернет)", "Cloudflare (internet)"})
	add("8.8.8.8", L{"Google (интернет)", "Google (internet)"})
	out := make([]PingResult, len(ts))
	var wg sync.WaitGroup
	for i, t := range ts {
		wg.Add(1)
		go func(i int, t pingTarget) {
			defer wg.Done()
			out[i] = pingStats(t.ip, t.label, e.sys.Ping(t.ip, count, 1000))
		}(i, t)
	}
	wg.Wait()
	return out
}

type DNSProvider struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Servers []string `json:"servers"`
	Note    L        `json:"note"`
}

var DNSProviders = []DNSProvider{
	{"cloudflare", "Cloudflare", []string{"1.1.1.1", "1.0.0.1"}, L{"Обычно самый быстрый; не фильтрует.", "Usually the fastest; no filtering."}},
	{"google", "Google", []string{"8.8.8.8", "8.8.4.4"}, L{"Стабильный, без фильтрации.", "Stable, no filtering."}},
	{"quad9", "Quad9", []string{"9.9.9.9", "149.112.112.112"}, L{"Блокирует известные вредоносные домены.", "Blocks known malicious domains."}},
	{"adguard", "AdGuard", []string{"94.140.14.14", "94.140.15.15"}, L{"Блокирует рекламу и трекеры на уровне DNS.", "Blocks ads and trackers at the DNS level."}},
}

var dnsTestHosts = []string{"steampowered.com", "steamcommunity.com", "discord.com", "youtube.com", "faceit.com", "google.com", "cloudflare.com", "wikipedia.org"}

type DNSResult struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Server  string  `json:"server"`
	Median  float64 `json:"median"` // ms
	Failed  int     `json:"failed"`
	Current bool    `json:"current"`
}

// NetDNSBench times the same lookups against the current DNS server and the known providers.
func (e *Engine) NetDNSBench(ni NetInfo) []DNSResult {
	var rs []DNSResult
	if a := ni.Active(); a != nil && len(a.DNS) > 0 && net.ParseIP(a.DNS[0]).To4() != nil {
		rs = append(rs, DNSResult{ID: "current", Name: a.DNS[0], Server: a.DNS[0], Current: true})
	}
	for _, p := range DNSProviders {
		dup := false
		for i := range rs {
			if rs[i].Server == p.Servers[0] {
				rs[i].ID, rs[i].Name, dup = p.ID, p.Name, true
			}
		}
		if !dup {
			rs = append(rs, DNSResult{ID: p.ID, Name: p.Name, Server: p.Servers[0]})
		}
	}
	var wg sync.WaitGroup
	for i := range rs {
		wg.Add(1)
		go func(r *DNSResult) {
			defer wg.Done()
			var ms []float64
			for _, h := range dnsTestHosts {
				v, err := e.sys.DNSQuery(r.Server, h)
				if err != nil {
					r.Failed++
					continue
				}
				ms = append(ms, v)
			}
			sort.Float64s(ms)
			if len(ms) > 0 {
				r.Median = round(ms[len(ms)/2], 1)
			}
		}(&rs[i])
	}
	wg.Wait()
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if (a.Median == 0) != (b.Median == 0) {
			return b.Median == 0
		}
		return a.Median < b.Median
	})
	return rs
}

// dnsQueryReal times one A lookup against one server, bypassing the system resolver cache.
func dnsQueryReal(server, host string) (float64, error) {
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		d := net.Dialer{Timeout: 2 * time.Second}
		return d.DialContext(ctx, "udp", net.JoinHostPort(server, "53"))
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	t := time.Now()
	ips, err := r.LookupIPAddr(ctx, host)
	if err != nil {
		return 0, err
	}
	if len(ips) == 0 {
		return 0, errors.New("no answer")
	}
	return float64(time.Since(t).Microseconds()) / 1000, nil
}

// ───────────────────────── network: changes ─────────────────────────

func findAdapter(ni NetInfo, guid string) *Adapter {
	for i := range ni.Adapters {
		if strings.EqualFold(ni.Adapters[i].GUID, guid) {
			return &ni.Adapters[i]
		}
	}
	return nil
}

func dnsAction(a *Adapter, servers []string) Action {
	act := Action{Kind: "dns", Key: tcpipIf + a.GUID, Name: a.Name}
	if len(servers) > 0 {
		act.Val = SZ(strings.Join(servers, ","))
	}
	return act
}

// NetSetDNS switches the DNS servers of one adapter (provider id or "auto" for DHCP). Journaled.
func (e *Engine) NetSetDNS(ni NetInfo, guid, provider string) error {
	a := findAdapter(ni, guid)
	if a == nil {
		return errors.New("adapter not found")
	}
	var servers []string
	title := L{"DNS: автоматически (DHCP) — " + a.Name, "DNS: automatic (DHCP) — " + a.Name}
	if provider != "auto" {
		for _, p := range DNSProviders {
			if p.ID == provider {
				servers = p.Servers
				title = L{"DNS: " + p.Name + " — " + a.Name, "DNS: " + p.Name + " — " + a.Name}
			}
		}
		if servers == nil {
			return errors.New("unknown DNS provider")
		}
	}
	return e.ApplyAdhoc(title, []Action{dnsAction(a, servers)})
}

// NetFlushDNS clears the resolver cache. Nothing to journal: the cache refills by itself.
func (e *Engine) NetFlushDNS() error {
	out, code, err := e.sys.Run("ipconfig", "/flushdns")
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("ipconfig: %s", strings.TrimSpace(out))
	}
	return nil
}

func normServers(s string) string {
	f := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
	return strings.Join(f, ",")
}
