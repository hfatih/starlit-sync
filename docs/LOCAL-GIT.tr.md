# Starlit Sync · Yerel Git

Test sunucusunda değişen satırları veya dosyaları seç, incele ve onayladığın değişiklikleri ayrı bir Syncthing paylaşımına aktar. Git geçmişi ve inceleme kayıtları Starlit cihazında kalır. Git için uzak sunucu, hesap veya ağ bağlantısı gerekmez.

![Yerel Git ekranında bir server.cfg satırının karşılaştırılması](screenshots/local-git.png)

## İlk kurulum

1. İncelemeyi yöneten bilgisayarda `git --version` çalışmalı. Git, uygulamanın `PATH` değişkeninden bulunur. Sonradan kurduysan Starlit’i yeniden başlat. Karşı cihazda yalnız Syncthing yeterli.
2. **Test** klasörünü test sunucusuyla eşitle. Canlı cihazı bu paylaşımın dışında tut.
3. Starlit’te ayrı bir klasörü **Yalnız gönder** yap. Canlı cihaz bu klasörü **Yalnız al** olarak kabul etsin. Hedefi canlıdaki doğrulanmış sürümle başlat. Boş bir klasörü çalışan sunucunun üzerine zorla eşitleme. İlk bağlantıda yedekli ve ayrı bir deneme dizini kullan.
4. Test, gönderim ve Starlit veri dizinleri iç içe olmamalı. Gönderim klasörünü başka bir programla değiştirme. Normal Syncthing davranışı gereği o klasöre elle yazılan dosyalar da eşitlenebilir. Paylaşımda başka cihazlar varsa onlara da gönderilir.
5. Karşı tarafta [dosya sürümlemeyi](https://docs.syncthing.net/users/versioning.html) etkinleştirmek, uzaktan gelen değişikliklerin yerini aldığı dosyaları ayrıca koruyabilir. Bu işlem bağımsız yedeklerin yerini tutmaz.

## Örnek aktarım

Testte `server.cfg` içinde yan yana beş ayar değişti. Bir de `bekle.lua` düzenlendi. Şimdilik yalnızca `port 3010` satırını `port 3020` olarak yayımlamak istiyorsun.

1. **Yerel Git** ekranında test ile gönderim klasörlerini seç. **Klasörleri karşılaştır** düğmesine bas. Büyük ağaçlar için `resources/cars` gibi bir alt klasör seçebilirsin.
2. **`server.cfg` adına tıkla.** Dosyanın yanındaki kutu dosyanın tamamını seçer. Açılan farkta solda mevcut, sağda testteki değer görünür. Yalnızca port satırının kutusunu işaretle. Sayaçta **1 / 5** görmelisin. **Seçilen değişiklikleri önizle** ile yalnız portun değiştiğini doğrula.
3. Gerekirse **Sorunlar** sekmesinde kayıt aç. Başlığı ve test sonucunu yaz, istersen sorunu bağla. **İnceleme isteği aç** işlemi mevcut gönderim dosyasını ve yalnızca seçtiğin satırların uygulandığı yeni hâlini yerel Git’e kaydeder. Henüz gönderim klasörüne yazmaz.
4. İsteği açık bırakabilir, yorum ekleyebilir, kapatıp yeniden açabilir veya onayını geri çekebilirsin. Sonraki oturumda aynı iki klasörü seçip **İncelemeler (PR)** sekmesine dön. Testi yapan kişi **Test ettim, onayla** ile onay verir. Bu adım elle verilir. Ayrı kullanıcı rolleri veya otomatik sunucu testi yoktur.
5. Alıcıları ve dosyaları kontrol et. Dosya silme varsa ayrıca onayla. Gönderim klasörü kimliğini yazıp **Seçilenleri canlıya gönder** düğmesine bas. Test dosyasına dokunulmaz. Yeniden karşılaştırdığında diğer dört ayar ve `bekle.lua` hâlâ bekler. Onaydan sonra seçilen dosyanın iki taraftan birinde herhangi bir satırı veya alıcı listesi değişirse yeniden inceleme gerekir.
6. **Aktarıldı** yerel gönderim klasörünün doğrulandığını gösterir. Karşı cihazın çevrimiçi olduğunu ve eşitlemenin tamamlandığını Starlit’in cihaz panelinden kontrol et. Syncthing dosyaları ayrı ayrı iletir. Sunucuyu yeniden başlatma veya çok dosyalı değişiklikleri tek anda etkinleştirme bu işlemin parçası değildir.

## Geri alma ve yarım kalan işlemler

- **Geri alma isteği aç**, önceki içerik için yeni bir PR oluşturur. Onay ve gönderim aynı şekilde yapılır. Test dosyasına dokunulmaz. Gönderim klasöründeki dosya sonradan değiştiyse geri alma durur.
- Starlit yazım sırasında gönderim klasörünü duraklatır, değişiklikleri dosya başına geçici dosyayla uygular, içerikleri yeniden doğrular ve eşitlemeyi sürdürür. Hata durumunda önceki içerikleri geri yüklemeyi dener.
- Kesinti sonrasında gönderim klasörünü duraklatılmış tut. Aynı klasör çiftini açıp yenile ve **Önceki dosyaları kurtar** seçeneğini kullan. Dışarıdan yapılmış farklı bir düzenleme varsa uygulama üzerine yazmaz. Böyle bir durumda iki sürümü elle karşılaştır.
- Git arşivi ve `reviews.json`, Starlit veri dizini altındaki `starlit-reviews/<klasör-çifti>/` içinde durur. Bu dizini eşitlemeye açma. Klasör kimliği veya kök yolu değişirse farklı bir arşiv seçilir. Silinen bir PR dosyasının eski içeriği Git geçmişinde kalabilir. Gizli anahtarları paylaşım dışında tut. İncelemeyi yöneten arayüze erişimi yetkili kişilerle sınırla.

## Kapsam

- Satır seçimi iki tarafta da en fazla 512 KiB olan UTF-8 metinlerde 10.000 değişikliğe kadar kullanılabilir. Diğer dosyalarda veya yalnızca BOM ya da LF/CRLF farkı varsa dosyanın tamamını seçebilirsin.
- Eklenen ve silinen satırları da seçebilirsin. Bir değişikliğin eski ve yeni değeri birlikte seçilir. Satır seçimi dosyanın söz dizimini doğrulamaz. Özellikle taşınan veya birbirine bağlı ayarlarda önizlemeyi kontrol et. Syncthing alıcıya seçimi uygulayan dosyayı eşitler.
- Karşılaştırma yerel diskteki normal dosyaları SHA-256 ile karşılaştırır. Canlı makinedeki paylaşılmamış dosyaları okuyamaz. Syncthing dışlamaları, dışlanan üst dizinler, geçici dosyalar, dahili kayıtlar ve Git dizinleri atlanır. Bağlantılar ve özel dosyalar aktarılmaz.
- Bir taramada iki taraf toplam 16 GiB ve 200.000 dizin girdisi sınırı uygulanır. Tek PR için iki sürümün toplamı en fazla 64 MiB ve 256 dosyadır. 512 KiB’tan büyük, ikili veya UTF-8 olmayan dosyalarda boyut ve içerik özeti görünür. Yeniden adlandırma, silme ve ekleme olarak görünür. Boş dizinler ve yalnız izin değişiklikleri izlenmez.
- Arşiv yalnız incelenen dosyaları kapsar. Starlit klasörlerine `.git` yazılmaz. Aktif kayıtlar ve geri alma için arşiv ile inceleme dosyasını birlikte koru. Dosya sahibi, ACL ve diğer özel dosya özniteliklerinin birebir geri yüklenmesi desteklenmez.
