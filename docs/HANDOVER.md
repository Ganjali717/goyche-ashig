# Передача проекта

Для того, кто будет сопровождать портал. Состояние на 27.12.2026.

**Сейчас:** сайт `https://goycheashig.az` открыт, выпуск `v1.0.2`. Опубликовано: 42 ашыга, 23 хавы, 658 стихов, 526 книг и статей, 101 медиа (аудио, видео, YouTube), 94 места, исторические фото. Бэкап базы проверен восстановлением 27.12.2026. Как пользоваться админкой: [`OWNER-GUIDE.md`](OWNER-GUIDE.md) и [PDF](OWNER-GUIDE.pdf). Что ждёт редакцию: [`OPEN-CONTENT.md`](OPEN-CONTENT.md).

Паролей, адресов серверов и почты здесь нет: репозиторий публичный.

## 1. Архитектура

```mermaid
flowchart LR
  V[Посетитель] -->|goycheashig.az| CF
  E[Редактор] -->|/cms: код на почту, пароль, 2FA| CF
  subgraph Cloudflare
    CF[DNS, защита, Access, Turnstile]
    MW[Worker goyce-media<br/>файлы «только на портале»]
    ML[Worker goyce-mail<br/>письма редакторам]
    R2[(R2: открытые, закрытые,<br/>оригиналы, карантин)]
  end
  subgraph Сервер Hetzner
    T[cloudflared → Caddy] --> API[api: сайт, админка, API]
    API --> DB[(PostgreSQL)]
    W[media-worker, ClamAV, ffmpeg]
  end
  CF ==>|туннель, портов наружу нет| T
  V -->|cdn.goycheashig.az| R2
  V -->|media.goycheashig.az| MW --> R2
  API -->|подпись HMAC| ML
  API & W --> R2
  W --> DB
  DB & R2 -.->|каждую ночь| BK[(R2 goyce-backup<br/>бэкапы, зашифрованы)]
  GH[GitHub: код, проверки, образы] -->|деплой через Tailscale| API
```

- **Один сервис `api`** отдаёт сайт, админку `/cms` и API. Go 1.26, PostgreSQL 18, React 18.
- **Путь файла:** браузер → карантин → антивирус → перекодирование → открытый или закрытый бакет. Файл с ограниченным доступом публичной копии не получает.
- **Права** проверяет сервер на каждый запрос, каждое изменение пишется в журнал.

Подробно: `ARCHITECTURE.md`, `SECURITY.md`, `api/openapi.yaml`.

## 2. Где что живёт

| Что | Где | Как попасть |
|---|---|---|
| Сайт, админка, база (prod и staging) | сервер Hetzner, контейнеры `goyce-prod` и `goyce-staging` | SSH только через Tailscale |
| Фото, аудио, видео, PDF | Cloudflare R2: `goyce-public`, `goyce-protected`, `goyce-masters`, `goyce-quarantine`; у staging такие же с `-staging` | Cloudflare → R2 |
| Домен, туннель, защита, вход в `/cms` | Cloudflare, зона `goycheashig.az` и Zero Trust | Cloudflare |
| Письма редакторам | Worker `goyce-mail` | Cloudflare → Workers |
| Посещаемость | Cloudflare Web Analytics, без cookies; в `/cms` не работает | Cloudflare → Web Analytics |
| Код, проверки, образы, выпуск | GitHub: `Ganjali717/goyche-ashig`, Actions, Packages | GitHub |
| Секреты | на сервере в `/etc/goyce/`, в GitHub Secrets, в менеджере паролей владельца | `goyce-set-secret`, скрытый ввод |
| Бэкапы | сервер (14 последних) и Cloudflare R2, бакет `goyce-backup` | §5 |

**Staging** (`staging.goycheashig.az`) — копия для проверки изменений. Закрыта от поисковиков.

## 3. Аккаунты и владельцы

Сейчас всё оформлено на Ganjali. При передаче для каждой строки решите: **передать владение** или **оставить на Ganjali по договору**.

