# NetScope — Ağ Tarama (Network Scan) ve Açık Portlar (Open Ports) İş Akışı

Bu doküman, NetScope projesindeki **Ağ Tarama** ve **Açık Portlar** özelliklerinin uçtan uca (backend + frontend + sayfalar arası yönlendirme dahil) tüm teknik işleyişini anlatır. Amaç, başka bir Claude oturumunda bu dosya prompt olarak verildiğinde, aynı mimari ve davranışın tekrar üretilebilmesidir.

> Not: Bu doküman projenin kendi `CLAUDE.md` kurallarına (Model → Service → Handler → ViewModel dörtlü mimarisi, Türkçe hata mesajları, Pinia yok, i18n yok, native `fetch`, Tailwind CSS) uygun olarak yazılmıştır.

---

## 1. Özellik Özeti

İki araç, aynı veri kümesini (son ağ tarama sonucu) paylaşır:

1. **Ağ Tarama (`network-scan`)** — Bir IP aralığı taranır: hangi host'lar ayakta (ping), hostname, MAC adresi, MAC üreticisi (vendor) ve **yaygın portlardan hangileri açık**.
2. **Açık Portlar (`network-open-ports`)** — Aynı tarama sonucundaki cihazları, cihaz bazında değil **port satırı bazında** (her açık port ayrı satır) listeleyen ayrı bir görünüm. Bu sayfa kendi başına tarama yapmaz; sadece paylaşılan store'daki son sonucu okur.

Bu iki sayfa arasındaki köprü: Ağ Tarama tablosundaki her aktif cihaz satırında bir **"Port" butonu** vardır. Butona basınca:
- O cihazın IP'si "seçili IP" olarak state'e yazılır,
- Aktif sekme (`activeTool`) `network-open-ports` olarak değiştirilir,
- Açık Portlar sayfası açılır, tablo o IP'ye ait satır(lar)a otomatik scroll eder ve o satırları vurgular (highlight).

---

## 2. Backend Mimarisi (Model → Service → Handler → ViewModel → Router)

Proje dörtlü katman deseni izler. Ağ tarama özelliği için ilgili dosyalar:

```
backend/common/model/network_scan.go       # Input/Result struct'ları + durum sabitleri
backend/common/service/network_scanner.go   # İş mantığı (ping, ARP, port probe, MAC vendor)
backend/common/service/mac_vendor.go        # OUI tablosundan MAC → üretici eşlemesi
backend/api/viewmodel/network_scan.go       # Request/Response DTO + validasyon
backend/api/handlers/network_scan.go        # HTTP handler
backend/api/router/router.go                # Route wiring
```

Port kontrolü (tekil port testi, ayrı bir araç ama aynı port-probe mantığının temelini oluşturur):
```
backend/common/model/port_check.go
backend/common/service/port_checker.go
backend/api/viewmodel/port.go
backend/api/handlers/port.go
```

### 2.1 Model Katmanı — `common/model/network_scan.go`

```go
const (
    NetworkDeviceStatusActive     = "active"
    NetworkDeviceStatusNoResponse = "no_response"
    NetworkDeviceStatusError      = "error"
)

type NetworkScanInput struct {
    Range     string  // "192.168.1.1-254", "192.168.1.1-192.168.1.50", "192.168.1.10" gibi virgülle ayrılmış tokenlar
    TimeoutMs int
}

type NetworkScanDevice struct {
    IP         string
    Hostname   string
    MACAddress string
    Vendor     string
    OpenPorts  []NetworkOpenPort
    Status     string   // active | no_response | error
    Message    string
    Latency    time.Duration
    CheckedAt  time.Time
}

type NetworkOpenPort struct {
    Port    int
    Service string
}

type NetworkScanResult struct {
    Devices      []NetworkScanDevice
    ScannedCount int
    ActiveCount  int
    Duration     time.Duration
    ScannedAt    time.Time
}

type LocalNetworkResult struct {
    InterfaceName string
    IP            string
    CIDR          int
    Network       string
    Broadcast     string
    StartIP       string
    EndIP         string
    HostCount     int
    Limited       bool  // maxHosts sınırı yüzünden aralık daraltıldıysa true
}

type PingProbeResult struct {
    Status  string
    Message string
    Latency time.Duration
}

type PortProbeTarget struct {
    Port    int
    Service string
}
```

