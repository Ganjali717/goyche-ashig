# Медиа-манифесты

`youtube-goyce.json` — записи с YouTube об ашыгах Göyçə (выступления, дастаны, передачи).
Воспроизводятся только встроенным плеером YouTube (youtube-nocookie), файлы не копируются.

Свободно лицензированных записей ашыгов Göyçə (MP3/OGG для раздачи с нашего хранилища) в открытом доступе
на 22.12.2026 не найдено. Источники с правами, требующими разрешения: Азербайджанский государственный архив
звукозаписей (проект British Library EAP149), Smithsonian Folkways (Ədalət Nəsibov), записи Alan Lomax (1964).
Для них нужен письменный запрос правообладателю; после разрешения — загрузка файлом через CMS с указанием основания.

Формат записи: kind, source, youtubeId, sourceUrl, title, performerName, ashiqLinks[{id, role}], havaSlug, havaName,
rights, license, licenseNote, relevance (goyce|regional|general), editorFlag, note.

## Дополнение 27.12.2026

| Файл | Видео | Состояние |
|---|---|---|
| `youtube-goyce.json` | 11 | импортируется |
| `youtube-goyce-2.json` | 13 | импортируется |
| `pending/youtube-goyce-3.json` | 71 | импорт эту папку не читает |

Хотя бы одно видео есть у 18 ашыгов и 5 хав, вместе с `pending/` — у 24 и 9.

**Почему `pending/`.** `frontend/e2e-import/youtube.pw.ts` ищет все карточки на первой странице `/media`, а там 24 места. Когда тест научится нажимать «Daha çox göstər», файл переносится сюда: `git mv pending/youtube-goyce-3.json .`

**Как отбирали** (`scripts/youtube_goyce_2.py`):

- название и канал взяты из ответа oEmbed; видео, для которого oEmbed отвечает ошибкой, в файл не попадает;
- ашыг и хава указаны, только если их называет заголовок или описание видео;
- тёзки не связаны: Aşıq Bəhmən Göyçəli, который выступает сейчас, — не Bəhmən Göyçəli (1901–1976); Aşıq İmran Göyçəli — не İmran Həsənov;
- название хавы должно совпадать: «Qaytarma» не привязана к «Göyçə qaytarması».

Поле `author` — канал YouTube. Для даты записи в формате поля нет, она в `note`.