| Аккаунт | Зачем | Владелец сейчас | Как передать |
|---|---|---|---|
| Регистратор домена `.az` | адрес сайта | Ganjali (уточнить) | сменить владельца у регистратора |
| Cloudflare | DNS, R2 (медиа и бэкапы), почта, вход в админку; привязана карта | Ganjali | пригласить заказчика в Members → Super Administrator, сменить карту |
| Hetzner Cloud | сервер; привязана карта | Ganjali | передать проект или сменить платёжные данные |
| GitHub | код и выпуск | Ganjali | Settings → Transfer ownership; потом проверить адреса образов, секреты и Environments |
| Tailscale | доступ к серверу и деплой | Ganjali | добавить пользователя, выпустить новый OAuth-ключ |
| Админка портала | главный администратор | Ganjali | создать двух главных администраторов у заказчика |

На всех аккаунтах должна быть двухфакторная защита, коды восстановления хранит владелец. **После передачи смените секреты:** токены Cloudflare и R2, ключи деплоя, HMAC почты и медиа, пароль restic.

## 4. Расходы

| | В месяц | Примечание |
|---|---|---|
| Сервер Hetzner (4 ГБ, Фалькенштейн) | ≈ €6–8 ≈ 11–15 ₼ | точная сумма — в счёте Hetzner; публичный IPv4 может считаться отдельно |
| Домен `.az` | ≈ 4–5 ₼ | платится раз в год, 45–60 ₼ |
| Cloudflare R2 (медиа и бэкапы) | 0–1 ₼ | 10 ГБ бесплатно на всё; сейчас занято ≈ 1 ГБ |
| Остальное: Cloudflare, Access, Workers, GitHub, Tailscale | 0 | бесплатные тарифы |
| **Итого** | **≈ 15–18 ₼** | **≈ 178–219 ₼ в год** |

Цены декабря 2026 без НДС, расчёт в `infra/PLAN.md` §6. **Растут расходы** в основном от видео: каждые 100 ГБ сверх бесплатных — около $1,5 в месяц в R2 ($0,015 за ГБ; для новых подписок с 2027 года $0,0185). Проверяйте счета раз в месяц.

Ограничения бесплатных тарифов: письма доходят только на адреса, подтверждённые в Cloudflare; Workers — 100 000 запросов в сутки (`infra/runbook-media-quota.md`).

## 5. Бэкапы и восстановление