Bu katman DB'ye bağlı değildir; sadece veri taşıyan düz struct'lardır.

### 2.2 Servis Katmanı — `common/service/network_scanner.go`

Arayüz:
```go
type INetworkScanService interface {
    Scan(ctx context.Context, input model.NetworkScanInput) (model.NetworkScanResult, error)
    FindLocalNetwork() (model.LocalNetworkResult, error)
}
```

`NetworkScanService` struct'ı 4 bağımlılığı interface olarak alır (test edilebilirlik için):
- `NetworkPinger` — `Ping(ctx, target, timeout) model.PingProbeResult` (gerçek implementasyon: `SystemPinger`, sistem `ping` komutunu `exec.Command` ile çalıştırır, OS'a göre farklı argüman formatı kullanır — Windows: `-n 1 -w <ms>`, darwin/BSD: `-c 1 -W <ms>`, diğer (Linux): `-c 1 -W <saniye>`).
- `HostResolver` — `LookupAddr` (reverse DNS, hostname bulmak için, `DefaultHostResolver` → `net.DefaultResolver.LookupAddr`).
- `ARPProvider` — `Read(ctx) (map[string]string, error)` (gerçek implementasyon: `arp -an` komutunu çalıştırıp regex ile IP↔MAC eşlemesi çıkarır: `SystemARPProvider`).
- `PortProber` — `Probe(ctx, target, ports, timeout) []model.NetworkOpenPort` (gerçek implementasyon: `TCPPortProber`, her port için ayrı goroutine'de `net.Dialer.DialContext` ile TCP connect denemesi).

Constructor: `NewNetworkScanService(defaultTimeout, maxHosts, workers)` → varsayılanlar: `defaultNetworkScanTimeout = 1s`, `defaultNetworkScanMaxHost = 1024`, `defaultNetworkScanWorkers = 50`. Değerler clamp edilir: `timeout ∈ [250ms, 5s]`, `workers ∈ [1, 256]`.

#### `Scan` akışı adım adım:

1. `parseIPQuery(input.Range, maxHosts)` — Range string'i parse edilir (bkz. §2.3). Sonuç: sıralı, tekilleştirilmiş `[]uint32` IP listesi.
2. Timeout hesaplanır: `input.TimeoutMs` > 0 ise onu kullan, yoksa `s.defaultTimeout`; sonra `[250ms, 5s]` aralığına clamp edilir.
3. `hostCount` kadar boy bir `results []model.NetworkScanDevice` slice'ı ayrılır (index-sıralı, her host'un yeri sabit kalır).
4. Worker pool kurulur: `workerCount = min(s.workers, hostCount)`. Her worker bir `jobs` kanalından `{Index, IP}` okuyup `s.scanHost(ctx, ip, timeout)` çağırır ve sonucu `results[job.Index]`'e yazar (race yok çünkü her worker farklı index'e yazıyor).
5. Job'lar kanala push edilir; `ctx.Done()` gelirse tarama iptal edilir.
6. Tüm worker'lar bitince `s.enrichActiveDevices(ctx, results)` çağrılır:
   - **`applyMACAddresses`**: `arp -an` çıktısı okunur (1 saniyelik ayrı context ile), aktif cihazların IP'sine göre MAC bulunur, bulunursa `lookupMACVendor(mac)` ile OUI tablosundan üretici adı çözülür (`mac_vendor.go`, `data/oui.tsv` dosyasından embed edilmiş ~40.000 kayıt; MAC'in ilk 6 hex karakteri (OUI prefix) anahtar olarak kullanılır).
   - **`applyOpenPorts`**: Sadece `status == active` olan cihazlar için, yine bir worker pool (`min(workers, activeCount)`) ile her cihaza `portProber.Probe(ctx, ip, defaultPortProbeTargets, defaultNetworkPortProbeTimeout)` çağrılır. `defaultNetworkPortProbeTimeout = 450ms`.
