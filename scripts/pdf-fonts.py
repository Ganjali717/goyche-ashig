#!/usr/bin/env python3
"""Puts the Inter faces of the site (latin, latin-ext, cyrillic) into one TTF
each for the PDF export: backend/internal/export/assets. Run after a change of
@fontsource/inter. Needs fonttools and brotli. The heading face for the link
pictures of ashiqs (backend/internal/sharecard) is put together the same way."""
import pathlib
import tempfile

from fontTools import merge, subset
from fontTools.ttLib import TTFont

ROOT = pathlib.Path(__file__).resolve().parent.parent
FROM = ROOT / 'frontend/node_modules/@fontsource/inter/files'
TO = ROOT / 'backend/internal/export/assets'

SERIF = ROOT / 'frontend/node_modules/@fontsource/cormorant-garamond/files'


def whole_face(files, to):
    parts, seen = [], set()
    with tempfile.TemporaryDirectory() as tmp:
        for n, file in enumerate(files):
            font = TTFont(file)
            font.flavor = None
            opts = subset.Options(layout_features=[], hinting=False, notdef_outline=True, glyph_names=False)
            cut = subset.Subsetter(opts)
            chars = set(font.getBestCmap()) - seen
            seen |= chars
            cut.populate(unicodes=chars)
            cut.subset(font)
            for t in ('GSUB', 'GPOS', 'GDEF', 'STAT', 'DSIG', 'meta'):
                if t in font:
                    del font[t]
            path = f'{tmp}/{n}.ttf'
            font.save(path)
            parts.append(path)
        merge.Merger().merge(parts).save(to)
    print(to.name, len(seen), 'characters', to.stat().st_size // 1024, 'KB')


for weight, name in ((400, 'regular'), (700, 'bold')):
    whole_face([FROM / f'inter-{s}-{weight}-normal.woff2' for s in ('latin', 'latin-ext', 'cyrillic')], TO / f'inter-{name}.ttf')
whole_face([SERIF / 'cormorant-garamond-latin-600-normal.woff2',
            ROOT / 'frontend/src/assets/fonts/cormorant-garamond-az-600-normal.woff2',
            SERIF / 'cormorant-garamond-latin-ext-600-normal.woff2',
            SERIF / 'cormorant-garamond-cyrillic-600-normal.woff2'], ROOT / 'backend/internal/sharecard/assets/serif.ttf')
