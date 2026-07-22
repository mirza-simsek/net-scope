# CLAUDE.md — NetScope Projesi

Bu doküman, bu projede çalışırken her zaman uyulması gereken kuralları içerir. Buradaki kurallar diğer varsayılan davranışların üzerine geçer ve olduğu gibi uygulanmalıdır.

---

## 0. En Önemli Kural

**BEN (kullanıcı) DEMEDEN HİÇBİR YERİ DÜZELTMEYE KALKMA.**
- Sadece istenen/belirtilen alanı düzenle. İlgisiz dosyalarda "yeri gelmişken" hata düzeltmesi, refactor, tip düzeltmesi yapma.
- Bir şeyi yapmadan önce "onaylıyor musun?" gibi tekrar sorma — kullanıcı zaten ne istediğini söylemiştir, direkt uygula.
- Yorum satırlarını kullanıcı açıkça "kaldır" demediği sürece asla silme veya değiştirme.

---

## 1. Genel Kurallar

- Golang ve Vue.js için profesyonel düzeyde kod yaz.
- Gereksiz yere yeni dosya oluşturma; mevcut yapıya uygun kal.
- Kısa, okunabilir ve sürdürülebilir kod yazmaya özen göster.
- Kod değişikliği yaparken mevcut yapıyı incele ve aynı mimariyi/deseni takip et (bkz. aşağıdaki "Mevcut Desenler" bölümleri).
- Cevapları Türkçe yaz.
- DRY (Don't Repeat Yourself) ve KISS (Keep It Simple, Stupid) prensiplerine uy.
- Anlamlı olmayan / kodun zaten söylediği şeyi tekrar eden yorumlar ekleme; yorum sadece kodun WHY'ını (gizli bir kısıtı, tuhaf bir workaround'u) açıklamıyorsa gerek yoktur.
- Hata yakalama (error handling) ve edge-case'lere dikkat et, ama olmayacak senaryolar için gereksiz validasyon/fallback ekleme.
- Doğrulama/test amacıyla başlattığın her arka plan süreci (backend `go run`, frontend dev server vb.) iş bitince MUTLAKA sonlandır. Kullanıcının zaten çalışan bir süreci varsa (kendi başlattığı) ona dokunma; sadece kendi başlattığın süreçleri kapat.

---

## 2. Proje Özeti

NetScope, Go backend (Fiber) ve Vue 3 frontend'den oluşan, ağ ile ilgili küçük araçlar sunan bir toolkit'tir:
- Port kontrolü (port-checker)
- Ağ tarama + açık port keşfi (network-scanner)
- Wake-on-LAN
- Subnet hesaplama (tamamen frontend tarafında)

Önemli mimari farklar (diğer projelerden farklı olarak):
- **Veritabanı yok.** ORM, migration, tablo katmanı bulunmuyor — `common/model` sadece Go struct'larından ibaret, DB'ye bağlı değil.
- **Multi-tenant değil.** Tek kiracılı, tek instance çalışan basit bir API.
- **i18n dosyası yok.** Hata mesajları ve arayüz metinleri doğrudan Türkçe string olarak koda yazılıyor.

---

## 3. Dizin Yapısı

```
net-scope/
├── backend/
│   ├── api/
│   │   ├── cmd/            # main.go (entry point)
│   │   ├── handlers/       # HTTP handler'lar (health, port, network_scan, wake_on_lan)
│   │   ├── router/         # Fiber route + servis/handler wiring (router.go)
│   │   └── viewmodel/      # Request/Response DTO'ları + validasyon
│   ├── common/
│   │   ├── model/           # Input/Result struct'ları + domain sabitleri (DB'ye bağlı değil)
│   │   └── service/        # İş mantığı (port_checker, network_scanner, wake_on_lan, mac_vendor)
│   │       └── data/        # Statik veri (örn. MAC vendor tablosu)
│   ├── pkg/
│   │   ├── app/             # Fiber app bootstrap (App.New, middleware, error handler)
│   │   └── config/          # Ortam değişkeni tabanlı config (Viper YOK, os.Getenv)
│   ├── go.mod
│   └── go.sum
└── frontend/
    ├── src/
    │   ├── assets/          # Global stiller (Tailwind)
    │   ├── components/      # Özellik bazlı bileşenler (network/, port/, subnet/, ui/)
    │   ├── layouts/         # Layout bileşenleri (default.vue + alt bileşenler)
    │   ├── model/           # TypeScript tipleri (network.ts, tool.ts)
    │   ├── pages/            # Araç sayfaları (port-checker.vue, network-scan.vue, vb.)
    │   ├── services/        # Backend'e fetch ile istek atan servisler
    │   ├── store/           # Composable tabanlı state (Pinia YOK)
    │   └── utils/            # Yardımcı fonksiyonlar
    ├── package.json
    └── vite.config.ts
```