7. `activeCount` hesaplanır (status == active olanlar sayılır).
8. `model.NetworkScanResult{Devices, ScannedCount, ActiveCount, Duration, ScannedAt}` döner.

#### `scanHost` (tek host için):
```go
pingResult := s.pinger.Ping(ctx, ip, timeout)
device := NetworkScanDevice{IP, Status: pingResult.Status, Message, Latency, CheckedAt}
if pingResult.Status == active {
    device.Hostname = s.lookupHostname(ctx, ip)  // 750ms timeout'lu reverse DNS
}
```

#### `TCPPortProber.Probe` — açık port taraması:
Sabit **yaygın port listesi** (`defaultPortProbeTargets`), her cihaz için tamamen taranır:

| Port | Servis      |
|------|-------------|
| 21   | FTP         |
| 22   | SSH         |
| 23   | Telnet      |
| 25   | SMTP        |
| 53   | DNS         |
| 80   | HTTP        |
| 139  | NetBIOS     |
| 443  | HTTPS       |
| 445  | SMB         |
| 3306 | MySQL       |
| 3389 | RDP         |
| 5432 | PostgreSQL  |
| 5900 | VNC         |
| 8080 | HTTP Alt    |
| 9100 | Printer     |

Her port için ayrı goroutine açılır, `net.Dialer{Timeout: 450ms}.DialContext(ctx, "tcp", ip:port)` denenir; bağlantı başarılıysa hemen kapatılır ve `{Port, Service}` sonuç kanalına yazılır. Tüm goroutine'ler bitince sonuçlar port numarasına göre `sort.Slice` ile sıralanır ve dönülür. Bağlanamayan portlar sonuç listesine hiç girmez (yani "kapalı port" ayrı bir kayıt olarak dönmez, sadece açık olanlar listelenir).

#### `FindLocalNetwork` (Kendi Ağımı Tara özelliği):
- `net.Interfaces()` ile tüm network interface'ler gezilir; loopback ve down olanlar atlanır.
- Her interface'in IPv4 adresleri arasından private olan (`10.x`, `172.16-31.x`, `192.168.x`) ilk bulunan tercih edilir; hiç private yoksa ilk uygun (fallback) adres kullanılır.
- `localNetworkFromIPNet` CIDR maskesinden network/broadcast/start/end IP hesaplar (network ve broadcast adresleri host aralığından hariç tutulur, `/31` ve `/32` özel durumları var).
- Eğer host sayısı `maxHosts`'u (varsayılan 1024) aşıyorsa `limitedLocalScanRange` ile aralık daraltılır (öncelik: kullanıcının bulunduğu `/24` bloğu; o da sığmıyorsa kullanıcının IP'si etrafında ortalanmış bir pencere) ve `Limited: true` işaretlenir.
- Sonuç: `LocalNetworkResult{InterfaceName, IP, CIDR, Network, Broadcast, StartIP, EndIP, HostCount, Limited}`.

### 2.3 IP Aralığı Parse Kuralları (`parseIPQuery` / `parseIPToken`)

`Range` alanı virgülle ayrılmış token'lar içerebilir, her token 3 formattan biri olabilir:
- Tekil IP: `192.168.1.10`
- Tam aralık: `192.168.1.1-192.168.1.50`
- Kısaltılmış aralık (son oktet): `192.168.1.1-50` (başlangıcın ilk 3 oktetini alır, sadece son oktet değişir)

Tüm token'lardan üretilen IP'ler bir `map[uint32]struct{}` ile tekilleştirilir; toplam benzersiz sayı `maxHosts`'u aşarsa hemen hata döner (`"tarama aralığı en fazla %d IP olabilir"`) — bellek tükenmesine karşı erken abort. Sonuçta sıralı `[]uint32` listesi döner.

