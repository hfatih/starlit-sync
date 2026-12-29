# Starlit Sync · Yerel Git

Test sunucusunda değişen satırları veya dosyaları seç, incele ve onayladığın değişiklikleri ayrı bir Syncthing paylaşımına aktar. Git geçmişi ve inceleme kayıtları Starlit cihazında kalır. Git için uzak sunucu, hesap veya ağ bağlantısı gerekmez.

![Yerel Git ekranında bir server.cfg satırının karşılaştırılması](screenshots/local-git.png)

## Eksiksiz sürüm alıcısı

**Sunucuyu doğrudan eşitleme klasöründen çalıştırma.** Normal eşitlemede dosyalar tek tek gelir. Bu koruma için iki uçta da Starlit .13 veya üstü ve sunucuda ayrı bir başlatma düzeni gerekir. Sistem bir sonraki başlatmada kullanılacak sürümü seçer. Çalışan sunucuyu durdurmaz veya yeniden başlatmaz.

1. Göndericide ayrı ve başlangıçta boş bir **Yalnız Gönder** klasörü oluştur. İlk sürümde gerekli bütün dosyaları yerel PR’larla onaylayıp aktar. Birden fazla PR kullanabilirsin. Sonraki sürümlerde tek satır gönderebilirsin. Seçmediğin değişiklikler testte kalır. Git geçmişine hiç girmemiş dosyaları elle ekleme.
2. Alıcıda klasörü **Yalnız Al** olarak yalnız güvenilir göndericiyle paylaş. Silmeleri kabul et. **Yerel Git** ekranında üstteki iki seçimi boş bırak. **Eksiksiz sürüm alıcısı** bölümünde klasörü seç, gönderici kimliğini doğrula, klasör kimliğini yaz ve **Alıcıyı aç**. Her profilde bir alıcı kullanılabilir.
3. Göndericide son aktarılmış PR’ı aç. **Tam sürüm listesini gönder** altında hazırlama klasörünün kimliğini yaz ve gönder. Starlit, yayımlanan Git ağacına karşı tüm dosyaları kontrol edip ayrılmış `starlit-release.v1.json` dosyasını oluşturur. Yalnız PR aktarmak bu adımı tetiklemez. Geri almak için geri alma PR’ını onaylayıp aktar ve yeni liste gönder.
4. Alıcıda **Yenile** ile durumu gör. Bağlantı gelince alıcı listeyi göndericinin diziniyle karşılaştırır. Eksik dosyaları 15 saniye aralıkla en fazla 256 yol halinde yeniden ister. Yerel değişiklik varsa üzerine yazmaya zorlamaz. Boyut veya SHA-256 uyuşmazlığı, ek dosya, bağlantı ya da disk hatasında seçim değişmez. Önceki sürüm yoksa başlatıcı durur. Bir sonraki sürümü hazırlamadan önce gerekli tüm alıcılardaki seçili Git kaydını kontrol et.
5. **Başlatmaya hazır** durumunda alıcının gösterdiği `ReleaseRoot` değerini kullan. Başlatıcı güvenilir, ayrıca kurulmuş sunucu programını seçili sürümün klasöründe çalıştırır. Aşağıdaki yollar örnektir.

```powershell
.\Start-StarlitRelease.ps1 -ReleaseRoot 'D:\Starlit\starlit-live\<anahtar>' -Executable 'D:\Server\FXServer.exe' -ServerArguments @('+exec','server.cfg')
```

Alıcı, Starlit veri dizinindeki `starlit-live/<anahtar>/v-<özet>/files` içeriğini doğrulayıp `current.json` dosyasını tek adımda değiştirir. Başlatıcı açılışta listeyi ve bütün dosyaları yeniden doğrular. Günlükleri, veritabanını ve önbelleği sürüm ağacının dışında tut. Önceki sürümler kendiliğinden silinmez. Disk alanını izle. Sabit bağlantı destekli yerel disk, en çok 100.000 dosya, dosya başına 64 MiB, toplam 16 GiB ve en çok 32 MiB liste desteklenir. İçerik kontrolü yapılandırmanın oyun içinde doğru çalışacağını garanti etmez.

