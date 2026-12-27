"""Builds data/poems.json and data/held-back.json (see ../README.md).

    python3 build.py CACHE

CACHE is a directory outside the repository with
    azws.xml.bz2      dumps.wikimedia.org/azwikisource/latest/…-pages-articles.xml.bz2
    books/<key>.txt   pdftotext -layout of the books in BOOKS (pages split by \\f)
    index/<id>.html   the pages existing-poems.json points at
The books and the index pages are read to compare, never copied: the text is
the one of az.wikisource, the page number the one of the printed book.
"""
import bz2
import collections
import html
import json
import pathlib
import re
import sys
import unicodedata
import xml.etree.ElementTree as ET

HERE = pathlib.Path(__file__).resolve().parent
DATA = HERE.parent / "data"
ACCESSED = "2026-12-27"
BOOKS = {
    "elesger2004": ("src-elesger-eserleri-2004", dict(title="Əsərləri", author="Aşıq Ələsgər", publisher="Şərq-Qərb", place="Bakı", year=2004, url="https://archive.org/details/AsiqElesgerEserleri")),
    "ustad1": ("src-goyce-ustadlari-1-2017", dict(title="Göyçə ustadları (antologiya), I hissə", author="Niftalı Göyçəli", publisher="Elm və təhsil", place="Bakı", year=2017, url="https://archive.org/details/GoyceUstadlariantologiya1")),
    "goyce2018": ("src-sazli-sozlu-goyce-2-2018", dict(title="Sazlı-sözlü Göyçə (II kitab)", author=None, publisher="Elm və təhsil", place="Bakı", year=2018, url="https://archive.org/details/SazliSozluGoyce2018")),
    "miskin2001": ("src-miskin-abdal-ismayilov-2001", dict(title="Miskin Abdal", author="Hüseyn İsmayılov", publisher="Səda", place="Bakı", year=2001, url="https://archive.org/details/huseyn-ismayilov-miskin-abdal-2001")),
    "muhit1997": ("src-xx-esr-goyce-asiq-muhiti-1997", dict(title="XX əsr Göyçə aşıq mühiti (1920–1950-ci illər)", author="Ziyəddin Məhərrəmov", publisher="Azərbaycan Ensiklopediyası NPB", place="Bakı", year=1997, url="https://archive.org/details/xx-esr-goyce-asig-muhiti")),
}
# Died before 1956: the life term (art. 25.1) is over. The sources of the years
# are in ../README.md. Those who died after 1926 are here by the decision of
# Ganjali (27.12.2026): the year of the first edition (art. 26.3) is not known.
ASHIQS = {
    "Aşıq Ələsgər": ("ashiq-elesger", 1926), "Aşıq Alı": ("ashiq-ali", 1911), "Ağ Aşıq": ("ashiq-allahverdi", 1860),
    "Ağ Aşıq Allahverdi": ("ashiq-allahverdi", 1860), "Miskin Abdal": ("ashiq-miskin-abdal", 1535), "Aşıq Musa": ("ashiq-musa", 1912),
    "Aşıq Nəcəf Daşkəndli": ("ashiq-necef-daskendli", 1919), "Şair Alməmməd": ("ashiq-sair-almemmed", 1868), "Aşıq Qurban": ("ashiq-qurban", 1915),
    "Çoban Məhəmməd": ("ashiq-coban-mehemmed", 1937), "Aşıq Şirin": ("ashiq-sirin", 1940), "Aşıq İslam": ("ashiq-islam-yarpizli", 1943),
    "Aşıq Əli Şairov": ("ashiq-eli-sairov", 1943), "Muxayıl Göyçəli": ("ashiq-muxayil-goyceli", 1944), "Aşıq İdris": ("ashiq-idris", 1945),
    "Aşıq Əsəd": ("ashiq-esed", 1951), "Əsəd Rzayev": ("ashiq-esed", 1951),
}
# Two poems of the index that az.wikisource lacks and the 2004 book has.
FROM_BOOK = {"poem-elesger-uzun-menden-niye-dondu": "Gəl, ey mehri-məhəbbətlim,", "poem-elesger-dusdu-qosayarpaq-qosma": "Sevdiciyim, hanı gözəllər xanı?"}
# Lost in 1932; by some accounts he died in Iran in the 1970s. No text.
UNKNOWN_DEATH = {"Növrəs İman": "ashiq-novres-iman", "Novrəs İman": "ashiq-novres-iman"}
RESEARCHER = "Araz Yaquboğlu"  # his articles quote the poems, he is not another author
SATIRE = {"Yahyoğlu"}  # not in the category on Wikisource
FORMS = [("dodaqdəyməz", "dodaqdeymez"), ("cığalı", "tecnis"), ("təcnis", "tecnis"), ("gəraylı", "gerayli"), ("divani", "divani"), ("ustadnamə", "ustadname"),
         ("müxəmməs", "diger"), ("qıfılbənd", "diger"), ("bağlama", "diger"), ("qəzəl", "diger"), ("bayatı", "diger"), ("həcv", "diger"), ("təsnif", "diger"), ("qoşma", "qosma")]