### 2.4 Handler — `api/handlers/network_scan.go`

```go
type NetworkScanHandler struct {
    networkScanService service.INetworkScanService
}

func (h NetworkScanHandler) Scan(c *fiber.Ctx) error {
    var request viewmodel.NetworkScanRequest
    c.BodyParser(&request)          // hata → 400 "geçersiz istek gövdesi"
    request.Validate()              // hata → 400 (Türkçe mesaj)
    result, err := h.networkScanService.Scan(c.UserContext(), request.ToServiceInput())
    // hata → 400 (Türkçe mesaj)
    return c.JSON(viewmodel.NewNetworkScanResponse(result))
}

func (h NetworkScanHandler) LocalNetwork(c *fiber.Ctx) error {
    result, err := h.networkScanService.FindLocalNetwork()
    return c.JSON(viewmodel.NewLocalNetworkResponse(result))
}
```

### 2.5 ViewModel — `api/viewmodel/network_scan.go`

```go
type NetworkScanRequest struct {
    Range     string `json:"range"`
    TimeoutMs int    `json:"timeoutMs"`
}
func (r NetworkScanRequest) Validate() error {
    if strings.TrimSpace(r.Range) == "" {
        return errors.New("taranacak IP aralığı zorunludur")
    }
    return nil
}
func (r NetworkScanRequest) ToServiceInput() model.NetworkScanInput { ... }
```