---

## 4. Teknoloji Yığını

### Backend (Go)
| Bileşen         | Teknoloji                     |
|------------------|-------------------------------|
| Web Framework    | Fiber v2                      |
| Veritabanı       | Yok                           |
| Yapılandırma     | `os.Getenv` tabanlı (Viper yok)|
| Test             | Standart `testing` paketi (testify yok), Türkçe test/subtest isimleri |
| Go Sürümü        | 1.23.1                        |

### Frontend
| Bileşen          | Teknoloji                     |
|------------------|--------------------------------|
| Framework        | Vue 3 (`<script setup lang="ts">`) |
| Stil             | Tailwind CSS 4                |
| İkonlar          | `@lucide/vue`                 |
| State Yönetimi   | Composable tabanlı modül state (`store/`), Pinia yok |
| Routing          | Yok — `App.vue` içinde `ToolKey` ile manuel sekme geçişi |
| HTTP Client      | Native `fetch` (axios yok)     |
| Build Tool       | Vite                          |
| Paket Yöneticisi | `npm`                         |
| i18n             | Yok — metinler doğrudan Türkçe |

---

## 5. Backend (Golang) Kuralları

1. **Modül yolu**: `github.com/mirza-simsek/net-scope/backend`
2. **Model katmanı** (`common/model/`):
   - Servislerin kullandığı tüm `Input`/`Result` (ve ilgili alt) struct'ları ile durum sabitleri (örn. `PortStatusOpen`, `NetworkDeviceStatusActive`) burada tanımlanır.
   - Bu katman DB'ye bağlı değildir (ORM yok); sadece veri taşıyan düz struct'lardır.
   - Servis interface'leri (`IXxxService`) bu model tiplerini parametre/dönüş olarak kullanır.
   - Bkz. örnek: `backend/common/model/port_check.go`.
3. **Servis katmanı** (`common/service/`):
   - Her servis `common/model`'deki `Input`/`Result` tiplerini kullanan bir `IXxxService` arayüzü tanımlar.
   - Constructor pattern: `NewXxxService(...)`.
   - Servisler DB'ye erişmez, dışarıya (ağ) erişir (net.Dial, ARP, WOL paketi vb.).
   - Bkz. örnek: `backend/common/service/port_checker.go`.
4. **Handler yapısı** (`api/handlers/`):
   - Handler struct'ı ilgili servisi constructor'da alır: `NewXxxHandler(service)`.
   - Handler metodu `c *fiber.Ctx` alır, `error` döner.
   - Bkz. örnek: `backend/api/handlers/port.go`.
5. **ViewModel yapısı** (`api/viewmodel/`):
   - Request struct'ı `Validate() error` metoduna ve `ToServiceInput()` (→ `model.XxxInput`) dönüşümüne sahiptir.
   - Response struct'ı `NewXxxResponse(result model.XxxResult)` fonksiyonuyla oluşturulur.
6. **Router**: Tüm servis + handler wiring'i `backend/api/router/router.go` içinde tek yerde yapılır. Yeni bir endpoint eklerken bu dosyaya route ekle.
7. **Hata yönetimi**:
   - `fiber.NewError(fiber.StatusBadRequest, "türkçe hata mesajı")` şeklinde döndürülür.
   - **Bu projede i18n dosyası (tr.json/en.json) YOK.** Hata mesajları doğrudan Türkçe string olarak koda yazılır (bkz. `errors.New("hedef zorunludur")`, `errors.New("port 1 ile 65535 arasında olmalıdır")`). Ayrı bir i18n dosyası ekleme, mevcut düzene uy.
8. **Yapılandırma**: `backend/pkg/config/config.go` içinde `getEnv`/`getEnvInt` helper'ları ile ortam değişkeni okunur. Yeni config alanı eklerken bu helper'ları kullan, Viper gibi bir kütüphane ekleme.
9. **Test**: Stdlib `testing` paketiyle table-driven test yazılır (testify kullanılmıyor), test case isimleri Türkçe olur. Bkz. `backend/common/service/port_checker_test.go`.
10. Backend tarafında sadece belirtilen alanı düzenle; gereksiz hata düzeltmelerinden veya ilgisiz refactor'lardan kaçın.
11. Yeni bir işlem/araç eklemeden önce benzer işlevi yerine getiren mevcut dosyaları (örn. `model/port_check.go` + `service/port_checker.go` + `handlers/port.go` + `viewmodel/port.go` dörtlüsü) incele ve aynı dörtlü yapıyı (Model → Service → Handler → ViewModel) takip et.