CYR = str.maketrans("аеосрхуіјһАЕОСРХУКМНВТІЈәӘөӨүҮкмт", "aeocpxyijhAEOCPXYKMHBTIJəƏöÖüÜkmt")
ASCII = str.maketrans("əıöüçşğ", "eioucsg")


def latin(s):
    """Cyrillic letters that look like Latin ones, left by old fonts."""
    return unicodedata.normalize("NFC", s.translate(CYR))


def lower(s):
    return s.replace("İ", "i").replace("I", "ı").lower()


def fold(s):
    return re.sub(r"[^a-zəöüğşç]+", " ", lower(latin(s)).replace("ı", "i")).strip()


def key(line):
    return fold(line).replace(" ", "")


def slugify(s):
    return re.sub(r"[^a-z0-9]+", "-", lower(latin(s)).translate(ASCII)).strip("-")


def pages(dump):
    for _, e in ET.iterparse(bz2.open(dump)):
        if not e.tag.endswith("}page"):
            continue
        q = e.tag[:-4]
        if e.find(q + "ns").text == "0" and e.find(q + "redirect") is None:
            r = e.find(q + "revision")
            yield dict(title=e.find(q + "title").text, rev=int(r.find(q + "id").text), text=r.find(q + "text").text or "")
        e.clear()


def header(t):
    m = re.search(r"\{\{\s*[Bb]aşlıq(.*?)\n\s*\}\}", t, re.S)
    out = {}
    for part in re.split(r"\n\s*\|", m.group(1)) if m else []:
        k, eq, v = part.partition("=")
        if eq:
            out[k.strip(" |\n")] = v.strip()
    return out


def plain(s):
    s = re.sub(r"\[\[(?:[^|\]]*\|)?([^\]]*)\]\]", r"\1", s)
    s = re.sub(r"\[https?://\S+\s+([^\]]*)\]", r"\1", s)
    return html.unescape(re.sub(r"'{2,}|<[^>]+>", "", s)).strip()


def body(t):
    """The one poem of the page, or None when the page has none or several."""
    found = re.findall(r"<poem[^>]*>(.*?)</poem>", t, re.S | re.I)
    if len(found) != 1:
        return None
    s = re.sub(r"<ref[^>/]*/>|<ref.*?</ref>", "", found[0], flags=re.S)
    s = re.sub(r"<br\s*/?>", "\n", s)
    s = re.sub(r"\{\{\s*(?:[Tt]ək hərf|[Tt]ooltip|[Ii]zah)\s*\|([^|}]*)[^}]*\}\}", r"\1", s)
    s = latin(plain(s)).replace("\u00a0", " ").replace("\u200b", "")
    s = re.sub(r"[*†‡§]|(?<=\w)\d+\b", "", s)  # footnote marks
    lines = [re.sub(r"[ \t]+", " ", x).strip().lstrip(":").strip() for x in s.split("\n")]
    return re.sub(r"\n{3,}", "\n\n", "\n".join(lines)).strip()


def keys(text):
    return [k for k in map(key, text.split("\n")) if len(k) > 8]


def book_index(cache):
    out = {}
    for b in BOOKS:
        at, printed = {}, []
        for i, page in enumerate((cache / "books" / (b + ".txt")).read_text().split("\f")):
            ls = [x.strip() for x in page.split("\n") if x.strip()]
            num = [int(m.group(1)) for x in ls[-3:] + ls[:3] if (m := re.fullmatch(r"[-–—_ ]*(\d{1,3})[-–—_ ]*", x))]
            printed.append(num[0] if num else None)
            for x in ls:
                if len(key(x)) > 8:
                    at.setdefault(key(x), []).append(i)
        out[b] = at, printed
    return out


