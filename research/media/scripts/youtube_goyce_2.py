"""Builds youtube-goyce-2.json and pending/youtube-goyce-3.json from the list below.

The first file fills page one of /media (24 cards): frontend/e2e-import looks
for every card there. It takes the videos that add the most ashiqs and tunes.
The rest waits in pending/, which the import does not read (see ../README.md).

Every video is asked for at YouTube's oEmbed: title and channel come from the
answer, a video that is gone (404) or may not be embedded (401/403) is left
out. Nothing is downloaded. Run: python3 research/media/scripts/youtube_goyce_2.py
"""
import json
import pathlib
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

HERE = pathlib.Path(__file__).resolve().parent.parent
PAGE = 24
COLLECTED = "2026-12-27"

TV, HIST, FILM, TALK, CONC, OTHER = "radio-ve-tv", "tarixi-sesyazma", "senedli-film", "musahibe", "konsert", "diger"
# id, type, performer (as the title or description names them), links, hava slug, note.
# Links: +x the ashiq performs, =x he takes part (speaks), ~x the video is about him.
V = [
    # Aşıq Ələsgər
    ("gx1ptYYpmLc", TV, None, "~elesger", None, None),
    ("1Xe9j87Orjc", TV, None, "~elesger", None, "Veriliş, 1965"),
    ("KE4AJ2xRvGw", HIST, None, "~elesger", None, "Yubiley, 1972"),
    ("pGwwr_1-rUw", TV, None, "~elesger", None, None),
    ("KF8qHJlfBUs", TV, None, "~elesger", None, "Mədəniyyət TV, 02.06.2021"),
    ("J7yFFPNWTF8", TV, None, "~elesger", None, None),
    ("SbtD-ELdwfc", TV, "Aşıq Fətulla", "~elesger =fetulla", None, "AzTV, 17.09.2017"),
    # Aşıq Alı
    ("mMLtbev3nDM", TV, None, "~ali", None, "«Ozan məclisi», 2017"),
    ("GLX4VrOzCDY", TV, None, "~ali", None, "Qərbi Azərbaycan TV"),
    ("RW9lt6uX3ws", OTHER, "Aşıq Hacı, Aşıq Nuriddin", "~ali +haci-goyceli +nuriddin", None, "Dastan, I hissə"),
    ("W0hli_fKRZQ", OTHER, "Aşıq Hacı, Aşıq Nuriddin", "~ali +haci-goyceli +nuriddin", None, "Dastan, II hissə"),
    ("qy8aMXdtbDM", OTHER, "Aşıq Hacı, Aşıq Nuriddin", "~ali +haci-goyceli +nuriddin", None, "Dastan, IV hissə"),
    ("t7Rrk-SbXNw", OTHER, "Aşıq Hacı Göyçəli, Aşıq Nuriddin", "~ali +haci-goyceli +nuriddin", None, "Dastan"),
    # Ağ Aşıq Allahverdi, Miskin Abdal, Aşıq Musa, Aşıq Nəcəf
    ("zwyxtDKKemw", OTHER, "Aşıq Elməddin Məmmədli", "~allahverdi", None, "AMEA Folklor İnstitutu, dastan"),
    ("vSyc_ty1Q4A", OTHER, "Fizuli Rəhimoğlu", "~allahverdi", None, "Qiraət"),
    ("-2RGOqtnyus", OTHER, "Rəvan Rüstəmov", "~allahverdi", "susenberi", "Söz: Ağ Aşıq (başlıq)"),
    ("5vmsUP6A2JM", OTHER, "Fizuli Rəhimoğlu", "~miskin-abdal", None, "Qiraət"),
    ("YluGASAVgiI", OTHER, "Qəlbinur İbrahimli", "~miskin-abdal", None, "«Əsədi» havası; söz «Miskin Abdal və Sənubər» dastanından"),
    ("uz2U9qscHww", TALK, "Məmməd Aslan", "~miskin-abdal", None, "«Dağlar» şeirinin izahı"),
    ("1P4hQUbnfuE", TV, "Aşıq Ələddin Göyçəli, Aşıq İxtiyar Qaraqoyunlu", "~musa", None, "Təsvirdə: Aşıq Musa Səfəroğlu. Mədəniyyət kanalı, «Saz-söz axşamı»"),
    ("rNC8hSMuidQ", TV, None, "~necef-daskendli", None, "Mədəniyyət TV, 2018"),
    ("3OeoNucz-gM", TV, None, "~necef-daskendli", None, "«Ozan məclisi», 08.10.2017"),
    ("t_nZ6Xpnfj8", OTHER, "Aşıq Şöhrət", "~necef-daskendli", None, "Söz: Aşıq Nəcəf Daşkəndli"),
    ("koWy-5mmnwE", OTHER, "Aşıq Fətulla Göyçəli, Səlim Göyçəli", "~necef-daskendli +fetulla", None, None),
    # Çoban Məhəmməd, Növrəs İman
    ("Ci69WS6lzIU", OTHER, "Aşıq İmran Həsənov", "~coban-mehemmed +imran", None, "Dastan"),
    ("QoHIIRULIt8", OTHER, "Fətulla Göyçəli, Saleh Tağıyev", "~coban-mehemmed +fetulla", None, "Dastan axşamı, 07.05.2021"),
    ("nw_QQUuIiLk", OTHER, "Aşıq Arif Əsgərov", "~novres-iman", None, "Dastan-hekayət"),
    ("aJ8ToROVyHY", TV, "Fətulla Göyçəli", "~novres-iman =fetulla", None, "Saz-söz axşamı, 26.01.2019"),
    ("lRMSGqvnMc8", OTHER, None, "~novres-iman", None, "120 illik yubiley"),
    # Aşıq Əsəd Rzayev
    ("aNBUv3SjYws", HIST, "Aşıq Əsəd Rzayev", "+esed", None, None),
    ("tKwYToqlM5k", HIST, "Aşıq Əsəd Rzayev", "+esed", None, None),
    ("K05Yjy4pSm4", TV, None, "~esed", None, "150 illik"),
    ("S8ECWtMzhts", TV, "Mahmud Məmmədov", "~esed", None, "Saz-söz axşamı, 24.11.2018"),
    # Aşıq İslam Yusifov
    ("YRB7q0yR8hg", HIST, "Aşıq İslam Yusifov, Aşıqlar xoru", "+islam-yusifov", None, None),
    ("IjJgsG0EtDM", HIST, "Aşıq İslam Yusifov", "+islam-yusifov", None, None),
    # Aşıq Talıb, Aşıq Ağayar, Aşıq Savad, Aşıq Oruc
    ("_4krXjv8zjQ", HIST, "Aşıq Talıb", "+talib", "goyce-gozellemesi", None),
    ("oROlXejZWjU", HIST, "Aşıq Talıb", "+talib", "agir-serili", None),
    ("vG9CItI_aCw", TALK, "Aşıq Ağayar", "=agayar ~elesger", None, "Xatirələr, 1970-ci illərin sonu (təsvir)"),
    ("m72NjdVAV-M", OTHER, "Lilpar Cəmşidqızı", "~savad", None, "Aşıq Savadın «Olarmı» qoşması, qiraət (təsvir)"),
    ("V0xr6u5LKyw", HIST, "Aşıq Oruc Əhmədov", "+oruc", None, "27.12.1957"),
    # Aşıq Müseyib
    ("heYMotOU_Q8", HIST, "Aşıq Müseyib", "+museyib", "qaragoz", None),
    ("RHjVQRM0HUA", HIST, "Aşıq Müseyib", "+museyib", "goycegulu", None),
    ("-a4egBh22w0", TALK, "Aşıq Müseyib", "=museyib", None, None),
    # Aşıq Niftalı
    ("F9LwlnQ8SpY", HIST, "Aşıq Niftalı Süleymanov", "+niftali", None, None),
    ("_AG9R8MgLxs", HIST, "Aşıq Niftalı Süleymanov", "+niftali", None, None),
    ("ub9tq1AiRwc", HIST, "Aşıq Niftalı Süleymanov", "+niftali", None, None),
    # Aşıq İmran Həsənov
    ("XTQ8KlasKGk", HIST, "Aşıq İmran Həsənov", "+imran", "goycegulu", None),
    ("d5XHKTcvCxM", HIST, "Aşıq İmran Həsənov", "+imran", "imranin-divanisi", "Söz və bəstə: Aşıq İmran (başlıq)"),
    ("mFBNuG1hock", HIST, "Aşıq İmran Həsənov", "+imran", "imranin-divanisi", None),
    ("Mm-LyInG_d8", HIST, "Aşıq İmran Həsənov", "+imran", None, "Dastan"),
    ("KEfXiaxE0p0", TALK, "Aşıq İmran", "=imran", None, "Xatirələr"),
    ("GATO4M8JVMM", CONC, None, "~imran", None, "80 illik yubiley"),
    # Aşıq Hacı, Aşıq Nuriddin
    ("MrZsgtIX04Q", TV, "Aşıq Hacı Göyçəli", "=haci-goyceli", None, "«Yurd yeri» proqramı"),
    ("Y4l_mzO8Vc8", OTHER, "Aşıq Hacı Göyçəli", "+haci-goyceli", None, "«Qaytarma»: «Göyçə qaytarması» ilə eyni olduğu təsdiqlənməyib, hava bağlanmayıb"),
    ("VqbOt4elYS8", OTHER, "Aşıq Hacı, Aşıq Nuriddin", "+haci-goyceli +nuriddin", "agir-serili", None),
    ("AVV2YjRq1vY", OTHER, "Aşıq Hacı Göyçəli, Aşıq Nuriddin", "+haci-goyceli +nuriddin", None, "Dastan"),
    ("DlIR20DqJj4", TV, "Aşıq Nuriddin", "=nuriddin", None, "İTV, «Ozan məclisi», 02.12.2018"),
    ("xcmnoMcj_rY", OTHER, "Aşıq Nuriddin Daşkəndli", "+nuriddin", None, "1996"),
    # Aşıq Fətulla
    ("Xausf1_49kk", HIST, "Aşıq Fətulla", "+fetulla", "yungul-serili", "1973"),
    ("S51QLby4_HE", OTHER, "Aşıq Fətulla Göyçəli", "+fetulla", "goycegulu", "19.10.2012"),
    ("r_UXIW7FcbI", TV, "Aşıq Fətulla Göyçəli", "=fetulla", None, "«Musiqi xəzinəsi», 1-ci veriliş"),
    ("ZT4CwSErPmk", TV, "Aşıq Fətulla Göyçəli", "=fetulla", None, "«Musiqi xəzinəsi», 2-ci veriliş"),
    ("M5cRSVw-rt0", FILM, None, "~fetulla", None, "85 illik yubiley filmi, 2026"),
    # Murad Niyazlı
    ("ToGScDmeCxs", OTHER, "Aşıq Murad Niyazlı", "+murad-niyazli", "goycegulu", None),
    ("5A-R9z-Z3d4", OTHER, "Aşıq Murad Niyazlı", "+murad-niyazli", None, "Dastandan parça"),
    ("-YmtiqhEA5g", TALK, "Aşıq Murad Niyazlı", "=murad-niyazli", None, None),
    ("gSXvoN42JLA", CONC, None, "~murad-niyazli", None, "85 illik yubiley, 2018"),
    # Aşıq Bəhmən Ardanışlı, Bəhmən Göyçəli (1901–1976), Alqayıt
    ("USNJENFepjg", OTHER, "Aşıq Bəhmən Ardanışlı", "+behmen-ardanisli", None, None),
    ("foAMU8s6Z6A", TV, None, "~behmen-goyceli", None, "Azərbaycan radiosu, 20.10.2016; təsvirdə: Bəhmən Qarayev, 1901–1976"),
    ("FpVsxdzXxsE", OTHER, "Alqayıt Xəlilov", "=alqayit", None, "Təsvirdə: Alqayıt Bayram oğlu Xəlilov, 1939, Daşkənd"),
    ("-TEZlsRBgyA", TV, "Alqayıt", "=alqayit", None, "Burc FM"),
    # The tunes that no ashiq of the list plays above
    ("JaD513NnL-g", OTHER, "Aşıq Firudin Göyçəli", "", "ayaq-celili", None),
    ("U-n9CUOGAmY", OTHER, "Aşıq Rəfiqə Göyçəli", "", "ayaq-celili", None),
    ("awraZIhLyI4", TV, "Aşıq Samirə", "", "qemercan", "AzTV"),
    ("osxFqdtd3AM", OTHER, "Aşıq Solmaz Kosayeva", "", "susenberi", None),
    ("4eqS5ArbKe0", OTHER, "Aşıq Yaşar", "", "qaragoz", "Başlıqda: «Göyçə qaragözü»"),
    ("dDLFH-E2IDs", OTHER, "Nemət Qasımov", "~elesger", "goyce-gozellemesi", "Söz: Aşıq Ələsgər (başlıq)"),
    ("F152Mg9bNDg", OTHER, "Aşıq Elbrus, balabançı Elxan", "", "yungul-serili", "Başlıqda «Göyçə gözəlləməsi» ilə eyniləşdirilir: redaktor baxsın"),
    # The Göyçə tradition as a whole
    ("hX5OvRSWy1A", TV, "Aşıq Bəhmən Göyçəli (müasir ifaçı)", "", None, "Siyahıdakı Bəhmən Göyçəli (1901–1976) deyil"),
    ("S14DnCD_2x8", TV, None, "~haci-goyceli", None, "Azərbaycan radiosu, 18.06.2016 (təsvir)"),
    ("asGIP8dhVHY", TV, None, "", None, "AzTV"),
    ("HLPn_UTueWY", CONC, "Gədəbəy aşıqları", "~elesger", None, "Ələsgərin 175 illiyi, 1998"),
    ("7YJa43JgO2g", HIST, None, "", None, "Zod kəndi, 1975"),
    ("9yRkBAcAWLA", HIST, None, "", None, "1987"),
]
ROLE = {"+": "performed", "=": "featured", "~": "about"}


