# Starlit Sync

Syncthing tabanlı, yumuşak pembe Starlit temalı dosya eşitleme uygulaması. Bulut hesabı gerekmez; dosyalar cihazların arasında eşitlenir. Gerçek [Syncthing fork'u](https://github.com/syncthing/syncthing), taban sürüm **v2.1.7**.

![Starlit Sync arayüzü](docs/screenshots/starlit-sync.png)

## Daha kolay kullanım

- Ana ekrandan klasör ekle, cihaz bağla, cihaz kimliğini göster ve ayarlara ulaş.
- **Kolay ayarlar**: cihaz adı, Sınırsız / Dengeli / Düşük hız profilleri, özel hız sınırları ve yerel ağ sınırı. Hazır profiller yalnız indirme ve gönderme hızını değiştirir. Veri kotası uygulamaz.
- **Klasör > Genel**: Çift yönlü / Buradan yalnız gönder / Buraya yalnız al. Otomatik algılama ve önceki sürümleri saklama aynı ekranda. Paylaşım, sürüm saklama süresi ve tüm gelişmiş Syncthing seçenekleri korunur.
- Türkçe ve Syncthing'in diğer arayüz dilleri. Yeni metinlerin Türkçe çevirileri dahildir; diğer diller İngilizce metne düşer.
- Açık/koyu sistem ayarından bağımsız **Starlit · Yumuşak Pembe** teması. Diğer temalar Ayarlar > GUI altında seçilebilir.

## Windows'ta başlat

Portable paketin tamamını bir klasöre çıkart ve `Start-StarlitSync.ps1` dosyasını PowerShell ile çalıştır. Arayüz varsayılan olarak **http://127.0.0.1:8385** adresindedir. İlk açılışta bu port doluysa boş port seçilir; gerçek adres logda görünür.

Starlit Sync varsayılan olarak `%LOCALAPPDATA%/StarlitSync` altında kendi kimlik ve ayarlarını oluşturur. macOS: `~/Library/Application Support/StarlitSync`; Linux: `$XDG_STATE_HOME/starlit-sync` veya `~/.local/state/starlit-sync`. Mevcut Syncthing ayarları otomatik alınmaz. Anahtarlar, veritabanı ve kimlik ayrıdır. Başlatıcı, başka uygulamaların `STHOMEDIR` değerini de kullanmaz. Doğrudan binary çağırırken verdiğin `--home` / `STHOMEDIR` yolları önceliklidir.

Diğer cihazda Starlit Sync **veya standart Syncthing** kullanabilirsin. Cihaz kimliğini ekle, karşı tarafta isteği kabul et; ardından klasörü paylaş ve iki tarafta kabul et. Syncthing keşif/aktarma altyapısı ve protokolü korunur.

Silme işlemleri de eşitlenebilir. Yalnız alma bir yedek değildir. Sürümleme yalnız uzaktaki değişikliklerin değiştirdiği veya sildiği dosyaları saklar; yerel düzenlemelerin için ayrı yedek kullan. Mevcut üretim ayarlarını taşımadan önce yedekle ve aynı kimliği iki programda birlikte çalıştırma.

## Kaynaktan derle

Go **1.26.2 veya üzeri** gerekir. Windows ürün adı/simgesi için önce `go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.5.0` çalıştır ve Go bin dizinini PATH’e ekle. Arayüz için Node/npm kurulumu veya frontend build işlemi gerekmez.

```powershell
./Build-StarlitSync.ps1
./Start-StarlitSync.ps1
```

Linux/macOS:

```sh
go run build.go -no-upgrade -version v2.1.7-starlit.1 build syncthing
./starlit-sync serve
```

`syncthing` build hedefinin adı upstream uyumluluğu için korunur; çıktı `starlit-sync` / `starlit-sync.exe` olur. Resmi build varsayılanı `noupgrade` kullanır. Syncthing'in otomatik binary güncelleyicisi fork'un üzerine yazamaz. Güncellemeler bu fork'tan yeniden derlenerek veya doğrulanmış yeni paket alınarak yapılır.

## Kontroller

```sh
node --test script/starlit-controls.test.cjs
go generate ./lib/api/auto
go test -parallel 1 ./lib/config ./lib/locations ./lib/api ./lib/assets ./lib/build
go run build.go -no-upgrade -version v2.1.7-starlit.1 build syncthing
```

GitHub Actions Linux ve Windows'ta bu kontrolleri çalıştırıp portable binary artefaktı üretir. `starlit` bu fork'un ürün dalıdır; `main` upstream geçmişini korur. Güncellemelerde önce yeni kararlı Syncthing sürümünü bu dala birleştirip test et.

## Lisans ve kaynak

Syncthing ve bu fork **Mozilla Public License 2.0** kapsamındadır. [LICENSE](LICENSE) ve [AUTHORS](AUTHORS) korunur. Syncthing ile bağlantılı resmi ürün değildir. Protokol ve Go modül yolları upstream uyumluluğu için değiştirilmemiştir. [Özgün README](README.upstream.md) · [Syncthing belgeleri](https://docs.syncthing.net/).

İsteğe bağlı gerçek arayüz ve uyumluluk kontrolleri: `script/starlit-ui-check.cjs` için kurulu Playwright paketini `PLAYWRIGHT_MODULE` ile, Chrome yolunu gerekirse `CHROME_PATH` ile belirt. `script/starlit-peer-check.cjs` için doğrulanmış resmi Syncthing binary yolunu `SYNCTHING_PEER_BINARY` ile belirt. Her ikisi yeni geçici profiller ve yalnız loopback ağı kullanır. Yerel test raporları `qa-artifacts/` içine yazılır.