## PR açmadan otomatik Git yedekleri

Starlit, Git’ten okuyacağı dosyanın boyutunu belleğe almadan önce kontrol eder. Mevcut dosyanın Git kopyasını doğruladıktan sonra geri yükler. Yazma tamamlandıktan sonra tarayıcı kapansa bile yeni yedeği oluşturmak ve doğrulamak için 90 saniyeye kadar çalışabilir. Bağlantı koparsa aynı işlemi tekrarlamadan önce test dosyasını kontrol et ve geçmişi yenile.

Etkin bir yedekleme başarısız olduğunda Starlit bekleme süresini 5 saniyeden başlayarak her hatada iki katına çıkarır. Üst sınır 60 saniyedir. Sıradaki taramada klasörün tamamını kontrol eder. Disk yeniden bağlandığında dosyayı tekrar düzenlemen gerekmez. Yedek ekranını yenileyerek son başarılı kontrolü ve planlanan yeniden deneme saatini görebilirsin. Kesinti sırasında aynı dosyanın üzerine yazılan ara sürümler geri getirilemez.

1. Yedekleme bilgisayarında `git --version` çalışmalı. Windows’ta `K:\FivemYedek` erişilebilir ve yazılabilir olmalı. Starlit başka bir sürücüye geçmez. Arşiv yolu **Yedek konumu** altında görünür.
2. **Yerel Git** ekranında yalnızca **Test klasörü** seç. **Git yedekleri → Aç ve ilk yedeği al** ile ilk kaydı oluştur. Canlı klasörü seçmen veya PR açman gerekmez. Yeni bir klasör için ayrıca etkinleştir. Otomatik yedekleme çift yönlü ve yalnız al türündeki yerel test klasörlerinde çalışır.
3. İlk kaydı gördükten sonra tarayıcıyı kapatabilirsin. Starlit çalışırken Syncthing'in yerel veya uzak değişiklik bildirimlerini iki saniyelik aralıklarla toplar. Başlangıçta ve beş dakikada bir tam tarama yapar. Birbirini hızla izleyen kayıtlar tek sürümde birleşebilir. Önemli bir düzenlemeden önce **Şimdi yedekle** düğmesini kullan. İçerik aynıysa yeni kayıt eklenmez. Geçmişi yenilemek için üstteki yenileme düğmesine bas.
4. Tarih ve saate göre bir yedek seç, dosya adını ara ve üzerine tıkla. **Dosya geçmişi** yalnızca o dosyanın kaydedilmiş sürümlerini listeler. Silinmiş bir dosya için silmeden önceki yedeği aç. **Daha eski sürümler** ile 50’şer kayıt geriye gidebilirsin.
5. Sol tarafta testteki mevcut dosyayı, sağda eski sürümü görürsün. Örneğin beş ayar arasından yalnızca port satırını işaretle, **Seçilen değişiklikleri önizle** ile farkı kontrol et. Tamamı için **Dosyanın tamamını geri yükle** kutusunu kullan. Test klasörünün kimliğini yaz ve geri yüklemeyi onayla.

![Tek bir ayarı test klasörüne geri yükleme](screenshots/git-backups.png)

Geri yüklemeden önce Starlit mevcut dosyayı Git’e kaydeder ve doğrular. Önizlemeden sonra dosya değiştiyse işlem durur. Geri yüklenen içerik de kayda girer. Eski sürümler otomatik silinmez. **Otomatik yedeklemeyi durdur** geçmişi korur. Diskteki boş alanı kontrol et.

**Hedef yalnızca seçilen test klasörüdür.** Çift yönlü paylaşımda geri yüklenen içerik test cihazlarına eşitlenir. Yalnız al modunda düzenleme yerelde kalır. Canlı cihazı test paylaşımına ekleme. Canlıya göndermek için aşağıdaki inceleme sürecini kullan.

