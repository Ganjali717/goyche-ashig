# Sahibin bələdçisi

Saytı kodsuz idarə etmək üçün. Hər bölmədə nə edəcəyiniz sıra ilə yazılıb. Şəkillərdəki materiallar nümunədir.

**Panelin ünvanı:** `https://goycheashig.az/cms`. Səhifələrin adı bu mətndə panelin solundakı menyuda olduğu kimidir.

**Mündəricat:** [Giriş](#1-giriş) · [Lövhə](#2-lövhə) · [Material əlavə etmək](#3-material-əlavə-etmək) · [Növlər](#4-hər-növ-üçün-nə-lazımdır) · [Media və hüquq](#5-fayllar-youtube-və-hüquq) · [Səhifələr](#6-səhifələri-qurmaq) · [Menyu](#7-menyu-və-futer) · [Rənglər](#8-rənglər-və-şriftlər) · [Komanda](#9-komanda) · [Səhvi geri almaq](#10-səhvi-geri-almaq) · [Müraciətlər](#11-müraciətlər) · [Tərcümə](#12-tərcümə) · [Ayarlar](#13-ayarlar) · [Həftənin aşığı](#14-həftənin-aşığı) · [Şəcərə](#15-şəcərə) · [Problem olanda](#16-problem-olanda) · [Nə mümkün deyil](#17-paneldən-nə-etmək-olmur)

**Hər gün nə etməli:** Lövhəyə baxın → Müraciətlərə cavab verin → hazır materialı dərc edin. **Ayda bir dəfə:** Komandada artıq işləməyən redaktorun hesabını bağlayın, tərtibatçıdan ehtiyat nüsxələrin yoxlanıldığını soruşun.

## 1. Giriş

Panelin iki qapısı var. Birincisi Cloudflare-in qapısıdır, ikincisi panelin özünün.

**Birinci qapı: Cloudflare**

1. `/cms` ünvanını açın. Cloudflare səhifəsi e-poçtunuzu soruşacaq.
2. E-poçta gələn kodu yazın. Kod yalnız siyahıya salınmış ünvanlara gəlir ([Komanda](#9-komanda)).
3. Bu qapı 24 saat açıq qalır.

**İkinci qapı: panel**

![Giriş səhifəsi](screens/guide/giris.webp)

1. E-poçt və parolu yazın, **Davam et** düyməsini basın.
2. Telefondakı təsdiqləmə tətbiqindən (Google Authenticator, Aegis və ya oxşarı) 6 rəqəmi yazın.
3. **Daxil ol** düyməsini basın.

![Təsdiq kodu](screens/guide/kod.webp)

İki mərhələli giriş hamı üçün məcburidir, onu söndürmək olmur.

### Parolu unutmusunuzsa

1. Giriş səhifəsində **Şifrəni unutmusunuz?** basın və e-poçtunuzu yazın.
2. Məktubdakı **Yeni parol qoy** düyməsini basın. Keçid 30 dəqiqə və bir dəfə işləyir.
3. Yeni parolu (ən azı 12 simvol) və telefondakı kodu yazın.

![Yeni parol məktubu](screens/guide/mektub.webp)

![Yeni parol səhifəsi](screens/guide/yeni-parol.webp)

Parol dəyişəndə digər cihazlardan çıxış edilir, sizə də bu barədə məktub gəlir. Məktub gəlmirsə, [Problem olanda](#16-problem-olanda) bölməsinə baxın.

## 2. Lövhə

![Redaksiya lövhəsi](screens/guide/lovhe.webp)

Burada hər material öz mərhələsində durur:

| Mərhələ | Mənası |
|---|---|
| Qaralama | Yeni yaradılıb |
| Redaktədə | Üzərində işlənir |
| Elmi yoxlama | Elmi redaktor baxır |
| Dərcə hazır | Təsdiqlənib, saytda hələ yoxdur |
| Dərc olunub | Hamı görür |

Kartı sürükləyib növbəti mərhələyə atın. Səhv etdinizsə, **Geri al** düyməsi var.

`Ctrl + K` (Mac-da `⌘ + K`) hər yerdə axtarış açır: materialın adını və ya «yeni şeir» yazın.

## 3. Material əlavə etmək

![Yeni material](screens/guide/yeni.webp)

1. **Materiallar** → **+ Yeni material**, sonra növü seçin.
2. Adı və ünvan adını (slug) yazın. Ünvan adı kiçik latın hərfləri, rəqəm və tiredir: `asiq-elesger`.
3. **Qaralama yarat** düyməsini basın.
4. Sahələri doldurun. Sağda səhifənin saytda necə görünəcəyi göstərilir.
5. Yuxarıdakı düymə ilə mərhələləri keçin: **Redaktəyə götür → Yoxlamaya göndər → Təsdiqlə → Dərc et**.

![Redaktor](screens/guide/redaktor.webp)

- **Dərc üçün siyahı** nəyin çatmadığını göstərir. Siyahıdakı sözə basın, həmin sahə açılır.
- Qaralama özü yadda saxlanılır. **Dərc olunmuş** material isə yalnız **Yadda saxla** düyməsi ilə dəyişir və dəyişiklik dərhal saytda görünür.
- Tarix bilinmirsə, **Naməlum** işarəsini qoyun. Uydurma tarix yazmayın.
- Materialı sonra dərc etmək üçün onu təsdiqləyin və **Vaxta görə dərc et** seçin.
- **Çoxunu birdən:** **Materiallar** siyahısında sətirləri seçin və statusu dəyişin (bir dəfəyə 200-ə qədər). Nəsə çatmayan material dərc olunmur, panel səbəbini yazır.
- **Bir növün hazır olanlarını birdən:** aşağıda, [Hamısını birdən dərc etmək](#hamısını-birdən-dərc-etmək).

![Dərc vaxtı](screens/guide/derc-vaxti.webp)

### Hamısını birdən dərc etmək

![Dərcə hazır olanlar](screens/guide/hazir.webp)

Bunu baş administrator və elmi redaktor edə bilər.

1. **Materiallar** → **Dərcə hazır olanlar**. Cədvəldə hər növdə neçə materialın hazır olduğu və qalanlarda nəyin çatmadığı yazılıb.
2. Növün yanında **Siyahı** düyməsini basın və siyahıya baxın. Dərc etmək istəmədiyinizin qarşısındakı işarəni götürün.
3. **Hamısını dərc et** düyməsini basın. Materialların mənbələri də birlikdə dərc olunur.

Hər material jurnala yazılır. Birdən geri qaytarmaq olmur: səhv dərc olunanı açıb arxivləşdirin. «Tarixi fotoşəkillər» yalnız buradan dərc olunur, onları saytdan tərtibatçı çıxarır.

### Material tapmaq

![Materiallar siyahısı](screens/guide/materiallar.webp)

**Materiallar** bölməsində növü seçin, ad, mətn və ya ünvanla axtarın, statusa, məsula və mənbəyə görə süzün. **Mənbəsiz** düyməsi mənbəsi, **Müəllifsiz** düyməsi (yalnız nəşrlərdə) müəllifi göstərilməyənləri tapır.

### İxrac: siyahını fayl kimi yükləmək

![İxrac menyusu](screens/guide/ixrac.webp)

Hər siyahının yuxarısında **İxrac** düyməsi var: CSV, Excel və ya PDF seçin. Faylda ekranda gördüyünüz sətirlər olur: süzgəc, axtarış və sıra saxlanılır, bütün səhifələr daxildir. Bir neçə sətir seçmisinizsə, yalnız onları yükləyə bilərsiniz.

## 4. Hər növ üçün nə lazımdır

Dərc üçün hamısına **Hüquq** seçilməlidir. **Mənbə** məsləhətdir: onsuz da dərc etmək olar, amma saytda «Mənbə göstərilməyib» yazılacaq. Mənbəni əlavə edəndə yazı özü itir. Mənbənin özü də dərc olunmalıdır, yoxsa saytda görünmür. Nəşrin **müəllifi** ilə də belədir: yazılmasa, saytda «Müəllif göstərilməyib» görünür.

| Növ | Dərc üçün mütləq | Məsləhət |
|---|---|---|
| Aşıq | Görünən ad | Rol, dövr, doğulduğu yer, tərcümeyi-hal, portret |
| Hava | Ad | Qrup, kök, ölçü, şeir forması, təsvir |
| Şeir | Başlıq, mətn, müəllif | Janr, mövzu |
| Nəşr | Başlıq, tip | Müəlliflər, il, xülasə |
| Media | Başlıq, fayl və ya YouTube | Müəllif, lisenziya, yazılma tarixi |
| Xəbər | Başlıq, tarix (və ya «Naməlum»), mətn | Şəkil, qısa giriş |
| Məkan | Ad, səviyyə, koordinatlar | Aid olduğu yer, şəkil |
| Dərs | Başlıq, addımlar | Kateqoriya, səviyyə |
| Not yazısı | Başlıq, hava | Qeyd |
| Arxiv | Başlıq | Tip, təsvir, tarix |
| Alət | Ad | Qısa məzmun (kartdakı sətir), təsvir, tarixi, hissələr, sim və pərdə sayı, şəkil |
| Səhifə | Başlıq | Giriş, mətn |
| Termin | Termin, tərif | — |
| Mənbə | Başlıq | Növ, istinad |

- **Məkan:** koordinat yazılanda kənd saytdakı xəritədə görünür.
- **Aşıqla hava arasında əlaqə** yalnız mənbə ilə göstərilir.
- **Şeirin mətni** yazdığınız kimi, sətir-sətir qalır.

## 5. Fayllar, YouTube və hüquq

![Media kitabxanası](screens/guide/media.webp)

**Fayl:** **Media** → faylı pəncərəyə sürükləyin və ya **Fayl yüklə**. Bir neçə faylı birlikdə atmaq olar.

- Olar: audio, video, şəkil (JPG, PNG, WebP), PDF.
- Böyük fayl hissə-hissə yüklənir. İnternet kəsilsə, həmin faylı yenidən seçin: qaldığı yerdən davam edir.
- Hər fayl antivirusla yoxlanılır. Yoxlama bitməyincə saytda görünmür.
- **«xəta — faylı yenidən yükləyin»** yazılıbsa, faylı bir daha yükləyin.

**YouTube:** **YouTube linki** düyməsini basın, keçidi yapışdırın. Müəllif və lisenziya yazılmalı, hüquq **Açıq giriş** olmalıdır. Video YouTube-da qalır, bizə köçürülmür.

**Şəkil:** materialda **Kitabxanadan seç** və ya faylı atın. Şəklin üstünə basmaq əsas nöqtəni, sürükləmək kəsimi seçir. Faylın özü dəyişmir. **Şəklin təsviri** sahəsini mütləq doldurun: görməyənlər üçündür.

**Aşığın portreti:** bütün portretlər saytda eyni kadrda görünür (4:5), üz özü tapılır.

1. Aşığı açın, **Portret** sahəsində şəkil seçin.
2. Yanda «Saytda belə görünür» kadrına baxın.
3. Üz düz deyilsə, nöqtəni üzün üstünə çəkin. Yaxınlaşdırmaq üçün şəkildə hissəni işarələyin.
4. **Yadda saxla** basın. Saytdakı kadr bir dəqiqəyə yenilənir.

Portret seçilməyibsə, «Tarixi fotoşəkillər»dəki açıq lisenziyalı şəkil göstərilir. O da yoxdursa, sazlı fiqur və adın baş hərfləri görünür.

### Hüquq: faylı kim görür

Faylın kimə açıq olduğunu **Hüquq** sahəsi həll edir. Əmin deyilsinizsə, «Açıq giriş» seçməyin.

| Hüquq | Ziyarətçi nə görür |
|---|---|
| Açıq giriş | Hər şeyi: baxır, dinləyir, yükləyir |
| Yalnız portal daxilində | Saytda baxır və dinləyir, yükləmir |
| Məhdud giriş, Xülasə açıq, Yalnız biblioqrafik qeyd, İcazə gözləyir, Hüquq sahibi məlum deyil | Yalnız təsviri, faylı yox |

«Açıq giriş» seçəndə **Müəllif**, **Lisenziya** və **Mənbə keçidi** sahələrini də doldurun: kim icazə verib, haradan götürülüb. Hüququ sonra dəyişsəniz, fayl saytdan özü çıxır.

### Kitab və məqalənin PDF-i

Nəşrin redaktorunda **PDF (tam mətn)** sahəsinə faylı atın (100 MB-a qədər) və ya kitabxanadan seçin. Fayl virusa yoxlanılır, üz qabığı birinci səhifədən yaranır.

Kim oxuya bilər, nəşrin **Hüquq** sahəsi həll edir:

- «Açıq giriş» — saytda oxunur və yüklənir;
- «Yalnız portal daxilində» — saytda oxunur, yüklənmir;
- qalanlarında yalnız təsvir və biblioqrafiya görünür, fayl heç kimə verilmir.

Aşığın öz kitabıdırsa, əlaqələrdə **Müəllif (aşıq)**, kitab aşıq haqqındadırsa, **Haqqında olan aşıqlar** seçin.

## 6. Səhifələri qurmaq

![Ana səhifənin blokları](screens/guide/ana-sehife.webp)

**Sayt** → **Ana səhifə** və ya **Səhifələr**. Bu bölmə yalnız baş administratora açıqdır.

1. Bloku sol tərəfdəki nöqtələrdən tutub yerini dəyişin.
2. **Görünür** işarəsini götürsəniz, blok gizlənir, amma silinmir.
3. **+ Blok əlavə et** ilə mətn, qalereya, video, sitat, seçilmiş materiallar və başqasını əlavə edin.
4. Bloku seçin və sağda məzmununu yazın.
5. **Dərc et** düyməsini basın. Ona qədər saytda heç nə dəyişmir.

**Yeni səhifə:** **Səhifələr** → **+ Yeni səhifə** → başlıq, ünvan, şablon (Boş səhifə, Məqalə, Qalereya, Tədbir). Səhifə `/sehife/ünvan` ünvanında açılır. Menyuya özünüz əlavə edin.

## 7. Menyu və futer

![Əsas menyu](screens/guide/menyu.webp)

**Sayt** → **Əsas menyu**, **Futer** və ya **Üst zolaq**.

- Bölməni sürükləyin, gizlədin və ya adını dəyişin.
- **Alt keçidlər**: işarəni götürəndə keçid gizlənir, **+ Keçid əlavə et** yenisini yaradır.
- Sonda **Dərc et**.

## 8. Rənglər və şriftlər

![Görünüş və rənglər](screens/guide/tema.webp)

**Sayt** → **Görünüş və rənglər**. Yalnız baş administratora açıqdır.

1. Hazır palitra seçin və ya ayrı-ayrı rəngləri dəyişin.
2. Sağda sayt yeni rənglərlə göstərilir.
3. **Kontrast yoxlanışı** qırmızı işarə verirsə, mətn çətin oxunur. Sistem belə rəngləri dərc etmir.
4. **Dərc et**.
5. Xoşunuza gəlmədisə: **Versiyalar** → əvvəlki versiya, ya da **Standarta qaytar**.

## 9. Komanda

![Komanda](screens/guide/istifadeci.webp)

| Rol | Nə edə bilir |
|---|---|
| Baş administrator | Hər şey: komanda, səhifələr, rənglər, həmişəlik silmək |
| Elmi redaktor | Yaratmaq, yoxlamaq, dərc etmək, zibil qutusu |
| Məzmun redaktoru | Yaratmaq, yoxlamaya göndərmək, müraciətlər |
| Media arxivçisi | Yalnız fayllar |

### Yeni redaktor əlavə etmək

Üç yerdə iş var. Hamısını baş administrator edir, sıranı pozmayın.

**1. Cloudflare-in qapısını açın**

1. Cloudflare → **Zero Trust** → **Access** → **Policies** → `goyce — editors`.
2. **Include** → **Emails** siyahısına redaktorun e-poçtunu yazın və yadda saxlayın.

Bunu etməsəniz, redaktor nə paneli, nə də dəvət səhifəsini aça bilər.

**2. E-poçtu məktublar üçün təsdiqləyin**

Məktublar Cloudflare-dən gedir. Pulsuz tarif yalnız **təsdiqlənmiş ünvanlara** məktub göndərir.

1. Cloudflare → **goycheashig.az** → **Email** → **Email Routing** → **Destination addresses**.
2. **Add destination address** düyməsini basın və redaktorun e-poçtunu yazın.
3. Redaktora Cloudflare-dən məktub gələcək. O, məktubdakı **Verify email address** keçidini **özü** açmalıdır. Məktub görünmürsə, «Spam» qovluğuna baxsın.
4. Siyahıda ünvanın yanında **Verified** yazılıbsa, hər şey hazırdır.

**3. Paneldə dəvət edin**

1. **Komanda** → **+ Redaktor dəvət et**. Ad, e-poçt, rol yazın.
2. **Dəvət keçidi yarat** düyməsini basın və keçidi köçürün.
3. Keçidi redaktora **özünüz göndərin** (WhatsApp, Telegram, e-poçt): dəvət üçün sayt məktub göndərmir. Keçid 3 gün və bir dəfə işləyir.
4. Redaktor keçidi açır, parol qoyur (ən azı 12 simvol) və telefonunu qoşur.

![Dəvəti qəbul etmək](screens/guide/devet.webp)

**Komanda** səhifəsində redaktorun yanında «e-poçt Cloudflare-də təsdiqlənməyib» yazılıbsa, son məktub ona çatmayıb: 2-ci addımı təkrarlayın. Yazı növbəti məktub gedəndən sonra itir. O vaxta qədər **⋯** → **Parolu sıfırla** ilə keçidi ona özünüz göndərə bilərsiniz.

### İki mərhələli giriş (2FA)

Hər redaktor paroldan əlavə telefonundakı 6 rəqəmi yazır. Bunu **redaktor özü**, ilk girişdə, brauzerdə qoşur:

1. `/cms/login` səhifəsində e-poçt və parolu yazın.
2. Telefonda Google Authenticator və ya Aegis tətbiqini açın, «+» basın.
3. Ekrandakı QR kodu skan edin. Panel elə həmin telefonda açıqdırsa, **Telefonda açın** basın.
4. Tətbiqin göstərdiyi 6 rəqəmi yazın, **Təsdiqlə** basın.
5. **10 ehtiyat kodunu** çap edin və ya yükləyib etibarlı yerdə saxlayın. Onlar bir dəfə göstərilir.

![Ehtiyat kodları](screens/guide/ehtiyat-kodlar.webp)

Buna 15 dəqiqə vaxt var. Bitsə, e-poçt və parolla yenidən başlayın.

| Nə olub | Nə etməli |
|---|---|
| Kod qəbul olunmur | Telefonun saatını avtomatik qurun, tətbiqdəki yeni kodu yazın |
| Telefon itib, ehtiyat kodu var | Girişdə **Ehtiyat kodundan istifadə et**. Hər kod bir dəfə işləyir |
| Telefon itib, kod da yoxdur | Baş administrator: **Komanda** → **⋯** → **2FA sıfırla**. Növbəti girişdə tətbiq yenidən qoşulur |
| Ehtiyat kodları azalıb | **Profilim** → **Yeni ehtiyat kodları yarat** |
| Parol unudulub | Giriş səhifəsində **Şifrəni unutmusunuz?**. Məktubdakı keçid 30 dəqiqə və bir dəfə işləyir, telefonun kodu da lazımdır |
| Məktub gəlmir və ya sayt məktub göndərmir | Baş administrator: **Komanda** → **⋯** → **Parolu sıfırla**, keçidi redaktora göndərin |

Baş administrator öz 2FA-sını paneldən sıfırlaya bilməz: başqa baş administrator və ya serverdə `api user reset-totp` lazımdır. Buna görə iki baş administrator olsun.

**Telefonu dəyişirsiniz:** köhnə telefon hələ əlinizdədirsə, tətbiqi oradan yeni telefona köçürün. Deyilsə, baş administrator **2FA sıfırla** basır.

![Profil](screens/guide/profil.webp)

**Redaktor gedirsə:** həmin menyudan hesabını bağlayın. Onun açıq sessiyaları da bağlanır. Sonra Cloudflare-də e-poçtunu `goyce — editors` siyahısından silin.

## 10. Səhvi geri almaq

| Nə olub | Nə etməli |
|---|---|
| Elə indi səhv etdim | Aşağıdakı bildirişdə **Geri al** |
| Material köhnə halına qayıtsın | Materialı açın → **Versiyalar** → lazımi versiya → **Bu versiyanı bərpa et** |
| Material silinib | **Materiallar** → **Zibil qutusu** → **Bərpa et** |
| Səhifə, menyu və ya rəng korlanıb | Həmin bölmədə **Versiyalar** → əvvəlki versiya |
| İlk görünüş lazımdır | **Versiyalar** → **Standarta qaytar** |
| Kim dəyişib? | **Ayarlar** → **Audit tarixçəsi** |

![Zibil qutusu](screens/guide/zibil.webp)

- Dərc olunmuş materialı silmək üçün onu əvvəlcə **arxivləşdirin**.
- Zibil qutusunda material 30 gün qalır. Bərpa olunan material **qaralama kimi** qayıdır, yenidən dərc etmək lazımdır.
- **Həmişəlik sil** düyməsindən sonra heç nəyi qaytarmaq olmur.

## 11. Müraciətlər

![Müraciətlər](screens/guide/muraciet.webp)

Ziyarətçilərin göndərdiyi material və mesajlar **Müraciət** bölməsindədir. Özü heç nə dərc olunmur.

- **Qaralama yarat** göndərilən materialdan yeni material yaradır.
- **Cavab yaz** poçt proqramınızı açır.
- **Rədd et** müraciəti bağlayır, faylları zibil qutusuna atır.

Müraciətlər 12 aydan sonra silinir. Yeni müraciət haqqında məktub gəlmir: bölməyə vaxtaşırı baxın.

## 12. Tərcümə

![Tərcümələr](screens/guide/tercume.webp)

1. **Tərcümə** bölməsində materialı seçin. Azərbaycan mətni solda, tərcümə sağdadır.
2. **Qaralama kimi saxla** yalnız redaksiya üçündür.
3. **Hazırdır, saytda göstər** tərcüməni ziyarətçiyə açır.

Tərcümə yoxdursa, ziyarətçi azərbaycanca mətni görür. Şeirlərin mətni tərcümə olunmur, yalnız başlıq.

## 13. Ayarlar

**Ayarlar** bölməsində: e-poçt, telefon, ünvan, sosial şəbəkələr, saytın yuxarısındakı elan, seçilmiş aşıq və havalar, həftənin havası, texniki işlər rejimi.

**Texniki işlər rejimi** saytı ziyarətçilər üçün bağlayır, panel isə işləyir. İşiniz bitəndə söndürməyi unutmayın.

**3D sazın kökləri.** Hər kökün adını və simlərin aralığını burada yazın. Redaksiya dəqiqləşdirəndən sonra «Redaksiya təsdiqləyib» seçin: saytdakı «dəqiqləşdiriləcək» yazısı itəcək.

**Ustad — şəyird şəcərəsi.** Mənbəsi təsdiqlənməmiş əlaqələr saytda qırıq xətlə görünür. İstəsəniz, onları burada gizlədin.

## 14. Həftənin aşığı

![Həftənin aşığı](screens/guide/hefte.webp)

**Ayarlar** → «Ana səhifə: həftənin aşığı». Ana səhifədəki aşıq hər bazar ertəsi 00:00-da (Bakı vaxtı) özü dəyişir.

- Növbəyə yalnız **dərc olunmuş, fotosu və bioqrafiyası olan** aşıqlar düşür. Hamı göstərilənə qədər heç kim təkrarlanmır. Belə aşıq yoxdursa, blok saytda görünmür.
- **Aşığı seç** — həftəni konkret aşığa verin (dərc olunmuş olmalıdır). **Avtomatik** — həftəni növbəyə qaytarın.
- **Növbədən çıxarılanlar** — bu aşıqlar özləri çıxmır.
- Dəyişiklik dərhal yadda saxlanılır və jurnala yazılır.

## 15. Şəcərə

![Şəcərə](screens/guide/secere.webp)

**Materiallar** → **Şəcərə** bölməsində kimin kimdən öyrəndiyini göstərirsiniz.

1. Aşığı o birinin üzərinə gətirin: gətirdiyiniz ustad, altdakı şəyird olur. Siçansız da olar: aşığı seçin, **Şəyird əlavə et** düyməsini basın.
2. Mənbəni seçin, onsuz əlaqə saxlanılmır. Səhifəni və illəri də yaza bilərsiniz.
3. **Saytda necə görünəcək** düyməsi ilə baxın.
4. **Dərc et** düyməsini basın. Ona qədər dəyişikliklər saytda görünmür.

- **Təkliflər** hissəsində aşıqların mətnlərindən tapılmış əlaqələr var. Mətni oxuyun, sonra qəbul və ya rədd edin.
- **Xəbərdarlıqlar** hissəsi şübhəli yerləri göstərir: mənbə yoxdur, şəyird ustaddan böyükdür.
- Səhv dərc etmisinizsə, **Versiyalar** hissəsində köhnə vəziyyəti qaytarın və yenidən dərc edin.

## 16. Problem olanda

| Nə görürsünüz | Səbəb | Nə etməli |
|---|---|---|
| Cloudflare kodu gəlmir | Ünvan `goyce — editors` siyahısında yoxdur və ya məktub «Spam»dadır | Baş administrator ünvanı siyahıya salsın |
| «Şifrəni unutmusunuz?» məktubu gəlmir | Ünvan Cloudflare-də təsdiqlənməyib | [Komanda](#9-komanda), 2-ci addım. Təcili lazımdırsa: **⋯** → **Parolu sıfırla** |
| 6 rəqəmli kod qəbul olunmur | Telefonun saatı düz deyil | Saatı avtomatik qurun, yeni kodu yazın |
| Hesab bir müddət bağlandı | Parol və ya kod dəfələrlə səhv yazılıb | Bir az gözləyin, sonra yenidən yoxlayın |
| **Dərc et** işləmir | Nəsə çatmır | **Dərc üçün siyahı**ya baxın: ən çox hüquq, şeirin mətni və ya məkanın koordinatı çatmır |
| Dəyişiklik saytda görünmür | Sayt cavabı 30 saniyə yadda saxlayır, ya da material dərc olunmayıb | Bir dəqiqə gözləyin, səhifəni yeniləyin, statusa baxın |
| Şəkil və ya PDF «Yoxlanılır» yazır | Antivirus yoxlayır | 5–10 dəqiqə gözləyin. Bir saatdan çox çəkirsə, tərtibatçıya yazın |
| «xəta — faylı yenidən yükləyin» | Fayl korlanıb və ya növü uyğun deyil | Faylı bir daha yükləyin |
| Fayl saytda yoxdur, paneldə var | **Hüquq** açıq deyil | Hüququ yoxlayın |
| Sayt «texniki işlər» yazır | Rejim açıq qalıb | **Ayarlar** → **Texniki işlər rejimi** → söndürün |
| Sayt heç açılmır | Server və ya Cloudflare | Tərtibatçıya yazın: hansı ünvan, saat neçədə, ekranın şəkli |

Tərtibatçıya yazanda **ünvanı, vaxtı və ekranın şəklini** göndərin. Parolu, təsdiq kodunu və ehtiyat kodlarını **heç kimə göndərməyin**, tərtibatçıya da.

## 17. Paneldən nə etmək olmur

- Portalın adını, loqotipini və brauzer ikonunu dəyişmək: bunu tərtibatçı edir.
- Yeni müraciət haqqında məktub almaq. Sayt yalnız üç məktub göndərir: yeni parol keçidi, «parolunuz dəyişdirildi», «iki mərhələli giriş sıfırlandı».
- «Tarixi fotoşəkillər» səhifəsindəki şəkillərin imzasını dəyişmək: siyahını tərtibatçıya göndərin (`OPEN-CONTENT.md`).
- Ehtiyat nüsxə yaratmaq və ya ondan bərpa etmək: bunu server administratoru edir.
- Avtomatik tərcümə.

Redaksiyanı gözləyən işlərin siyahısı: `docs/OPEN-CONTENT.md`. Texniki sənəd: `docs/HANDOVER.md`.