---

## 6. Frontend (Vue.js) Kuralları

1. **Composition API** ve `<script setup lang="ts">` kullanılır.
2. **Routing yok** — yeni bir araç eklerken `frontend/src/model/tool.ts` içindeki `ToolKey`/`TOOL_META`'ya girdi ekle ve `App.vue` içindeki sekme anahtarlama mantığına dahil et.
3. **State yönetimi**: Pinia yok; `store/` altında modül seviyesinde `ref`/`computed` tutan composable fonksiyonlar kullanılır (bkz. `store/network-scan.ts`). Yeni store eklerken bu deseni takip et.
4. **HTTP istekleri**: `services/` altında native `fetch` ile backend'e istek atılır, axios kullanılmaz (bkz. `services/port-checker.ts`).
5. **TypeScript**: Model tipleri `src/model/` altında tanımlanır.
6. **Bileşen yapısı**: Özellik bazlı klasörleme — `src/components/{feature}/` (örn. `port/`, `network/`, `subnet/`, `ui/`). Sayfalar `src/pages/` altında, tek bir aracın tüm ekranını oluşturur.
7. **Stil**: Tailwind CSS kullanılır, Vuetify/Bootstrap gibi bir UI kütüphanesi yok.
8. **İkonlar**: `@lucide/vue` kullanılır.
9. **i18n yok** — yeni metinler doğrudan Türkçe olarak template/script içine yazılır, ayrı bir locale dosyası (tr.json/en.json) eklenmez.
10. **Paket yöneticisi**: `npm`.
11. Sadece belirtilen alanı düzenle, diğer sayfalardaki tip hatalarını veya kod yapısını değiştirme.

---

## 7. Yeni Bir Araç Eklerken (Backend + Frontend Şablonu)

### Backend — dörtlü yapı (Model → Service → Handler → ViewModel)
```go
// backend/common/model/{tool}.go
type {Tool}Input struct { /* alanlar */ }
type {Tool}Result struct { /* alanlar */ }
```
```go
// backend/common/service/{tool}.go
type I{Tool}Service interface {
    Do(ctx context.Context, input model.{Tool}Input) (model.{Tool}Result, error)
}
type {Tool}Service struct{ /* config alanları */ }
func New{Tool}Service(...) {Tool}Service { ... }
```
```go
// backend/api/viewmodel/{tool}.go
type {Tool}Request struct { /* json alanları */ }
func (r {Tool}Request) Validate() error { ... }
func (r {Tool}Request) ToServiceInput() model.{Tool}Input { ... }

type {Tool}Response struct { /* json alanları */ }
func New{Tool}Response(result model.{Tool}Result) {Tool}Response { ... }
```
```go
// backend/api/handlers/{tool}.go
type {Tool}Handler struct{ {tool}Service service.I{Tool}Service }
func New{Tool}Handler(s service.I{Tool}Service) {Tool}Handler { ... }
func (h {Tool}Handler) Do(c *fiber.Ctx) error { ... }
```
Ardından `backend/api/router/router.go`'ya servis/handler'ı wire edip route ekle.

### Frontend
1. `src/model/` içine istek/cevap tipleri ve gerekirse `tool.ts`'e `ToolKey` girdisi ekle.
2. `src/services/{tool}.ts` içine `fetch` tabanlı API çağrısı ekle.
3. `src/components/{tool}/` altına gerekli bileşenleri, `src/pages/{tool}.vue` içine sayfayı ekle.
4. Gerekirse `src/store/{tool}.ts` içine composable state ekle (Pinia değil, mevcut desen).
5. `App.vue` içindeki sekme listesine sayfayı dahil et.

---

## 8. Geliştirme Komutları

```bash
# Backend
cd backend && go run ./api/cmd
cd backend && go test ./...
cd backend && go build ./...

# Frontend
cd frontend && npm install
cd frontend && npm run dev        # http://localhost:5173
cd frontend && npm run build
cd frontend && npm run typecheck  # vue-tsc --noEmit

# Kök Makefile
make backend
make frontend
make build
make test
```

---

## 9. Test

- Backend: `go test ./...` — stdlib `testing`, table-driven, Türkçe case isimleri.
- Frontend: `npm run typecheck` (vue-tsc). Ayrıca UI değişikliklerinde tarayıcıda gerçek akışı elle test et.