- Gizli bilgiler Git geçmişinde kalabilir. Yedek konumunu eşitleme dışında ve erişimi kısıtlı tut. Windows arşivi `K:\FivemYedek\StarlitSync\<anahtar>\history.git`, diğer sistemlerde Starlit veri dizini altındaki `StarlitSync/<anahtar>/history.git` yolundadır. Anahtar profili, klasör kimliğini ve gerçek kök yolunu kapsar. Bunlar değişirse eski arşiv otomatik bağlanmaz.
- Windows’ta mevcut bir `C:\FivemRP` dosyasını bu ekrandan geri yüklemeden önce ayrıca `K:\FivemYedek` altında yeni, zaman damgalı bir dizinde doğrulanmış kopya alınır. Kopya doğrulanamazsa yazma durur.
- Arşiv başına 100.000 normal dosya, dosya başına 64 MiB sınırı vardır. Büyük dosyalar ve bağlantılar atlanır. Syncthing dışlamaları, geçici ve dahili dosyalar, Git dizinleri ve boş dizinler kaydedilmez. Dosya izinleri ve sahiplik geçmişe dahil değildir. Satır seçimi en fazla 512 KiB UTF-8 metin ve 10.000 değişiklikle sınırlıdır. Git geçmişi aynı diskin kaybına karşı tek başına koruma sağlamaz.

## Canlıya gönderim için ilk kurulum

