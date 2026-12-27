"""Checks the package without a network or a database: python3 check.py"""
import json
import pathlib
import re
import sys

DATA = pathlib.Path(__file__).resolve().parent.parent / "data"
ROOT = DATA.parent.parent
GENRES = {"qosma", "gerayli", "tecnis", "ustadname", "dodaqdeymez", "divani", "dastan", "diger"}
PD = {"ashiq-elesger", "ashiq-ali", "ashiq-allahverdi", "ashiq-miskin-abdal", "ashiq-musa", "ashiq-necef-daskendli", "ashiq-qurban", "ashiq-sair-almemmed"}


def main():
    pack = json.loads((DATA / "poems.json").read_text())
    held = json.loads((DATA / "held-back.json").read_text())["items"]
    existing = {x["id"] for x in json.loads((DATA.parent / "scripts/existing-poems.json").read_text())}
    ashiqs = {a["id"]: a for a in json.loads((ROOT / "wiki-goyce-ashiqs/data/ashiqs.json").read_text())}
    sources = {s["id"] for s in pack["sources"]}
    bad, ids, slugs = [], set(), set()
    for p in pack["items"]:
        text, who = p["text"]["published"], p["id"]
        rules = {
            "id twice": p["id"] in ids, "slug twice": p["slug"] in slugs, "id is not poem-<slug>": p["id"] != "poem-" + p["slug"],
            "slug": not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", p["slug"]), "exists flag": p["exists"] != (p["id"] in existing),
            "ashiq unknown": p["ashiqId"] not in ashiqs, "author not in the public domain": p["ashiqId"] not in PD or ashiqs[p["ashiqId"]]["deathYear"] > 1926,
            "genre": p["genre"] not in GENRES, "no title": not p["title"].strip(), "short text": len(text.split("\n")) < 8,
            "markup or Cyrillic": bool(re.search(r"[{}\[\]<>|*\u0400-\u04ff]", text + p["title"])),
            "no source": not (p["book"] or p["wikisource"]), "book without a page": bool(p["book"]) and not p["book"]["pages"],
            "book unknown": bool(p["book"]) and p["book"]["sourceId"] not in sources,
            "envelope": (p["rights"], p["workflow"], p["sourceStatus"], p["isSample"]) != ("open", "draft", "checking", False), "sample": "Nümunə" in p["title"],
        }
        bad += [f"{who}: {k}" for k, v in rules.items() if v]
        ids.add(p["id"])
        slugs.add(p["slug"])
    lost = existing - ids - {h.get("poemId") for h in held}
    bad += [f"{x}: neither a text nor a reason" for x in sorted(lost)]
    bad += [f"{h['title']}: held back, but has a text" for h in held if "text" in h]
    print(f"{len(pack['items'])} poems, {len(ids & existing)} of {len(existing)} known ones, {len(held)} held back, {len(bad)} problems")
    print("\n".join(bad))
    sys.exit(bool(bad))


if __name__ == "__main__":
    main()
