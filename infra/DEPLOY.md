# NetScope Production Deploy

Bu dosyalar tek sunucuda (aynı sunucuda door-control ve telegram-bist-bot da çalışıyor) Docker Compose ile production kurulumu için hazırlanmıştır.

## 1. Ortam Dosyası

```bash
cp infra/.env.production.example infra/.env.production
```

Sunucu adresi değişirse `infra/.env.production` içindeki `VITE_API_URL` değerini güncelle.

## 2. Servis Haritası

- Backend API: `http://92.5.156.0:8090/api`
- Backend health: `http://92.5.156.0:8090/api/health`
- Frontend: `http://92.5.156.0:8091`

Sunucuda zaten 3000/3001 (door-control API/WS) ve 8081/8082 (door-control frontend) kullanıldığı için NetScope 8090/8091 portlarını kullanır.

## 3. Çalıştırma

```bash
cd ~/net-scope
docker compose --env-file infra/.env.production -f infra/compose.prod.yml up -d --build
```

## 4. Notlar

- Backend container `network_mode: host` ile çalışır ve `NET_RAW`/`NET_ADMIN` capability'lerine sahiptir. Bunun nedeni network tarama (ARP), Wake-on-LAN broadcast ve paket yakalama/oluşturma (`gopacket`/`pcap`) özelliklerinin gerçek ağ arayüzüne erişim gerektirmesidir.
- Sunucu bir bulut VM olduğu için network tarama/WOL/paket yakalama özellikleri yalnızca sunucunun bağlı olduğu (sanal) ağı görür — kullanıcının kendi LAN'ını değil. Port kontrolü, SSL kontrolü, subnet hesaplama ve my-ip gibi araçlar bu kısıtlamadan etkilenmez.
- Frontend build-time'da `VITE_API_URL` ile derlenir (runtime'da değişmez); adres değişirse frontend image'ı yeniden build edilmelidir.
