# Starlit Sync

[English](README.md) · **Türkçe**

Yumuşak pembe Starlit teması ve daha kolay senkronizasyon ayarları sunan bir [Syncthing fork'u](https://github.com/syncthing/syncthing). Dosyaların cihazların arasında aktarılır; bulut hesabı gerekmez.

Temel sürüm [Syncthing v2.2.0](https://github.com/syncthing/syncthing/releases/tag/v2.2.0). Starlit Sync ile standart Syncthing birbirine bağlanabilir.

**[v2.2.0-starlit.13 · Windows için indir](https://github.com/hfatih/starlit-sync/releases/tag/v2.2.0-starlit.13)** · İsteğe bağlı eksiksiz sürüm alıcısı, eksik dosyaları yeniden ister. Sunucuyu eşitleme klasöründen ayrı tutar ve ancak listenin tamamını doğruladığında bir sonraki açılış için yeni sürümü seçer. [İki cihazı ayarlama](docs/LOCAL-GIT.tr.md#eksiksiz-sürüm-alıcısı) · [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.12 · Teslimat ve kesilen indirmeler** Alıcı yarım dosyadaki doğrulanmış blokları kullanır. Yayımlanan PR üzerinden her alıcının son bildirdiği dosyaları kontrol edebilirsin. [Teslimat kılavuzu](docs/LOCAL-GIT.tr.md#teslimatı-kontrol-et) · [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.11 · Kesinti kurtarması** Gönderimde ve geri almada ilerleme dosya bazında kaydedilir. Bağlantı koparsa arayüz yazma işlemini tekrarlamadan yerel durumu sorgular. [Kurtarma kılavuzu](docs/LOCAL-GIT.tr.md#geri-alma-ve-yarım-kalan-işlemler) · [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.10 · Eşitleme çakışmaları ve kurtarma** Git’ten geri yüklemeyi Syncthing’in klasör işlemleriyle sıraya koyar. Seçilen dosyalardaki çakışma kopyalarını denetler ve yarım kalmış gönderimlerle örtüşen paylaşımları korur. [Kurtarma kılavuzu](docs/LOCAL-GIT.tr.md) · [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.9 · PR onayı, gönderim ve geri alma** onay öncesinde dosyaları ve alıcıları doğrular. Eski ekranlardan gelen kararları reddeder ve geri alırken sonraki gönderimleri korur. [Yerel Git ve API değişiklikleri](docs/LOCAL-GIT.tr.md) · [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.8 · Satır seçimi ve Git’ten geri yükleme** satırları karşılaştırılan dosyalara bağlar. Önizlemede seçimin oluşturduğu dosyanın boyutunu ve SHA-256 değerini gösterir. Geri yükleme öncesi ve sonrasında Git’teki içeriği doğrular. [Kullanım ve sınırlar](docs/LOCAL-GIT.tr.md) · [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.7 · Yedekler ve kesintiye uğrayan gönderimler** başarısız yedekleri yeniden dener ve atlanan bildirimleri kontrol eder. Starlit yarım kalan bir gönderim bulursa yeniden başlatıldığında da hedefi kurtarma bitene kadar duraklatılmış tutar. [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.6 · Git ve eşitleme düzeltmeleri** PR dosyalarını Git’ten toplu okur, kurtarmadan önce tüm gönderimi kontrol eder ve geri yüklenen dosya için Syncthing taraması ister. Klasör ayarlarında dışlama kurallarının başka bir pencerede değişip değişmediğini kontrol eder. [Doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.5 · Yedekleme ve inceleme düzeltmeleri** küçük değişikliklerde Git sorgularını daraltır ve uzun yedekler sırasında gelen bildirimleri toplar. İnceleme ekranı PR’deki tüm dosyaları gösterir ve görünmeyen seçimleri bildirir. Satır seçici `.cfg` ayarlarını adlarına göre eşleştirir. [Derleme ve doğrulama kapsamı](docs/VERIFICATION.md)

**v2.2.0-starlit.4 · Otomatik Git yedekleri** test klasöründe PR açmadan değişiklikleri saklar. **Yerel Git → Test klasörü → Git yedekleri → Aç ve ilk yedeği al** yolunu izle. Geçmişten tek dosyayı veya seçtiğin satırları teste geri getirebilirsin. Windows’ta `K:\FivemYedek` erişilebilir olmalı. [Kapsam ve geri yükleme](docs/LOCAL-GIT.tr.md) · [Yedek ekranı](docs/screenshots/git-backups.png)

**v2.2.0-starlit.3 · Satır seçimi** ile `server.cfg` içinde değişen beş ayardan yalnızca birini gönderebilirsin. Dosya adına tıkla, istediğin satırı işaretle ve önizle. Diğer dört değişiklik testte kalır.

**v2.2.0-starlit.2 · Yerel Git** ile test klasörünü ayrı bir «Yalnız gönder» klasörüyle karşılaştır. Sorunlar, yorumlar ve Git geçmişi bu bilgisayarda kalır. Onay ve gönderim ayrı adımlardır. Alıcı cihazda standart Syncthing yeterlidir. İnceleme cihazında Git komutunun kurulu olması gerekir.

[Kurulum, kullanım ve geri alma](docs/LOCAL-GIT.tr.md) · [Örnek ekran](docs/screenshots/local-git.png)

**v2.2.0-starlit.1** ayrıca Syncthing'in Türkçe dosya adları, göreli yollar, dahili dosyalar ve Windows dosya sahipliği için yaptığı dört düzeltmeyi içerir. Dosya seçici, eşitlemenin geçici dosyalarını ve dahili kayıtlarını gizler. Dışlamalar kaydedilemezse seçimlerin korunur ve klasör ayarları yeniden denemeni bekler. Saklama süresi belirtilmemiş eski sürümleme ayarlarını da düzenleyebilirsin.

![Starlit Sync çalışma alanı](docs/screenshots/starlit-sync.png)

## Neler değişti?

- Yeni pembe yıldız logosu, uygulama simgesi, ince çizgi ikonlar ve AI Usage Hub ile aynı ailede yıldızlı arka plan.
- Alt klasörlerde gezinip dosya/klasörleri işaretleyerek dışlayabildiğin **Dosyalar** görünümü.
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

[Sürümler](https://github.com/hfatih/starlit-sync/releases/latest) sayfasından Windows ZIP paketini indir, tamamını çıkart ve **starlit-sync.exe** dosyasını çalıştır. Tarayıcı kendiliğinden açılır. Starlit'e ait ayar klasörünü açıkça seçen `Start-StarlitSync.ps1` dosyasını da kullanabilirsin.

Windows'ta ayrı kullanıcı kurulumu için **Install-StarlitSync.cmd** dosyasına çift tıkla (veya `Install-StarlitSync.ps1` çalıştır). Uygulama `%LOCALAPPDATA%/Programs/Starlit Sync` içine kopyalanır; Başlat menüsüne ayrı **Starlit Sync** kısayolu eklenir. Kendiliğinden başlamaz ve hizmet kurmaz; mevcut Syncthing kurulumunu değiştirmez. Taşınabilir exe ile de kullanılabilir.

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

## Dosya ve alt klasör seçimi

Klasör kartındaki **Dosyalar** düğmesini (veya **Düzenle → Dosyalar**) aç. **Bu bilgisayarda**, seçili eşitleme klasörünün içini listeler; daha önce dışladığın dosyalar da yeniden seçebilmen için görünür. Alt klasör adına tıklayıp içine gir, üstteki konum düğmelerinden geri dön. Dosya veya klasörün yanındaki **Eşitleme dışı** kutusunu işaretle. Klasörü dışlamak bütün içeriğini kapsar. **Kaydet** seçimleri uygular; **Kapat/İptal** vazgeçer. Bu seçim adımı diskteki dosyaları silmez.

**Paylaşılan dosya listesi**, diğer cihazların bildirdikleri dahil bu paylaşımda bilinen dosyaları gösterir. Karşı bilgisayarın paylaşılmayan disklerini canlı gezmez; içerik indirmez veya önizlemez. Tarama sonrası gerekirse yenile. İki görünümde de en fazla 1.000 öğe gösterilir; daha büyük dizinler veya özel dosya adları için gelişmiş kuralları kullan.

Mevcut **Yoksayma Kalıpları** sırasıyla korunur. Görsel seçimler işaretli bir blokta tam yol olarak tutulur; seçimi kaldırmak alttaki gelişmiş kuralı değiştirmez. Örneğin mevcut `*.tmp` kuralı, görsel seçimi kaldırsan da geçerlidir. Seçimler yalnızca bu cihazı etkiler. Oluşturulan bloğu elle joker kurallarına dönüştürdüysen bakımını **Yoksayma Kalıpları** sekmesinden yap.

**Yalnız al**, eşitlemenin yönüdür; dosyayı işletim sisteminde salt okunur yapmaz. Yerel düzenlemeler burada kalır. İşletim sistemi düzeyinde salt okunur davranış için dosya izinlerini kullan.

![Dosya seçimi](docs/screenshots/files.png)

## Ayarlar ve mevcut kurulum

| Platform | Varsayılan ayar ve veri dizini |
| --- | --- |
| Windows | `%LOCALAPPDATA%/StarlitSync` |
| macOS | `~/Library/Application Support/StarlitSync` |
| Linux | `$XDG_STATE_HOME/starlit-sync` veya `~/.local/state/starlit-sync` |

Yeni Starlit profilleri ayrı ağ varsayılanları kullanır:

| Amaç | Syncthing | Starlit Sync |
| --- | --- | --- |
| Web arayüzü | 8384 | 8385 |
| TCP/QUIC aktarımı | 22000 | 22001 |
| Yerel ağ keşfi | 21027 | 21028 |

IPv6 keşif grubu da ayrıdır. Starlit cihazları birbirini yerel ağda bulur. Standart Syncthing'e bağlanırken genel keşfi veya açık adresi kullan; örneğin `tcp://192.168.1.20:22000`. Starlit cihazının varsayılan aktarım portu `22001` olur. Mevcut profillerin açıkça yazılmış keşif/bağlantı ayarları korunur. Eski Starlit profilinden yükseltiyorsan, Syncthing ile aynı kalan portları Gelişmiş bölümünden ayır. Yeni kurulum eski profili kendiliğinden almaz.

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
go run build.go -no-upgrade -version v2.2.0-starlit.13 build syncthing
./starlit-sync serve
```

Upstream uyumluluğu için derleme hedefinin adı `syncthing` kalır; çıktı `starlit-sync` veya `starlit-sync.exe` olur. Derleme varsayılanı `noupgrade` kullanır. Syncthing'in binary güncelleyicisi bu fork'un üzerine yazamaz; yeni Starlit paketi kurarak veya yeniden derleyerek güncellenir.

## Doğrulama ve geliştirme

```sh
node --test script/starlit-controls.test.cjs script/starlit-files.test.cjs
go test build.go build_starlit_test.go
go test ./lib/starlitgit
go generate ./lib/api/auto
go test -parallel 1 ./lib/config ./lib/locations ./lib/api ./lib/assets ./lib/build
go test -parallel 1 -run '^(TestIgnores|TestEmptyIgnores|TestUnicodeLowercaseNormalized|TestIsInternal|TestRelUnrootedCheckedWindows|TestUnrootedCheckedSibling|TestLchown)$' ./lib/model ./lib/fs
```

GitHub Actions bu kontrolleri çalıştırır, Linux/Windows paketlerini üretir ve 54 kontrole sahip gömülü arayüz testini Linux üzerinde çalıştırır. On dokuz pencere ve ana form sekmeleri masaüstü/mobil boyutlarında; klavye, görünür pencere düğmeleri, tema değişimi ve giriş akışıyla birlikte sınanır. [Doğrulama notları](docs/VERIFICATION.md), gerçek arayüz testlerini ve resmi Syncthing uygulamasıyla yapılan uyumluluk sınamalarını açıklar.

İsteğe bağlı bütünleşme kontrolleri:

- `script/starlit-ui-check.cjs`: kurulu Playwright paketinin yolunu `PLAYWRIGHT_MODULE` ile, farklı konumdaysa Chrome yolunu `CHROME_PATH` ile belirt.
- `script/starlit-peer-check.cjs`: doğrulanmış resmi Syncthing uygulamasının yolunu `SYNCTHING_PEER_BINARY` ile belirt.

- `script/starlit-coexist-check.cjs`: ayrı varsayılan ayarları ve eşzamanlı Syncthing/Starlit dinleyicilerini denetler. Aynı doğrulanmış resmi uygulamayı kullanır.

Üçü de geçici profiller oluşturur, yalnız loopback ağı kullanır ve raporları `qa-artifacts/` içine yazar. Üretim ayarlarını kullanmaz.

Ürün dalı **starlit**, upstream geçmişini koruyan dal **main**. Yeni kararlı Syncthing sürümlerini `starlit` dalına birleştirip paketlemeden önce kontrolleri çalıştır.

## Lisans ve kaynak

Bu fork ve Syncthing **Mozilla Public License 2.0** kapsamındadır. Özgün [LICENSE](LICENSE), [AUTHORS](AUTHORS) ve kaynak bildirimleri korunur. Starlit Sync bağımsız bir projedir; resmi Syncthing ürünü değildir. Protokol kimlikleri ve Go modül yolları upstream uyumluluğu için değiştirilmemiştir.

[Özgün README](README.upstream.md) · [Syncthing belgeleri](https://docs.syncthing.net/) · [Sorun bildir](https://github.com/hfatih/starlit-sync/issues)