def locate(text, books):
    """(share of the lines found together, book, first page, last page)."""
    ks, best = keys(text), None
    for b, (at, printed) in books.items():
        hits = collections.Counter(i for k in set(ks) for i in set(at.get(k, [])))
        if not hits:
            continue
        top = max(sorted(hits), key=lambda i: sum(hits[j] for j in (i, i + 1)))  # printed twice: the first place
        near = [i for i in hits if top - 1 <= i <= top + 3 and hits[i] >= 2] or [top]
        share = sum(any(i in near for i in at.get(k, [])) for k in ks) / len(ks)
        if best is None or share > best[0] + 1e-9:
            best = share, b, printed[min(near)], printed[max(near)]
    return best


def from_book(first, cache):
    """A poem that is only in the 2004 book: from its first line to the next heading."""
    out, at, last = [], None, None
    for i, page in enumerate((cache / "books" / "elesger2004.txt").read_text().split("\f")):
        for x in page.split("\n"):
            x = latin(x.strip())
            if at is None and key(x) != key(first):
                continue
            if "Milli Kitabxana" in x or re.fullmatch(r"[-–—_ ]*\d+[-–—_ ]*", x):
                continue
            if at is not None and x and x == x.replace("i", "İ").upper():
                return "\n".join(out).strip(), at, last
            at = i if at is None else at
            last = i if x else last
            if x or (out and out[-1]):
                out.append(re.sub(r"\s+", " ", x))
    raise SystemExit("not in the book: " + first)


def cited(h, t):
    """The book the Wikisource page itself names, as words."""
    raw = h.get("mənbə") or (h["qeydlər"] if "ənbə" in h.get("qeydlər", "") else "")
    if not raw and (m := re.search(r"==\s*(?:Mənbə|Xarici keçidlər)\s*==\s*(.*?)(?:\n==|\n\[\[Kat|\Z)", t, re.S)):
        raw = m.group(1)
    if m := re.search(r"\{\{\s*cite[^|]*\|(.*?)\}\}", raw, re.S):
        c = {k.strip(): v.strip() for k, _, v in (x.partition("=") for x in m.group(1).split("|"))}
        words = [c.get("author"), c.get("title", "").strip('"'), c.get("location"), (c.get("publisher") or "").strip('"'), c.get("date") or c.get("year"), c.get("pages") or c.get("page")]
        return ". ".join(latin(plain(w)) for w in words if w) or None
    s = re.sub(r"^\**\s*(?:Mənbə:)?\s*", "", latin(plain(raw)))
    return re.sub(r"\s+", " ", s) or None


def basis(died):
    if died > 1926:
        end = {0: "cı", 3: "cü", 4: "cü"}.get(died % 10, "ci")
        return f"Müəllif {died}-{end} ildə vəfat edib, 70 il keçib (115-IQ saylı Qanun, m. 25.1). İlk nəşrin ili bilinmir (m. 26.3). Dərc qərarı: layihənin sahibi, 27.12.2026"
    return f"İctimai varidat: müəllif {died}-ci ildə vəfat edib (115-IQ saylı Qanun, m. 25.1, 26.3, 27)"


def singular(folder):
    return re.sub(r"l[aə]r$", "", folder).replace("-", " ")