Настраивает Infra (PR #279), инструкция — `infra/runbook-backup.md`.

| Что | Когда | Где |
|---|---|---|
| База prod и staging, сразу с проверкой восстановления | каждую ночь | сервер, 14 последних |
| Копия этих дампов, зашифрована (restic) | каждую ночь | R2 `goyce-backup`: 14 дней, 8 недель, 12 месяцев |
| Оригиналы медиа | каждую ночь, без удаления | R2 `goyce-backup` |
| Проверка: последний дамп восстанавливается из копии | каждое воскресенье | — |
| Проверка места на диске | каждую ночь | `disk` в `status`; при > 80 % — `DISK WARNING` |

- **Состояние:** `ssh goyce-prod 'sudo /usr/local/sbin/goyce-backup status'`. Смотрите раз в месяц, строка `verify` должна быть свежей.
- **Восстановить базу или файлы:** раздел «Восстановление» в `infra/runbook-backup.md`. Делает администратор сервера.
- **Пароль restic** хранит владелец в менеджере паролей. Без него копии не прочитать.
- **Компромисс:** медиа и бэкапы лежат в одном аккаунте Cloudflare (решение Ganjali 27.12, бесплатно). Если доступ к аккаунту пропадёт, пропадут оба. Переезд к другому провайдеру — смена пяти значений в `goyce-set-secret backup` и `goyce-backup init`.

В админке есть своя страховка: версии и корзина на 30 дней. Бэкап она не заменяет.

> **Проверено 27.12.2026:** `offsite OK`, `masters OK`, `verify OK — restored prod dump from off-site; counts equal`.

## 6. Как обновлять

1. Изменение делается в ветке, PR проходит все проверки, его мержат в `main`.
2. **Staging** обновляется сам через несколько минут. Проверьте там.
3. **Prod:** тег `vX.Y.Z` на `main` → дождаться проверок → Actions → **deploy-prod** → выбрать тег → подтвердить.
4. Если менялись письма или файлы Worker'ов: с того же тега **deploy-mail-worker** и **deploy-worker**.
5. **Откат:** deploy-prod с предыдущего тега. Миграции базы назад не откатываются, поэтому пишутся совместимыми на один выпуск.

Первый запуск prod и перенос данных: `infra/runbook-prod-launch.md` (PR #280). Подробности: `infra/runbook-deploy.md`, сервер с нуля — `infra/runbook-server.md`, бакеты — `infra/runbook-r2-setup.md`.

**Что готово к публикации** (только отчёт, работает на обеих средах):

```bash
ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy staging api content ready --dry-run'
```

**Источники импортированных записей** (только staging). Данные `research/` есть лишь в контейнере `import`, поэтому команда длиннее. Сначала с `--dry-run`, потом та же без него:

```bash
ssh goyce-prod 'cd / && sudo -u deploy bash -s -- --dry-run' <<'SH'
set -eu
cd /opt/goyce/deploy/staging
sha=$(sed -n 's/^sha=//p' current); rel=/opt/goyce/deploy/releases/$sha
docker compose -p goyce-staging -f "$rel/infra/compose/compose.yml" \
  --env-file "$rel/infra/compose/env/staging.env" --env-file /etc/goyce/staging/db.env \
  --env-file "images.$sha.env" run --rm import research sources "$@" </dev/null
SH
```

**Координаты мест** из тех же данных — та же команда, в предпоследней строке `research coordinates` вместо `research sources`. Место, где координаты поставил или снял редактор, она не трогает.

**Новые записи на prod.** Когда на prod уже работают редакторы, `goyce-promote-content` не запустится. Новое переносит пара команд: staging отдаёт записи, prod берёт только те, которых у него нет, вместе с источниками, связями и метками. Что на prod уже есть или удалено редактором, не меняется. Всё в одной транзакции.

Сначала посмотреть, ничего не меняя:

```bash
ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy staging api content pack | sudo -u deploy /usr/local/sbin/goyce-deploy prod api content add --dry-run --poem-texts'
```

Потом с бэкапом:

```bash
ssh goyce-prod 'cd / && sudo /usr/local/sbin/goyce-db-backup prod && sudo -u deploy /usr/local/sbin/goyce-deploy staging api content pack | sudo -u deploy /usr/local/sbin/goyce-deploy prod api content add --poem-texts'
```

- **На обеих средах должен стоять один релиз.** Иначе команда откажется.
- **Статус переносится:** опубликованное на staging сразу появится на сайте. Сколько таких, видно в столбце «of them published». С `--as-drafts` всё придёт черновиками.
- `--poem-texts` даёт текст стихам, которые на prod есть только заголовком, если их не трогал редактор и они не опубликованы. Без него существующие записи не меняются совсем.
- Запись с файлом, которого ещё нет в хранилище prod, останется в стороне. Команда напишет путь к файлу: его копирует Infra, потом запуск повторяется. Видео с YouTube это не касается.

**Портреты ашыгов.** Кадры 4:5 worker делает сам: после выбора фото, после правки фокуса, после смены прав. Команда показывает, у кого фото, у кого заглушка и где не нашлось лицо. Она ничего не меняет:

```bash
ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy staging api media portraits --dry-run'
ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy prod api media portraits --dry-run'
```

Собрать все кадры заново (по одному, в очереди; старые видны, пока не готовы новые):

```bash
ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy staging api media portraits --all'
ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy prod api media portraits --all'
```

После правки рисунка заглушки или цветов: `node scripts/share-card.mjs` обновит фон картинок для мессенджеров.

**Раз в месяц:** обновления безопасности (Dependabot в GitHub), `goyce-backup status` (все строки OK, `verify` не старше недели), счета Hetzner и Cloudflare.

**Главный администратор** создаётся только на сервере, пароль вводится скрыто:

```bash
ssh -t goyce-prod 'cd / && sudo docker compose -p goyce-prod exec api /usr/local/bin/api user create --email <адрес> --role super_admin'
```

## 7. Если что-то сломалось

| Что | Куда смотреть |
|---|---|
| Сайт не открывается | `https://goycheashig.az/api/v1/health` (жив) и `/api/v1/ready` (есть база); затем `sudo docker logs --tail 100 goyce-prod-api-1` |
| Что запущено | `sudo -u deploy /usr/local/sbin/goyce-deploy prod status` |
| Редактор не может войти | Access → политика `goyce — editors`; затем админка → Komanda |
| Письма не приходят | админка → Ayarlar → Audit tarixçəsi: «Məktub göndərilmədi» и причина |
| Файл завис на «Yoxlanılır» | `sudo docker logs --tail 100 goyce-prod-media-worker-1` |
| Кто что менял | админка → Ayarlar → Audit tarixçəsi |

## 8. Контакты

Имена и телефоны впишите в копию для заказчика, **не в репозиторий**.

| Кто | За что отвечает |
|---|---|
| Ganjali İmanov, разработчик | код, выпуск, аккаунты |
| Главный администратор портала (заказчик) | редакторы, содержание, права на материалы |
| Второй главный администратор | сбросить 2FA первому |
| Поддержка Hetzner, Cloudflare, регистратора | через их личный кабинет |

## 9. Запустить у себя

`MORNING.md`, раздел 1: клон, `scripts/dev-env`, `docker compose up -d`, сайт на `http://localhost:8080`.

| Проверка | Команда |
|---|---|
| Go | `cd backend && go test ./...` |
| PostgreSQL | `scripts/test-pg.sh` |
| Сайт: типы, стиль, unit | `cd frontend && npx tsc -b && npx eslint . && npx vitest run` |
| Браузер, API подменён | `cd frontend && npx playwright test` |
| Браузер, настоящий сервер | `scripts/e2e-cms.sh` (нужна пустая база) |
| Размер JS | `node frontend/scripts/check-bundle.mjs` |

Всё это идёт и в CI. Мержит в `main` только Ganjali или EM.

## 10. Почта

### Почта через Cloudflare (`goyce-mail`)

Решение Ganjali 25.12: бесплатный тариф Cloudflare. Письма доходят **только на адреса, подтверждённые** в Cloudflare → Email → Email Routing → Destination addresses.

Как устроено: `api` сообщает только, какое из трёх писем кому отправить, и подписывает запрос (HMAC, время, одноразовый номер). Письма: «новый пароль», «пароль изменён» и «2FA сброшена». Worker `goyce-mail` проверяет подпись, отклоняет запросы старше 5 минут и повторы, сам собирает письмо (HTML и текст) и отправляет его со служебного адреса домена. Чужой текст или ссылку через него отправить нельзя. Код и тесты: `infra/cloudflare/mail-worker`.

Слова писем лежат в `backend/internal/cms/letters.json`, копия — в `infra/cloudflare/mail-worker/src/letters.json`; тест не даёт им разойтись. Письма на азербайджанском, как и сама CMS; тексты на английском и русском готовы. Картинка в шапке — `/brand/mail-logo.png` на нашем сайте.

**`api` и Worker обновляются вместе.** Пока одна сторона старая, письма не уходят («Məktub göndərilmədi» в журнале). Staging обновляет обе сам, на prod запустите `deploy-mail-worker` с того же тега, что и сайт.

Включить на среде (staging уже включён, для prod — `infra/runbook-prod-launch.md`):

1. Права токена `CF_WORKERS_TOKEN`: Account → Workers Scripts → Edit; Zone `goycheashig.az` → Workers Routes → Edit. Это те же права, с которыми выкатывается `goyce-media`. Нужно ли отдельное право для привязки `send_email`, до первого деплоя не проверено: если он ответит `Authentication error`, добавьте Account → Email Sending → Edit.
2. Создайте секрет и положите одно и то же значение в GitHub и на сервер. На экран он не выводится:

   ```bash
   S=$(openssl rand 32 | basenc --base64url | tr -d '=\n')
   printf '%s' "$S" | gh secret set MAIL_HMAC_SECRET_STAGING --repo Ganjali717/goyche-ashig
   printf '%s\n' "$S" | ssh goyce-prod 'sudo /usr/local/sbin/goyce-set-secret staging MAIL_HMAC_SECRET'; unset S
   ```

   Для prod: `MAIL_HMAC_SECRET_PROD` и `goyce-set-secret prod`, значение другое.
3. Worker staging выкатывается сам при push в `main` (`deploy-mail-worker`). Если он прошёл раньше, чем появился секрет, нажмите в этом запуске **Re-run all jobs**. Prod — Run workflow с тега `vX.Y.Z`.
4. **После** деплоя Worker'а задайте тем же `goyce-set-secret`: `MAIL_WORKER_URL` = `https://mailer-staging.goycheashig.az` (prod: `https://mailer.goycheashig.az`), затем `MAIL_DRIVER` = `cloudflare-worker`, и повторите деплой сайта. Без адреса или секрета `api` с этим драйвером не запустится и напишет почему.
5. Проверьте: `/cms/login` → «Şifrəni unutmusunuz?». Итог виден в журнале CMS: «Məktub göndərildi», «Məktub getmədi: e-poçt Cloudflare-də təsdiqlənməyib» или «Məktub göndərilmədi» с причиной.

Через SMTP уходят те же письма, но только текстом, без оформления.

### Почта (SMTP)

Нужна для «Şifrəni unutmusunuz?» и уведомлений о смене пароля и сбросе 2FA. Без неё всё остальное работает, а страница восстановления просит обратиться к главному администратору.

| Переменная | Значение |
|---|---|
| `SMTP_HOST` | сервер почты |
| `SMTP_PORT` | `587` (STARTTLS, по умолчанию) или `465` (TLS). Без шифрования письма не отправляются |
| `SMTP_USER` | логин |
| `SMTP_PASS` | пароль, **только через `goyce-set-secret`** |
| `MAIL_FROM` | `Göyçə Aşıq Məktəbi <адрес@домен>` |

1. Выберите почтового провайдера и создайте у него пароль для отправки.
2. Настройте в DNS записи SPF, DKIM и DMARC, которые он даст. Без них письма попадут в спам.
3. Задайте переменные контейнеру `api` и перезапустите его. Неверный `MAIL_FROM` или порт остановит запуск с понятной ошибкой.
4. Проверьте: `/cms/login` → «Şifrəni unutmusunuz?» → письмо приходит. Если нет, в логе `api` ищите `password reset not sent`.

В разработке письма не уходят, а пишутся в лог `api`.

## 11. Известные ограничения

- **Публикация.** Новые материалы приходят черновиками; prod показывает только опубликованное. Опубликовать всё готовое сразу: админка → Materiallar → «Dərcə hazır olanlar». Сколько готово и чего не хватает: `api content ready`. Работа редакции: `OPEN-CONTENT.md`.
- **Tarixi fotoşəkillər.** Подписи и состав этой страницы в админке не меняются, только в данных.
- **Карта.** На телефоне сначала картинка, живая карта открывается касанием. На настоящих телефонах и в Safari не проверено, как и 3D-модели.
- **Письма** только трёх видов и на азербайджанском, как сама админка. Приглашения и новые обращения писем не присылают.
- **Звук саза, балабана, зурны, нагары** не сделан: нет источника.
- **Переводы интерфейса** на английский и русский сделаны машиной, их нужно вычитать.
- **Из админки не меняются** название портала, логотип и favicon.
- **Скорость** измерена на своём компьютере (`quality/LIGHTHOUSE.md`), не на prod.

- **Права на тексты.** Стихи с полным текстом — только авторов, умерших до 1956 года (ст. 25.1 Закона АР № 115-IQ, 70 лет). У ашыгов, умерших позже (Növrəs İman и ещё 20), тексты не публикуются без согласия наследников. Жалобы правообладателей приходят через форму «Hüquqi müraciət».
- **Сатирические стихи (`həcv`, 17)** публикуются только вручную, по одному.
- **Ещё не сделано редакцией** (подробно в `OPEN-CONTENT.md`): контакты на странице «Əlaqə», координаты 38 сёл, тексты 14 стихов, вычитка переводов, портреты (фото есть у 6 ашыгов из 42, у остальных заглушка).

Решения и отступления от макетов: `em/PROGRESS.md`, `em/DECISIONS.md`.

## 12. Где что менять

| Задача | Файл |
|---|---|
| Тексты сайта | `frontend/src/i18n/az.ts`, `en.ts`, `ru.ts`; админка — `azCms.ts` |
| Цвета, отступы | `frontend/src/styles/tokens.css` |
| Название, домен | `frontend/src/config/brand.ts` |
| Поля типа | `backend/internal/domain/content.go`, миграция, `frontend/src/features/cms/model.ts` |
| Что обязательно для публикации | `backend/internal/cms/completeness.go` |
| Права ролей | `backend/internal/cms/roles.go` и тест матрицы |
| Новая страница сайта | `frontend/src/app/routes.tsx` **и** `backend/cmd/api/web.go`: иначе она ответит 404 поисковику |

## 13. Карта Göyçə

- Сёла берутся из базы (широта и долгота в редакторе места), остальное — готовые файлы в `assets/map/`.
- Обновить озеро, дороги и рельеф: команда в начале `scripts/map/build.py`. Нужен доступ в интернет, сайту он не нужен.
- Подпись «© OpenStreetMap contributors» убирать нельзя: этого требует лицензия ODbL.