Response DTO'ları backend `time.Duration` → milisaniye (`int64`), `time.Time` → RFC3339 UTC string'e çevrilir. `LatencyMs` alanı `*int64` (nullable — cihaz aktif değilse latency 0 olabileceğinden pointer kullanılıyor, `nil` ise frontend'de `-` gösterilir).

```go
type NetworkScanResponse struct {
    Success      bool
    ScannedCount int
    ActiveCount  int
    DurationMs   int64
    ScannedAt    string
    Devices      []NetworkScanDeviceResponse
}
type NetworkScanDeviceResponse struct {
    IP, Hostname, MACAddress, Vendor string
    OpenPorts  []NetworkOpenPortResponse
    Status, Message string
    LatencyMs  *int64
    CheckedAt  string
}
type NetworkOpenPortResponse struct { Port int; Service string }
type LocalNetworkResponse struct {
    Success bool
    InterfaceName, IP string
    CIDR int
    Network, Broadcast, StartIP, EndIP string
    HostCount int
    Limited bool
}
```

### 2.6 Router Wiring — `api/router/router.go`

```go
networkScanService := service.NewNetworkScanService(
    a.Cfg.Server.NetworkScanTimeout,
    a.Cfg.Server.NetworkScanMaxHost,
    a.Cfg.Server.NetworkScanWorkers,
)
networkScanHandler := handlers.NewNetworkScanHandler(networkScanService)

api.Get("/network/local", networkScanHandler.LocalNetwork)
api.Post("/network/scan", networkScanHandler.Scan)
```

### 2.7 Config — `pkg/config/config.go` (env değişkenleri)

| Env değişkeni                          | Varsayılan | Anlamı                                  |
|------------------------------------------|-----------|-------------------------------------------|
| `NETSCOPE_NETWORK_SCAN_TIMEOUT_MS`       | 1000      | Her ping için varsayılan timeout          |
| `NETSCOPE_NETWORK_SCAN_MAX_HOSTS`        | 1024      | Tek taramada taranabilecek max host sayısı|
| `NETSCOPE_NETWORK_SCAN_WORKERS`          | 50        | Eşzamanlı worker (goroutine) sayısı       |
| `NETSCOPE_PORT_CHECK_TIMEOUT_MS`         | 3000      | Tekil port kontrolü (ayrı araç) timeout   |

Config `os.Getenv` tabanlıdır, Viper kullanılmaz.

---

## 3. Frontend Mimarisi

### 3.1 Tip Tanımları — `frontend/src/model/network.ts`

```ts
export type NetworkScanStatus = 'active' | 'no_response' | 'error'

export interface NetworkScanDevice {
  checkedAt: string
  hostname: string
  ip: string
  latencyMs: number | null
  macAddress: string
  vendor: string
  message: string
  openPorts: NetworkOpenPort[]
  status: NetworkScanStatus
}

export interface NetworkOpenPort {
  port: number
  service: string
}

export interface NetworkScanResponse {
  success: boolean
  scannedCount: number
  activeCount: number
  durationMs: number
  scannedAt: string
  devices: NetworkScanDevice[]
}

export interface LocalNetworkResponse {
  success: boolean
  interfaceName: string
  ip: string
  cidr: number
  network: string
  broadcast: string
  startIp: string
  endIp: string
  hostCount: number
  limited: boolean
}

export interface NetworkScanFormState {
  range: string
  timeoutMs: number
}
```

### 3.2 Servis Katmanı — `frontend/src/services/network-scanner.ts`

Native `fetch` ile backend'e istek atar (axios yok). `API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081/api'`.

```ts
scanNetwork(input: NetworkScanRequest): Promise<NetworkScanResponse>   // POST /network/scan
getLocalNetwork(): Promise<LocalNetworkResponse>                        // GET  /network/local
wakeOnLAN(input: WakeOnLANRequest): Promise<WakeOnLANResponse>          // POST /network/wake
```

Hata durumunda response body'sindeki `message` alanı (Fiber'in `fiber.NewError` ile ürettiği JSON) okunur ve `Error` olarak fırlatılır; body okunamazsa genel Türkçe mesaj kullanılır.

### 3.3 Paylaşılan State — `frontend/src/store/network-scan.ts`

Pinia **yok**; modül seviyesinde (module-scope) `ref`/`computed` tutan composable state deseni kullanılıyor. Bu dosya module olarak bir kere yüklenir, tüm `useNetworkScanStore()` çağıranları **aynı** ref'lere referans verir (singleton gibi davranır) — bu sayede Ağ Tarama sayfası ile Açık Portlar sayfası aynı veriyi paylaşır.

```ts
const scannedCount = ref(0)
const activeCount = ref(0)
const durationMs = ref(0)
const scannedAt = ref('')
const devices = ref<NetworkScanResponse['devices']>([])
const selectedIp = ref('')   // "Port" butonuna basılan IP — sayfa geçişi için köprü

const hasScanResult = computed(() => scannedCount.value > 0 || devices.value.length > 0)
const openPortDevices = computed(() =>
  devices.value.filter((device) => device.status === 'active' && device.openPorts.length > 0),
)

function setSelectedIp(ip: string) { selectedIp.value = ip }
function setScanResult(result: NetworkScanResponse) { /* tüm alanları result'tan kopyalar */ }
function clearScanResult() { /* tüm alanları sıfırlar */ }

export function useNetworkScanStore() {
  return { activeCount, clearScanResult, devices, durationMs, hasScanResult,
           openPortDevices, scannedAt, scannedCount, selectedIp, setScanResult, setSelectedIp }
}
```

**Kritik nokta:** `selectedIp` sadece "hangi satıra scroll+highlight yapılacağını" tutar; Açık Portlar sayfası zaten **tüm** açık portları gösterir, filtre olarak kullanılmaz. Yani "Port" butonuna basmak listeyi o IP'ye daraltmaz, sadece o IP'nin satırına odaklanmayı sağlar.

### 3.4 Sayfalar Arası Yönlendirme — `frontend/src/App.vue`

Proje **router kullanmıyor** (Vue Router yok). Sekme geçişi `ToolKey` enum'u ve `v-if/v-else-if` zinciri ile manuel yapılıyor.

```ts
const activeTool = ref<ToolKey>('home')
const { setSelectedIp } = useNetworkScanStore()

function viewOpenPorts(ip: string) {
  setSelectedIp(ip)                        // 1) store'a seçili IP yazılır
  activeTool.value = 'network-open-ports'  // 2) sekme değiştirilir
}
```

```html
<NetworkScanPage
  v-else-if="activeTool === 'network-scan'"
  @view-open-ports="viewOpenPorts"
/>
<NetworkOpenPortsPage v-else-if="activeTool === 'network-open-ports'" />
```

Yani **event zinciri**:
```
NetworkScanResults.vue  (buton click)
   → emit('viewOpenPorts', device.ip)
NetworkScanForm/... geçmeden direkt
network-scan.vue (page)
   → emit('viewOpenPorts', $event)   // aynı isimle App'e yeniden fırlatılır
App.vue
   → viewOpenPorts(ip) çağrılır
       → useNetworkScanStore().setSelectedIp(ip)
       → activeTool.value = 'network-open-ports'
network-open-ports.vue (page) render edilir
   → store'daki selectedIp değiştiği için `watch(selectedIp, ...)` tetiklenir
   → nextTick() sonrası ilgili <tr ref> bulunur, scrollIntoView({behavior:'smooth', block:'center'})
```

`ToolKey` tipi (`model/tool.ts`) içinde `'network-scan'` ve `'network-open-ports'` **ayrı iki sekme** olarak tanımlıdır; `TOOL_META` başlıkları: "Ağ Tarama" ve "Açık Portlar". Bu iki değer aynı zamanda üst navigasyon (DefaultLayout / sekme listesi) içinde de görünür — kullanıcı doğrudan üstteki sekmeye tıklayarak da Açık Portlar'a gidebilir (bu durumda `selectedIp` boş kalır, hiçbir satır highlight edilmez, `watch(..., {immediate:true})` scroll yapmaz çünkü `if (!ip) return`).

### 3.5 Ağ Tarama Sayfası — `pages/network-scan.vue`

Bileşen ağacı: `ToolCard` (ortak kart wrapper) > `NetworkScanForm` (IP aralığı + timeout input'ları) + local network banner + hata/aksiyon mesajları + `NetworkScanResults` (tablo).

Akış:
1. Kullanıcı `scanState.range` (varsayılan `"192.168.1.1-254"`) ve `timeoutMs` (500/1000/3000 seçenekleri) girer, **"Tara"** butonuna basar → `runScan()` → `runNetworkScan({range, timeoutMs})`.
   - Alternatif olarak **"Kendi Ağımı Tara"** butonu → `scanLocalNetwork()`: önce `GET /network/local` çağrılır, dönen `startIp-endIp` aralığı `scanState.range`'e yazılır, sonra aynı `runNetworkScan` çağrılır.
2. `runNetworkScan`: `clearScanResult()` (önceki sonucu temizler) → `isScanning = true` → `scanNetwork(input)` (POST `/network/scan`) → başarılıysa `setScanResult(result)` (store güncellenir) → hata varsa Türkçe hata mesajı `scanError`'a yazılır → `finally` içinde `isScanning = false`.
3. `NetworkScanResults` bileşeni store'dan gelen `devices`'ı gösterir (props olarak page'den geçiliyor, store doğrudan da okunabilir ama burada page üstünden prop olarak akıyor).
4. Her satırda (sadece **aktif** cihazlar listelenir, `activeDevices = devices.filter(status === 'active')`):
   - IP, Durum rozeti, Cihaz Adı, Üretici, MAC, **Aksiyonlar** (Port butonu + varsa Uyandır butonu), Gecikme, Mesaj.
   - **"Port" butonu**: her zaman görünür, `@click="emit('viewOpenPorts', device.ip)"`. Tooltip: "Bu IP'nin açık portlarını Açık Portlar sekmesinde göster".
   - **"Uyandır" butonu**: sadece `device.macAddress` doluysa görünür, Wake-on-LAN paketi gönderir (`wakeOnLAN` servis çağrısı, broadcast IP olarak son bulunan local network'ün broadcast'i ya da `255.255.255.255` fallback, port sabit `9`).
5. İnaktif IP'ler tablo altında "aralık" haline getirilip özetlenir (`buildInactiveRanges`: ardışık inaktif IP'leri `start-end` aralığına sıkıştırır, en fazla 8 aralık gösterilir, fazlası "+N aralık daha" ile özetlenir).
6. **CSV Dışa Aktarma**: `exportCSV()` — tüm `devices` (aktif/inaktif fark etmeksizin) CSV'ye dökülür (`IP, Durum, Cihaz Adı, Üretici, MAC, Açık Portlar, Gecikme, Mesaj` kolonları), `Blob` + `URL.createObjectURL` ile `netscope-ag-tarama-<timestamp>.csv` adıyla indirilir.

### 3.6 Açık Portlar Sayfası — `pages/network-open-ports.vue`

Bu sayfa **kendi başına API çağrısı yapmaz**; tamamen `useNetworkScanStore()`'daki paylaşılan state'i okur.

```ts
const openPortRows = computed(() =>
  openPortDevices.value.flatMap((device) => device.openPorts.map((port) => ({ device, port })))
)
```
→ Yani her satır bir **(cihaz, port) çifti**dir; bir cihazın 3 açık portu varsa 3 ayrı satır oluşur (cihaz bilgileri — IP/hostname/vendor/MAC — her satırda tekrarlanır).

Üst metrik kartları: Taranan (scannedCount), Aktif Cihaz (activeCount), Açık Port (toplam openPorts sayısı, tüm cihazlar), Son Tarama (scannedAt formatlanmış + durationMs).

Boş durumlar:
- Hiç tarama yapılmamışsa (`!hasScanResult`): "Henüz ağ taraması yok" uyarısı + "önce Ağ Tarama > Tara ya da Kendi Ağımı Tara işlemini çalıştır" yönlendirmesi.
- Tarama yapılmış ama açık port bulunamamışsa (`openPortDevices.length === 0`): "Son taramada açık port bulunamadı" + açıklama (sadece yaygın portların kontrol edildiği notu).

Tablo kolonları: IP, Cihaz Adı, Üretici, MAC, **Port**, **Servis**, **Aksiyon**.

**Aksiyon kolonu** — `utils/network-device-actions.ts` → `portAction(ip, port)` fonksiyonu porta göre bir aksiyon üretir:
- Port `443` → `{kind: 'web', label: 'HTTPS', value: 'https://<ip>'}`
- Port `80` → `{kind: 'web', label: 'HTTP', value: 'http://<ip>'}`
- Port `3000/5000/5173/8000/8080/8081/8443` → web (8443 https, diğerleri http) `http(s)://<ip>:<port>`
- Port `22` → `{kind: 'command', label: 'SSH', value: 'ssh <ip>'}`
- Port `3389` → `{kind: 'command', label: 'RDP', value: 'mstsc /v:<ip>'}`
- Diğer tüm portlar → `null` (aksiyon yok, `-` gösterilir)

`kind: 'web'` olan aksiyonlar için buton `window.open(url, '_blank', 'noopener,noreferrer')` ile yeni sekmede açar. `kind: 'command'` olanlar için buton `navigator.clipboard.writeText(command)` ile komutu panoya kopyalar ve 1.4 saniyeliğine buton metnini "Kopyalandı" yapar (`copiedActionKey` state'i + `window.setTimeout`).

**Seçili IP'ye scroll/highlight mekanizması** (Ağ Tarama'dan gelen yönlendirmenin frontend karşılığı):
```ts
const rowRefs = ref(new Map<string, HTMLTableRowElement[]>())

function setRowRef(ip: string, el: Element | null) {
  // her <tr :ref="(el) => setRowRef(row.device.ip, el)"> için IP başına satır referanslarını biriktirir
}

watch(selectedIp, (ip) => {
  if (!ip) return
  nextTick(() => {
    rowRefs.value.get(ip)?.[0]?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  })
}, { immediate: true })
```
Satır render'ında: `:class="row.device.ip === selectedIp ? 'bg-primary-subtle ring-1 ring-inset ring-primary/30' : ''"` — seçili IP'ye ait tüm satırlar (birden fazla port varsa hepsi) mavi/primary arka plan + ring ile vurgulanır. Bu highlight **kalıcıdır** (ör. sayfadan çıkıp geri dönene kadar) çünkü `selectedIp` başka bir "Port" tıklaması ya da `clearScanResult` olana kadar değişmez.

Alt bilgi kutusu: "N farklı servis etiketi bulundu" — `uniqueServiceCount` = tüm açık portların `service` alanlarının `Set` ile tekilleştirilmiş sayısı.

---

## 4. Uçtan Uca Senaryo (Örnek Kullanıcı Akışı)

1. Kullanıcı Ağ Tarama sekmesinde `192.168.1.1-254` yazar, "Tara"ya basar.
2. Frontend `POST /api/network/scan` isteği atar: `{ "range": "192.168.1.1-254", "timeoutMs": 1000 }`.
3. Backend: `parseIPQuery` 254 IP üretir → 50 worker'lık pool ile paralel ping (`ping -c 1 -W 1` benzeri) → aktif çıkan host'lar için ARP tablosundan MAC, MAC'ten OUI vendor, ve 15 yaygın port için paralel TCP connect denemesi.
4. Backend JSON döner: her cihaz için `status`, `hostname`, `macAddress`, `vendor`, `openPorts: [{port, service}, ...]`.
5. Frontend `setScanResult(result)` ile store'u doldurur; tablo aktif cihazları listeler.
6. Kullanıcı `192.168.1.15` satırındaki **"Port"** butonuna basar.
7. `NetworkScanResults` → `emit('viewOpenPorts', '192.168.1.15')` → `network-scan.vue` (page) aynı event'i yukarı taşır → `App.vue.viewOpenPorts('192.168.1.15')` çalışır:
   - `setSelectedIp('192.168.1.15')`
   - `activeTool.value = 'network-open-ports'`
8. `NetworkOpenPortsPage` mount/render edilir; store'daki `devices` hâlâ doludur (aynı module-scope state), `openPortRows` hesaplanır.
9. `watch(selectedIp, ..., {immediate: true})` tetiklenir, `192.168.1.15`'e ait ilk satır bulunur ve `scrollIntoView` ile ekrana kaydırılır; o IP'ye ait tüm port satırları primary renkte vurgulanır.
10. Kullanıcı port satırındaki aksiyon butonuna basarak (ör. port 22 → SSH) `ssh 192.168.1.15` komutunu panoya kopyalayabilir ya da (port 80/443) tarayıcıda yeni sekmede açabilir.

---

## 5. Diğer İlgili Notlar

- **Tek seferlik port kontrolü** (`port-checker.vue` / `PortHandler.Check` / `POST /api/ports/check`) bu iş akışından **bağımsız ayrı bir araçtır** — tek bir hedef+port için `net.Dialer.DialContext` ile bağlantı denenir, `open/closed/timeout` durumu döner. Ağ tarama sırasındaki port probe mantığıyla (TCP connect denemesi) aynı temel tekniği kullanır ama ayrı kod yoludur, birbirini çağırmaz.
- Ağ tarama sonucu **kalıcı değildir** (DB yok); sadece frontend module-scope state'inde tutulur, sayfa yenilenirse (`F5`) kaybolur.
- `openPorts` listesi backend'de **sadece taranan 15 sabit portla sınırlıdır** — kapsamlı bir port tarayıcı değildir, "yaygın servis" tespiti amaçlıdır.
- Sekmeler arası geçiş tamamen client-side'dır, URL değişmez (Vue Router yok); tarayıcı geri/ileri tuşları sekme durumunu etkilemez.