1. İncelemeyi yöneten bilgisayarda `git --version` çalışmalı. Git, uygulamanın `PATH` değişkeninden bulunur. Sonradan kurduysan Starlit’i yeniden başlat. Karşı cihazda yalnız Syncthing yeterli.
2. **Test** klasörünü test sunucusuyla eşitle. Canlı cihazı bu paylaşımın dışında tut.
3. Starlit’te ayrı bir klasörü **Yalnız gönder** yap. Canlı cihaz bu klasörü **Yalnız al** olarak kabul etsin. Hedefi canlıdaki doğrulanmış sürümle başlat. Boş bir klasörü çalışan sunucunun üzerine zorla eşitleme. İlk bağlantıda yedekli ve ayrı bir deneme dizini kullan.
4. Test, gönderim ve Starlit veri dizinleri iç içe olmamalı. Gönderim klasörünü başka bir programla değiştirme. Normal Syncthing davranışı gereği o klasöre elle yazılan dosyalar da eşitlenebilir. Paylaşımda başka cihazlar varsa onlara da gönderilir.
5. Karşı tarafta [dosya sürümlemeyi](https://docs.syncthing.net/users/versioning.html) etkinleştirmek, uzaktan gelen değişikliklerin yerini aldığı dosyaları ayrıca koruyabilir. Bu işlem bağımsız yedeklerin yerini tutmaz.

## Örnek aktarım

**Seçilen değişiklikleri önizle** ile oluşacak dosyanın boyutunu, SHA-256 değerini ve varsa satır farkını görürsün. **Tam fark** kaynak dosyanın tümünü gösterir. Testte silinmiş bir dosyanın tüm satırlarını kaldırırsan gönderim kopyası da silinir. Bunun için ayrıca silme onayı gerekir. Satır seçimi dosya yoluna, iki sürümün içeriğine ve geri yüklemede seçilen Git kaydına bağlıdır. Güncellemeden sonra açık karşılaştırmayı yenile. Önceden açılmış PR’lerin kayıtlı içeriği korunur.

Yeri değişen `set locale` veya `sv_maxclients` gibi bir ayar iki dosyadakinden de fazla tekrarlanacaksa eski satırın silinmesini ve yenisinin eklenmesini birlikte seç. Farklı izinleri veya kaynakları etkileyen komutlar ayrı satırlarda görünebilir. Starlit sunucunun ayarları nasıl yorumlayacağını denetlemez. Tek başına CR karakteri içeren metinlerde yalnızca dosyanın tamamını seçebilirsin.

Starlit, eksik bir dosyayı oluştururken başka bir programın aynı anda oluşturduğu dosyanın üzerine yazmamak için geçici dosyaya sabit bağlantı kurar. Dosya sistemi veya izinler sabit bağlantıya izin vermiyorsa oluşturma ve silme işlemi durur. Bu sınır kurtarmada da geçerlidir. Mevcut dosyalarda son kontrol ile değiştirme veya silme arasında kısa bir süre kalır. Gönderim sırasında hedefe başka bir programla yazma.

Bir `.cfg` değişiklik bloğunda Starlit önce ayar adlarını karşılaştırır. Eşleşmeyen, tekrarlanan veya sırası değişen satırlar ayrı ekleme ve silme olarak görünebilir. Bir ayarın adını değiştirirken eski satırın silinmesini ve yenisinin eklenmesini birlikte seç. Arama, seçimlerini kaldırmaz. Görünmeyen seçimler için **Tüm seçimleri göster** bölümünü aç. PR açıldığında tüm dosyalar filtre uygulanmadan gösterilir.

Gönderim, kesintiye uğramış gönderimi kurtarma ve test klasörüne geri yükleme işlemlerinden aynı anda yalnızca biri çalışır. İşlem sürerken klasör ayarları değişirse dosyaları yeniden karşılaştır.

Test klasörüne geri yüklemeden önce eşitlemenin bitmesini bekle. Starlit geri yüklenen dosya için Syncthing taraması ister. Dosya geri yüklendiği hâlde tarama başarısız olursa test klasörünü yeniden tara. Geri yükleme işlemini tekrarlaman gerekmez.

Dışlama kuralları başka bir yerde değiştiyse kendi düzenlemelerini kopyala, klasör ayarlarını yeniden aç ve son kurallarla birleştir. Yedek hazırlanırken dışlamalar değiştiyse kuralları kontrol edip **Şimdi yedekle** düğmesine bas.

Testte `server.cfg` içinde yan yana beş ayar değişti. Bir de `bekle.lua` düzenlendi. Şimdilik yalnızca `port 3010` satırını `port 3020` olarak yayımlamak istiyorsun.

1. **Yerel Git** ekranında test ile gönderim klasörlerini seç. **Klasörleri karşılaştır** düğmesine bas. Büyük ağaçlar için `resources/cars` gibi bir alt klasör seçebilirsin.
2. **`server.cfg` adına tıkla.** Dosyanın yanındaki kutu dosyanın tamamını seçer. Açılan farkta solda mevcut, sağda testteki değer görünür. Yalnızca port satırının kutusunu işaretle. Sayaçta **1 / 5** görmelisin. **Seçilen değişiklikleri önizle** ile yalnız portun değiştiğini doğrula.
3. Gerekirse **Sorunlar** sekmesinde kayıt aç. Başlığı ve test sonucunu yaz, istersen sorunu bağla. **İnceleme isteği aç** işlemi mevcut gönderim dosyasını ve yalnızca seçtiğin satırların uygulandığı yeni hâlini yerel Git’e kaydeder. Henüz gönderim klasörüne yazmaz.
4. İsteği açık bırakabilir, yorum ekleyebilir, kapatıp yeniden açabilir veya onayını geri çekebilirsin. Sonraki oturumda aynı iki klasörü seçip **İncelemeler (PR)** sekmesine dön. Testi yapan kişi **Test ettim, onayla** ile onay verir. Bu adım elle verilir. Ayrı kullanıcı rolleri veya otomatik sunucu testi yoktur.
5. Alıcıları ve dosyaları kontrol et. Dosya silme varsa ayrıca onayla. Gönderim klasörü kimliğini yazıp **Seçilenleri canlıya gönder** düğmesine bas. Test dosyasına dokunulmaz. Yeniden karşılaştırdığında diğer dört ayar ve `bekle.lua` hâlâ bekler. Onaydan sonra seçilen dosyanın iki taraftan birinde herhangi bir satırı veya alıcı listesi değişirse yeniden inceleme gerekir.
6. **Aktarıldı** yerel gönderim klasörünün doğrulandığını gösterir. Karşı cihazın çevrimiçi olduğunu ve eşitlemenin tamamlandığını Starlit’in cihaz panelinden kontrol et. Syncthing dosyaları ayrı ayrı iletir. Sunucuyu yeniden başlatma veya çok dosyalı değişiklikleri tek anda etkinleştirme bu işlemin parçası değildir.

## Git ve Syncthing çakışmaları

- `server.cfg` yanında `server.sync-conflict-….cfg` görünürse iki sürümü sakla ve içeriklerini karşılaştır. Doğru değerleri birleştirip çakışmayı çözdükten sonra yeniden karşılaştır. Çakışma kopyaları görüntülenebilir. Dosya dışlanmadıysa ve yedek sınırları içindeyse otomatik Git yedeklerine de girer. Starlit çakışma kopyasını otomatik silmez.
- Normal bir PR’de seçilen dosyaların test ve gönderim klasörlerindeki çakışmaları kontrol edilir. Bir gönderimi geri alırken yalnız gönderim tarafındaki, Git’ten teste geri yüklerken yalnız test tarafındaki çakışma engel olur. İlgisiz dosyalar engellenmez.
- Geri yüklemenin son yazma adımı Syncthing’in klasör işlem sırasına girer. Starlit yazmadan önce bekleyen eşitlemeleri, dışlamaları, hedefi ve içeriği yeniden kontrol eder. Yazdıktan sonra içeriği yeniden tarar. Gönderim veya kurtarmadan sonra klasör sürdürülünce etkilenen dosyaları yeniden denetim için sıraya koyar. Bu işlem uzak cihaza teslimatı doğrulamaz.
- Starlit’in yerel API’sinde Git yazmalarıyla birlikte dışlama düzenleme, sürüm geri yükleme, yerel değişiklikleri geri alma, uzak değişikliklerin üzerine yazma ve veritabanı sıfırlama işlemleri aynı kilidi kullanır. Başka bir klasördeki işlem de geçici olarak HTTP 409 yanıtına neden olabilir. İşlem reddedilirse güncel durumu yeniden incele. Bağlantı kesilirse dosyayı kontrol etmeden yazmayı tekrarlama.

## Teslimatı kontrol et

1. **Gönderim klasörüne kaydedildi** yerel işlemin bittiğini gösterir. Uzak cihazın bağlantısı koparsa aynı PR’yi tekrar yayımlama. Klasörlerin çalıştığını ve alıcıda yeterli boş alan olduğunu kontrol et.
2. Yayımlanmış PR’yi açıp **Teslimatı kontrol et** düğmesine bas. Starlit gönderim klasöründeki dosyaları PR’deki içeriklerle ve Syncthing’in yerel kayıtlarıyla karşılaştırır. Satır seçimlerinde yalnızca yayımlanan içerik esas alınır. Daha yeni bir gönderim dosyayı değiştirdiyse güncel PR’den kontrol et.
3. Bağlı her alıcı için aynı sürümdeki dosya ve bloklar sayılır. Bir silmenin doğrulanması için aynı sürümün silme kaydı gerekir. **Henüz doğrulanmayan dosyalar** bölümünden kalan yolları açabilirsin. Çevrimdışı, duraklatılmış veya güncel dosya listesi beklenen cihazın eski kaydı başarı sayılmaz. Bağlantı geldikten ve tarama bittikten sonra kontrolü yenile.

Sonuç ekrandaki kontrol anına aittir. Syncthing’in bildirdiği kayıtlar uzaktaki diskin doğrudan okunması veya sunucu uygulamasının bu sürümü yüklediğinin kanıtı değildir. Dosyalar ayrı ayrı ulaşabilir. Tüm alıcılar eşleşmeden birden fazla dosyaya bağlı bir güncellemeyi etkinleştirme.

### Bağlantı kesilirse

Yeni alıcı kodu, yeniden bağlanınca eksikleri kontrol eder. Normal klasörlerde geçici dosyadaki konumu, boyutu ve özeti eşleşen blokları korur. Eksik blokları yerelden veya diğer cihazlardan tamamlar ve yarım kalan dosyayı asıl dosyanın yerine koymadan önce içeriğini yeniden denetler. Küçük tek bloklu bir dosya baştan gelebilir. Geçici dosyalar silinmişse veya saklama süresi geçmişse indirme baştan başlayabilir. `keepTemporariesH` varsayılanı 24 saattir. Mevcut ayar değiştirilmez.

İndirme sürerken daha güncel bir dosya veya geri alma kaydı gelirse alıcı son sürümü tekrar kontrol eder. Alıcının yerel kayıtları güncellenemezse hata bildirilir ve klasör yeniden taramaya alınır.

Alıcıdaki bu iyileştirmeler için o cihazda da güncel Starlit gerekir. Standart Syncthing kendi indirme kurallarını kullanır. Şifreli alım klasörlerinde mevcut protokolün blok doğrulama ve tekrar kullanım sınırları geçerlidir.

## Geri alma ve yarım kalan işlemler

**Tarayıcının bağlantısı koparsa** gönderimi tekrarlama. Gönderim klasörü duraklatıldıktan sonra yerel işlem kendi beş dakikalık süresiyle devam eder. Kurtarma için ayrı bir beş dakikalık süre vardır. Arayüz yanıtı alamazsa yalnızca durumu sorgular. Sonuç alınamazsa bağlantı geldiğinde **Yenile** ile güncel PR’yi kontrol et. Gönderim klasörüne yazılması, uzaktaki sunucunun tüm dosyaları aldığı anlamına gelmez. Alıcı cihazın eşitleme durumunu ayrıca kontrol et.

**Uygulama kapanırsa** aynı test ve gönderim klasörlerini seç. Gönderim klasörünü duraklatılmış tut. Starlit, Git’teki gönderimin onaylanan PR’ye ve önceki gönderime bağlı olduğunu, kurtarma kaydını ve dosyaların içeriklerini kontrol eder. Yeni gönderimlerde `release-progress` dosyası her değişikliğin öncesinde ve sonrasında güncellenir. Bu kaydı `reviews.json` ve `archive.git` ile birlikte koru. Eksik veya uyuşmayan bir kaydı silerek kilidi kaldırma.

1. **Önceki dosyaları kurtar** işlemi son dosyadan başlar. Kapsamdaki dosya sayısı her başarılı geri alma adımında azalır. Tekrar kapanırsa aynı incelemeyi açıp durumu yeniden kontrol et.
2. Kapanma tam bir dosya işlemi sırasında olduysa o dosyanın yolu ayrıca görünür. Örneğin `server.cfg` dosyasını başka bir programın düzenlemediğini doğrulamadan kutuyu işaretleme. Aynı içeriği hangi programın yazdığı anlaşılamaz. Git’teki iki sürümden de farklı bir içerikle karşılaşılırsa kurtarma durur.
3. Test diski çevrimdışıyken yeni kayıtlarla kurtarma yapılabilmesi için klasör kimlikleri ve özgün hedef tek bir bekleyen gönderimle eşleşmeli, yerel Git arşivi ve gönderim klasörü erişilebilir olmalıdır. Eski kayıtlarda yazılan dosya sayısı bulunmayabilir. Bu durumda tüm dosyaları incele.

Starlit kaydı kapatmadan önce Syncthing’in dizininde bulunan ilgili dosyaları yeniden taranacak şekilde işaretler. Diskin yazma isteklerini gerçekten saklaması donanıma ve dosya sistemine bağlıdır. Ayrı yedeklerini koru.

Yeni kurtarma kayıtları gönderim klasörünün gerçek yolunu da tutar. Starlit yeniden başlarken aynı yolun yanı sıra onun alt veya üst dizinlerini paylaşan klasörleri de duraklatır. Böyle bir paylaşım varsa eşitlemeyi başlatmadan önce örtüşmeyi gider. Kurtarma tamamlandığında diğer paylaşımlar kendiliğinden açılmaz. Başka bir Syncthing kurulumu ya da harici bir düzenleyici bu kilide dahil değildir.

**Onaydan önce** Starlit kayıtlı Git içeriğini, dosyaları, dışlamaları, gönderim dalını ve alıcı listesini denetler. Normal PR için test dosyasının tamamı kontrol edilir. Geri alma PR’sinde kaynak yayımlanan sürümdür. Onaydan sonra yayımlarken kontroller tekrarlanır. Başka bir sekmede yorum, onay değişikliği veya kapatma yapıldıysa güncel kaydı yeniden incele. Starlit eski bir kararı kendiliğinden tekrarlamaz.

**Hatalı gönderimi geri almak için** yayımlanmış PR’yi aç. **Geri alma isteği aç** ile önceki ve yayımlanan içerikleri karşılaştır. Aynı gönderimin açık veya tamamlanmış bir geri alma isteği varsa bağlantısı görünür. Silinecek dosyaları incele, onayla ve **Geri almayı yayımla** ile ayrı bir gönderim oluştur. İlk alıcı listesi korunur. Yeni sürümün sildiği dosyalar geri alınırken kaydedilmiş yerel izin bitleri kullanılır. Eski gönderimlerde izin bilgisi yoksa yalnız dosya sahibine okuma ve yazma izni istenir. Sahiplik ve ACL bilgileri kaydedilmez.

Bir dosyaya daha sonra başka bir gönderim dokunduysa içerik aynı görünse bile eski gönderimi doğrudan geri alamazsın. Aynı dosyadaki hatalı gönderimleri en yeniden başlayarak kendi geri alma istekleriyle geri al. Daha sonra yapılan bir değişikliği koruyacaksan testte düzeltme hazırlayıp ilgili satırları yeni bir PR ile gönder. Başka dosyalara yapılan gönderimler geri almayı engellemez.

**Yerel API değişikliği** · Güncellemeden sonra açık tarayıcı sekmelerini yenile. `/rest/starlit/review` istemcileri kayıt için `preview`, `comment`, `approve`, `hold`, `close`, `reopen`, `publish` ve `rollback` isteklerine son görüntülenen kaydın `history.length` değerini `revision` olarak ve PR’nin `commit` değerini ekler. Sorun kaydında commit boş kalır. `recover` isteğinde ilgili kaydın aynı revizyonu ve `commit` olarak `pending.next` kullanılır. Çakışmada listeyi yenile ve işlemi tekrar incele.

Starlit başlangıçta yerel kurtarma kayıtlarını kontrol eder. Bir kayıtla eşleşen gönderim klasörü kurtarma tamamlanana kadar duraklatılmış kalır. Eşitlemeyi elle başlatmak için kurtarma kaydını silme. Önceki sürümlerden kalan bir kayıt için test ve gönderim klasörlerinin eski yollarına erişmek gerekebilir. Arşiv okunamıyorsa özgün arşivi ve inceleme dosyasını birlikte doğrula. Starlit dışında aynı dizini eşitleyen bir hizmet bu kilide uymaz.

Kurtarma öncesinde alıcı cihazların ilk gönderimdeki cihazlarla aynı olduğunu kontrol et. Git dalı veya dosyalardan biri beklenmedik biçimde değişmişse Starlit kurtarmaya başlamaz. Sorun çözülene kadar gönderim klasörünü duraklatılmış tut.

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