def main(cache):
    all_pages = {p["title"]: p for p in pages(cache / "azws.xml.bz2")}
    books = book_index(cache)
    lines = collections.defaultdict(set)
    info = {}
    for t, p in all_pages.items():
        h = header(p["text"])
        who = plain(h.get("müəllif") or h.get("keçidsiz müəllif") or "").removeprefix("Müəllif:")
        cats = [lower(c) for c in re.findall(r"\[\[\s*Kateqoriya:([^\]|]+)", p["text"])]
        info[t] = dict(h=h, who=who, cats=cats, body=body(p["text"]))
        for k in set(keys(info[t]["body"] or "")):
            if len(k) > 14:
                lines[k].add(t)

    def prose(t):
        c = " ".join(info[t]["cats"])
        return "dastan" in c or "rəvayət" in c or "deyişmə" in c or "deyişmə" in t

    def shared_with_others(t):
        me = ASHIQS[info[t]["who"]][0]
        mine = {k for k in keys(info[t]["body"]) if len(k) > 14}
        c = collections.Counter(o for k in mine for o in lines[k] if o != t and not prose(o) and ASHIQS.get(info[o]["who"], (info[o]["who"],))[0] != me and info[o]["who"] not in ("", RESEARCHER))
        return [f"{o} ({info[o]['who']})" for o, n in sorted(c.items()) if n >= 3 and n / len(mine) >= .25]

    held, poems, used = [], [], {}

    def hold(why, title, ashiq, page=None, **more):
        held.append(dict(reason=why, title=title, ashiqId=ashiq, wikisource=f"https://az.wikisource.org/wiki/{page.replace(' ', '_')}" if page else None, **more))

    def record(t, ident, slug, title, genre, form, exists, extra):
        p, i = all_pages[t], info[t]
        ashiq, died = ASHIQS[i["who"]]
        where = locate(i["body"], books)
        ok = where and where[0] >= .5
        src = None
        if ok:
            sid, meta = BOOKS[where[1]]
            a, b = where[2], where[3]
            src = dict(sourceId=sid, **meta, pages=None if a is None else str(a) if b in (a, None) else f"{a}–{b}", linesFound=round(where[0], 2))
        flags = list(extra)
        cite = cited(i["h"], p["text"])
        if not ok:
            flags.append("kitabla-tutuşdurulmayıb" if cite else "yalnız-vikimənbə")
        if "həcv" in " ".join(i["cats"]) or t in SATIRE:
            flags.append("həcv")
        poems.append(dict(
            id=ident, slug=slug, exists=exists, title=title, ashiqId=ashiq, genre=genre, form=form,
            text=dict(original=None, transcription=None, normalized=None, published=i["body"], variants=[]),
            book=src, citedByWikisource=cite,
            wikisource=dict(title=t, url=f"https://az.wikisource.org/w/index.php?oldid={p['rev']}", revid=p["rev"], accessed=ACCESSED),
            rights="open", rightsBasis=basis(died),
            workflow="draft", sourceStatus="checking", isSample=False, flags=flags))
        used[t] = ident

    # 1. The poems the site has without a text.
    mine = [t for t, i in info.items() if i["who"] == "Aşıq Ələsgər" and i["body"]]
    existing = json.loads((HERE / "existing-poems.json").read_text())
    for x in existing:
        f = cache / "index" / (x["id"] + ".html")
        if x["genre"] == "dastan":
            hold("dastan-rəvayət: nəsr hissəsi toplayıcının və söyləyicinindir, müəllifi və ilk nəşri aydın deyil", x["title"], "ashiq-elesger", poemId=x["id"])
            continue
        there = set()
        if f.exists():
            raw = html.unescape(re.sub(r"<[^>]+>", "\n", re.sub(r"<(script|style).*?</\1>", "", f.read_text(errors="replace"), flags=re.S)))
            there = set(keys(raw))
        score = {t: sum(k in there for k in set(keys(info[t]["body"]))) / max(1, len(set(keys(info[t]["body"])))) for t in mine if t not in used and not prose(t)}
        t = max(score, key=score.get)
        twin = next((ident for u, ident in used.items() if len(there) and sum(k in there for k in set(keys(info[u]["body"]))) / len(set(keys(info[u]["body"]))) >= .8), None)
        if score[t] < .4 and twin:
            hold("indeksdə eyni şeir ikinci dəfə yazılıb: " + twin, x["title"], "ashiq-elesger", poemId=x["id"])
            continue
        if score[t] < .4 and x["id"] in FROM_BOOK:
            text, a, b = from_book(FROM_BOOK[x["id"]], cache)
            assert sum(k in there for k in set(keys(text))) / len(set(keys(text))) >= .8, x["id"]
            printed = books["elesger2004"][1]
            sid, meta = BOOKS["elesger2004"]
            poems.append(dict(
                id=x["id"], slug=x["id"].removeprefix("poem-"), exists=True, title=latin(x["title"]), ashiqId="ashiq-elesger", genre=x["genre"], form=singular(x["folder"]),
                text=dict(original=None, transcription=None, normalized=None, published=text, variants=[]),
                book=dict(sourceId=sid, **meta, pages=str(printed[a]) if a == b else f"{printed[a]}–{printed[b]}", linesFound=1.0),
                citedByWikisource=None, wikisource=None, rights="open", rightsBasis=basis(1926),
                workflow="draft", sourceStatus="checking", isSample=False, flags=[]))
            continue
        if score[t] < .4:
            hold("mətn tapılmadı", x["title"], "ashiq-elesger", poemId=x["id"], best=f"{t}: {score[t]:.2f}")
            continue
        others = shared_with_others(t)
        extra = ["müəllifliyi-yoxla: " + "; ".join(others)] if others else []
        record(t, x["id"], x["id"].removeprefix("poem-"), latin(x["title"]), x["genre"], singular(x["folder"]), True, extra)

    # 2. Poems the site does not have.
    slugs = {p["slug"] for p in poems} | {x["id"].removeprefix("poem-") for x in existing}
    seen = [(set(keys(p["text"]["published"])), p["id"]) for p in poems]
    order = sorted((t for t, i in info.items() if i["who"] in ASHIQS and t not in used), key=lambda t: (ASHIQS[info[t]["who"]][1] > 1926, -(locate(info[t]["body"], books) or [0])[0] if info[t]["body"] else 0, t))
    for t in order:
        i = info[t]
        ashiq = ASHIQS[i["who"]][0]
        t2 = re.sub(r" — (?:" + "|".join(ASHIQS) + r")\)$", ")", t)
        name = latin(re.sub(r"\s*\((?:[^()]*, )?(?:" + "|".join(ASHIQS) + r"|Aşıq Nəcəf|Şair Məhəmməd|Daşkəndli Aşıq Nəcəf|qoşma|gəraylı|divani|müxəmməs|təcnis)\)$", "", t2))
        if prose(t):
            hold("dastan, rəvayət və ya deyişmə: tək müəllifi yoxdur", name, ashiq, t)
            continue
        if not i["body"]:
            hold("səhifədə bir neçə variant var", name, ashiq, t)
            continue
        if re.search(r"\{\{\s*tamamlanma", all_pages[t]["text"]) or len(keys(i["body"])) < 8:
            hold("mətn yarımçıqdır", name, ashiq, t)
            continue
        if re.search(r"[{}\[\]<>|]|==", i["body"]):
            hold("mətndə viki nişanları qalıb", name, ashiq, t)
            continue
        if others := shared_with_others(t):
            hold("eyni mətn başqa aşığın adına da yazılıb: " + "; ".join(others), name, ashiq, t)
            continue
        ks = set(keys(i["body"]))
        if twin := next((ident for s, ident in seen if len(ks & s) / len(ks) >= .5), None):
            hold("bu mətnin başqa variantı artıq var: " + twin, name, ashiq, t)
            continue
        cats = " ".join(i["cats"])
        form, genre = next(((w, g) for w, g in FORMS if w in cats), (None, "diger"))
        first = next(x for x in i["body"].split("\n") if x)
        if any(p["ashiqId"] == ashiq and fold(p["title"]) == fold(name) for p in poems) and "(" not in name:
            name = f"{name} ({first.rstrip('.,;:!?')})"
        base = slugify(ashiq.removeprefix("ashiq-") + " " + name)[:70].strip("-")
        slug, n = base, 1
        while slug in slugs:
            n += 1
            slug = f"{base}-{n}"
        slugs.add(slug)
        record(t, "poem-" + slug, slug, name, genre, form, False, [])
        seen.append((ks, "poem-" + slug))

    # 3. The year of the death is not known: names only, no text.
    for t, i in info.items():
        if i["who"] in UNKNOWN_DEATH and i["body"]:
            hold("hüquq: müəllif 1932-ci ildə itkin düşüb, vəfat ili bilinmir (bəzi məlumatlara görə, 1970-ci illər)", latin(t), UNKNOWN_DEATH[i["who"]], t)

    DATA.mkdir(exist_ok=True)
    head = dict(collected=ACCESSED, collector="Content agent", dump="azwikisource 2026-12-01")
    (DATA / "poems.json").write_text(json.dumps(dict(schema="goyce-poems/v1", **head, sources=[dict(id=s, **m) for s, m in BOOKS.values() if any(p["book"] and p["book"]["sourceId"] == s for p in poems)], items=poems), ensure_ascii=False, indent=1) + "\n")
    (DATA / "held-back.json").write_text(json.dumps(dict(schema="goyce-held-back/v1", **head, items=held), ensure_ascii=False, indent=1) + "\n")
    print("existing with text", sum(p["exists"] for p in poems), "of", len(existing), "| new", sum(not p["exists"] for p in poems), "| held back", len(held))


if __name__ == "__main__":
    main(pathlib.Path(sys.argv[1]))