def oembed(vid):
    q = urllib.parse.urlencode({"url": "https://www.youtube.com/watch?v=" + vid, "format": "json"})
    for wait in (2, 5, 15):
        try:
            with urllib.request.urlopen("https://www.youtube.com/oembed?" + q, timeout=30) as r:
                return json.load(r), None
        except urllib.error.HTTPError as e:
            if e.code != 429 and e.code < 500:
                return None, e.code
        except OSError:
            pass
        time.sleep(wait)
    sys.exit("oEmbed does not answer for " + vid)


def main():
    first = json.loads((HERE / "youtube-goyce.json").read_text())["items"]
    old = {i["youtubeId"] for i in first}
    root = HERE.parent
    ashiqs = {a["id"] for a in json.loads((root / "wiki-goyce-ashiqs/data/ashiqs.json").read_text())}
    havas = {h["slug"]: h["name"] for h in json.loads((root / "goyce-elmi-irs/data/havas-goyce.json").read_text())}
    ids = [v[0] for v in V]
    assert len(ids) == len(set(ids)), "a video twice"
    items = []
    for vid, typ, who, links, hava, note in V:
        if vid in old:
            print("already in youtube-goyce.json:", vid)
            continue
        meta, err = oembed(vid)
        time.sleep(0.4)
        if err:
            print(f"left out {vid}: oEmbed {err}")
            continue
        assert "youtube.com/embed/" + vid in meta["html"], vid
        ls = [{"id": "ashiq-" + x[1:], "role": ROLE[x[0]]} for x in links.split()]
        assert all(x["id"] in ashiqs for x in ls), (vid, ls)
        items.append({
            "kind": "video", "source": "youtube", "youtubeId": vid, "sourceUrl": "https://www.youtube.com/watch?v=" + vid,
            "title": " ".join(meta["title"].split()), "type": typ, "performerName": who, "author": meta["author_name"], "ashiqLinks": ls,
            "havaSlug": hava, "havaName": havas[hava] if hava else None, "rights": "public", "license": "youtube-embed",
            "licenseNote": "Yalnız YouTube pleyeri ilə göstərilir, fayl köçürülmür.",
            "relevance": "goyce" if ls or hava not in ("susenberi", "qemercan") else "regional",
            "editorFlag": "Yoxlanılır", "note": note,
        })
    def about(i):
        return {x["id"] for x in i["ashiqLinks"]} | ({i["havaSlug"]} - {None})

    have, now, rest = set().union(*map(about, first)), [], list(items)
    while rest and len(first) + len(now) < PAGE:
        best = max(rest, key=lambda i: len(about(i) - have))
        rest.remove(best)
        now.append(best)
        have |= about(best)
    write(HERE / "youtube-goyce-2.json", now)
    write(HERE / "pending" / "youtube-goyce-3.json", rest)
    print(len(now), "now,", len(rest), "pending")


def write(path, items):
    path.parent.mkdir(exist_ok=True)
    path.write_text(json.dumps({
        "schema": "goyce-media-manifest/v1", "collected": COLLECTED, "collector": "Content agent",
        "rules": ["Yalnız YouTube-un öz pleyeri; heç nə endirilmir.",
                  "Aşıq və hava yalnız videonun başlığı və ya təsviri onları adla göstərəndə bağlanır; əlaqənin mənbəyi videonun özüdür."],
        "items": items}, ensure_ascii=False, indent=2) + "\n")


if __name__ == "__main__":
    main()
