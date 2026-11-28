# Starlit Sync

[English](README.md) · **Türkçe**

Yumuşak pembe Starlit teması ve daha kolay senkronizasyon ayarları sunan bir [Syncthing fork'u](https://github.com/syncthing/syncthing). Dosyaların cihazların arasında aktarılır; bulut hesabı gerekmez.

Temel sürüm **Syncthing v2.1.7**. Starlit Sync ile standart Syncthing birbirine bağlanabilir.

![Starlit Sync çalışma alanı](docs/screenshots/starlit-sync.png)

## Neler değişti?

- Ana ekran, cihaz/klasör pencereleri, ayarlar, günlükler, uyarılar, sürüm geçmişi ve girişte aynı yumuşak pembe arayüz. Masaüstü menüsü sık kullanılan işlemleri erişilebilir tutar; dar ekranlarda üst menü korunur.
- Cihaz adı, hız profilleri, özel sınırlar ve yerel ağ sınırı için **Kolay ayarlar**.
- **Çift yönlü**, **yalnız gönder** ve **yalnız al** seçenekleri için açık açıklamalar; otomatik değişiklik algılama ve sürümleme aynı ekranda.
- Syncthing'in paylaşım, şifreleme, kimlik doğrulama ve gelişmiş ayarları kullanılabilir durumda.
- Yeni arayüz metinlerinin Türkçe çevirileri. Diğer Syncthing dilleri korunur; yeni metinlerde İngilizceye düşülür.
- Syncthing'den ayrı ayar klasörü ve fork'un üzerine yazmayı önleyen güncelleme davranışı.

![Kolay ayarlar](docs/screenshots/easy-settings.png)

<details>
<summary>Klasör, cihaz ve gelişmiş ayarlar</summary>

![Klasör ayarları](docs/screenshots/folder-settings.png)
![Cihaz ayarları](docs/screenshots/device-settings.png)
![Gelişmiş ayarlar](docs/screenshots/advanced-settings.png)

</details>

## Windows'ta başla

Son başarılı [Starlit Sync derlemesinden](https://github.com/hfatih/starlit-sync/actions/workflows/starlit-sync.yml) Windows paketini indir, tamamını çıkart ve **starlit-sync.exe** dosyasını çalıştır. Tarayıcı kendiliğinden açılır. Starlit'e ait ayar klasörünü açıkça seçen `Start-StarlitSync.ps1` dosyasını da kullanabilirsin.

Varsayılan arayüz adresi **http://127.0.0.1:8385**. İlk açılışta port doluysa boş bir port seçilir; gerçek adres logda görünür.

1. Diğer cihazda Starlit Sync veya standart Syncthing'i çalıştır.
2. **Uzak Cihaz Ekle** ile cihaz kimliğini ekle. Bağlantıyı diğer cihazda kabul et.
3. Bir klasör ekle, nasıl eşitleneceğini belirle ve **Paylaşma** sekmesinden cihazı seç.
4. Klasörü diğer cihazda kabul et ve o cihazdaki hedef klasörü belirle.

Aktarım için iki cihazın da açık ve bağlı olması gerekir. Yerel/genel keşif, NAT geçişi ve aktarma sunucusu desteği Syncthing'den gelir.

## Ayarlar nasıl çalışır?

| Klasör modu | Bu cihazdaki değişiklikler gönderilir | Diğer cihazlardaki değişiklikler burada uygulanır |
| --- | --- | --- |
| Çift yönlü | Evet | Evet |
| Yalnız gönder | Evet | Hayır |
| Yalnız al | Hayır | Evet |

Silme işlemleri de eşitlenebilir. Yalnız almak yedekleme değildir. Sürümleme, **uzaktaki** değişikliklerin değiştirdiği veya sildiği dosyaları saklar; yerel düzenlemeleri yedeklemez.

**Kolay ayarlar** üç hız profili sunar: Sınırsız `0 / 0`, Dengeli `2048 / 512 KiB/sn`, Düşük hız `512 / 128 KiB/sn` indirme/gönderme. Profil seçmek yalnız bu iki sınırı değiştirir. Kendi tam sayı sınırlarını da girebilirsin; `0` sınırsızdır, `1024 KiB/sn = 1 MiB/sn`. Bunlar toplam veri kotası değildir. Yerel ağdaki aktarım yalnız ilgili seçenek açıksa sınırlanır. Değişiklikler **Kaydet** ile uygulanır; kapatırken vazgeçebilirsin.

Saklama süresi için **Dosya Sürümlendirme**, tarama aralığı ve diğer seçenekler için **Gelişmiş** sekmesini kullan. Tema **Ayarlar → Arayüz** altında değiştirilebilir.

## Ayarlar ve mevcut kurulum

| Platform | Varsayılan ayar ve veri dizini |
| --- | --- |
| Windows | `%LOCALAPPDATA%/StarlitSync` |
| macOS | `~/Library/Application Support/StarlitSync` |
| Linux | `$XDG_STATE_HOME/starlit-sync` veya `~/.local/state/starlit-sync` |

Starlit kendi cihaz kimliğini, anahtarlarını ve veritabanını oluşturur. Mevcut Syncthing ayarları **otomatik alınmaz**. Açıkça verilen `--home`, `--config`, `--data` ve bunların ortam değişkenleri çalışmaya devam eder. PowerShell başlatıcısı Starlit'in kendi `--home` yolunu açıkça seçer.

Bilerek geçiş yapacaksan önce ayarlarını yedekle. Aynı cihaz kimliğini ve veritabanını kullanan iki işlemi birlikte çalıştırma.

## Kaynaktan derle

**Go 1.26.2+** gerekir. Arayüz gömülüdür; npm kurulumu veya ayrı frontend derlemesi yoktur.

Windows exe'sine Starlit ürün adı ve simgesinin eklenmesi için upstream'in kullandığı kaynak aracını bir kez kur. Go bin dizininin `PATH` içinde olduğundan emin ol:

```powershell
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.5.0
./Build-StarlitSync.ps1
./Start-StarlitSync.ps1
```

Linux/macOS:

```sh
go run build.go -no-upgrade -version v2.1.7-starlit.2 build syncthing
./starlit-sync serve
```

Upstream uyumluluğu için derleme hedefinin adı `syncthing` kalır; çıktı `starlit-sync` veya `starlit-sync.exe` olur. Derleme varsayılanı `noupgrade` kullanır. Syncthing'in binary güncelleyicisi bu fork'un üzerine yazamaz; yeni Starlit paketi kurarak veya yeniden derleyerek güncellenir.

## Doğrulama ve geliştirme

```sh
node --test script/starlit-controls.test.cjs
go generate ./lib/api/auto
go test -parallel 1 ./lib/config ./lib/locations ./lib/api ./lib/assets ./lib/build
```

GitHub Actions bu kontrolleri çalıştırır, Linux/Windows paketlerini üretir ve 41 kontrole sahip gömülü arayüz testini Linux üzerinde çalıştırır. On dokuz pencere ve ana form sekmeleri masaüstü/mobil boyutlarında; klavye, görünür pencere düğmeleri, tema değişimi ve giriş akışıyla birlikte sınanır. [Doğrulama notları](docs/VERIFICATION.md), gerçek arayüz testlerini ve resmi Syncthing uygulamasıyla yapılan uyumluluk sınamalarını açıklar.

İsteğe bağlı bütünleşme kontrolleri:

- `script/starlit-ui-check.cjs`: kurulu Playwright paketinin yolunu `PLAYWRIGHT_MODULE` ile, farklı konumdaysa Chrome yolunu `CHROME_PATH` ile belirt.
- `script/starlit-peer-check.cjs`: doğrulanmış resmi Syncthing uygulamasının yolunu `SYNCTHING_PEER_BINARY` ile belirt.

İkisi de geçici profiller oluşturur, yalnız loopback ağı kullanır ve raporları `qa-artifacts/` içine yazar. Üretim ayarlarını kullanmaz.

Ürün dalı **starlit**, upstream geçmişini koruyan dal **main**. Yeni kararlı Syncthing sürümlerini `starlit` dalına birleştirip paketlemeden önce kontrolleri çalıştır.

## Lisans ve kaynak

Bu fork ve Syncthing **Mozilla Public License 2.0** kapsamındadır. Özgün [LICENSE](LICENSE), [AUTHORS](AUTHORS) ve kaynak bildirimleri korunur. Starlit Sync bağımsız bir projedir; resmi Syncthing ürünü değildir. Protokol kimlikleri ve Go modül yolları upstream uyumluluğu için değiştirilmemiştir.

[Özgün README](README.upstream.md) · [Syncthing belgeleri](https://docs.syncthing.net/) · [Sorun bildir](https://github.com/hfatih/starlit-sync/issues)
