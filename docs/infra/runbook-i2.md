# Runbook I2: домен goycheashig.az на Cloudflare

Порядок PLAN §4.2, §13, HANDOVER §6. Всё, что секретно, Ganjali вводит **сам** — в скрытый ввод на сервере (`goyce-set-secret`, `goyce-cf tunnel`) или через `gh secret set` со своего компьютера. В git и в чат — ни токенов, ни IP, ни e-mail.
Команды для сервера запускаются с ноутбука (`ssh goyce-prod …`, Tailscale включён). Команды для GitHub — на ноутбуке, где есть `gh` (Git Bash / UCRT64).

## 0. Зона (Ganjali, ≈ 10 минут + ожидание NS)
1. Cloudflare → **Add a site** → `goycheashig.az` → план **Free**. Импорт старых записей — пропустить (записей нет).
2. Cloudflare покажет **2 NS**. У регистратора `.az`: заменить NS домена на эти два.
3. Ждать, пока зона станет **Active**: от минут до 24 часов. Проверка с ноутбука: `nslookup -type=NS goycheashig.az 1.1.1.1` — должны быть оба NS Cloudflare.
4. Пока ждём, можно сделать шаги 1 и 2.

## 1. Токены и идентификаторы (Ganjali)
Cloudflare → My Profile → **API Tokens → Create Custom Token**:

| Токен | Права | Ресурсы | Срок |
|---|---|---|---|
| `goyce-cf-config` | Zone Settings: Edit; Zone WAF: Edit; Cache Rules: Edit; Transform Rules: Edit; Single Redirect: Edit; Bot Management: Edit; DNS: Edit | Zone → Specific zone → `goycheashig.az`. **Без** прав аккаунта | 90 дней |
| `goyce-cf-tunnel-bootstrap` | Account → Cloudflare Tunnel: Edit; Zone → DNS: Edit | аккаунт + зона `goycheashig.az` | **1 день**, отозвать сразу после шага 3 |
| `goyce-cf-workers` | Account-owned, Workers → **Specified Workers** `goyce-media`, `goyce-media-staging`, роль Editor; Zone → Workers Routes: Edit | два Worker'а + зона | 12 месяцев |

Account ID и Zone ID — на странице зоны справа внизу (Overview → API). Это не секреты, но в git их не пишем.

На сервер — токен и два ID; каждое значение вводится в скрытый ввод:
```bash
ssh goyce-prod 'cd /opt/goyce/repo && sudo git pull -q --ff-only && sudo infra/server/bootstrap.sh | tail -1'
ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret cloudflare CF_API_TOKEN
ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret cloudflare CF_ACCOUNT_ID
ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret cloudflare CF_ZONE_ID
```
Файл `/etc/goyce/cloudflare.env` — `600 root`, контейнеры его не видят.

## 2. Worker'ы — создать пустыми (Ganjali, 2 минуты)
Токен `goyce-cf-workers` не умеет создавать Worker'ы — это сделано намеренно. Workers & Pages → **Create** → «Hello World» → имя `goyce-media` → Deploy. То же для `goyce-media-staging`. Код зальёт CI на шаге 6.

## 3. Туннель (после Active)
```bash
ssh -t goyce-prod sudo /usr/local/sbin/goyce-cf tunnel
```
Скрипт спросит одноразовый токен `goyce-cf-tunnel-bootstrap` (скрытый ввод) и:
- создаст locally-managed туннель `goyce`; credentials пишутся только в `/etc/cloudflared/credentials.json` (600, пользователь `cloudflared`);
- запустит `goyce-cloudflared` с ingress из git: `goycheashig.az`, `www.goycheashig.az`, `staging.goycheashig.az` → `http://127.0.0.1:8080`, всё остальное — 404;
- создаст DNS: три proxied CNAME на `<id>.cfargotunnel.com`. A-записи с IP сервера нет и не будет.

Затем **отзовите токен** `goyce-cf-tunnel-bootstrap` (My Profile → API Tokens → Delete). Проверка:
```bash
ssh goyce-prod 'systemctl is-active goyce-cloudflared; sudo journalctl -u goyce-cloudflared --since -5min --no-pager | grep -c "Registered tunnel connection"'
```
Ожидается `active` и число больше 0 (обычно 4).

## 4. Настройки зоны, WAF, лимит запросов, кэш, заголовки, редирект www (как код)
```bash
ssh goyce-prod 'sudo /usr/local/sbin/goyce-cf rules'          # dry run: показывает, что будет отправлено
ssh goyce-prod 'sudo /usr/local/sbin/goyce-cf rules apply'    # применить
```
Применяется `infra/cloudflare/rules/*`:
- 4 custom WAF-правила и 1 правило rate limit;
- правила кэша;
- заголовки для `cdn.*`;
- **301 `www` → apex**;
- настройки зоны: SSL Full (strict), HTTPS всегда, TLS ≥ 1.2;
- Bot Fight Mode **не включается** (решение EM 24.12, DECISIONS); включить можно только явно: `BOT_FIGHT=1`.

Повторный запуск безопасен.

## 5. Cloudflare Access на CMS (Ganjali, в браузере, ≈ 10 минут)
Токены Access не скоупятся, поэтому всё руками, в существующей команде `ganjali-imanov.cloudflareaccess.com`. **Название команды не менять. Чужие приложения и политики не трогать.**

Zero Trust → Access → **Policies → Add a policy**:
- name `goyce — editors`, Action **Allow**;
- Include → **Emails** → ваш e-mail (и e-mail будущих редакторов). Только здесь, в git его нет.

Access → **Applications → Add → Self-hosted**, два приложения:
- `goyce — CMS`:
  - domains `goycheashig.az` path `cms`, `goycheashig.az` path `api/v1/cms/*`;
  - policy `goyce — editors`;
  - Session 24h;
  - identity provider **One-time PIN**, в Login methods только он.
- `goyce — CMS staging`: то же для `staging.goycheashig.az`.

Проверка: `https://staging.goycheashig.az/cms` в приватном окне показывает страницу Access с кодом на почту.

## 6. Медиа: Worker, HMAC, R2-домены (Ganjali)
**6.1. R2 custom domains** (R2 → бакет → Settings → Custom Domains → Connect):
- `goyce-public` → `cdn.goycheashig.az`;
- `goyce-public-staging` → `cdn-staging.goycheashig.az`.

`media.*` для protected создаёт сам Worker. Бакеты `protected`, `masters` и `quarantine` своих доменов **не получают**.

**6.2. Секреты GitHub для Worker'а.** HMAC берётся прямо с сервера: тот же ключ, что у api. На экран и в чат он не попадает:
```bash
gh secret set CF_WORKERS_TOKEN --repo Ganjali717/goyche-ashig                        # вставить токен goyce-cf-workers (скрытый ввод)
ssh goyce-prod 'sudo sed -n "s/^MEDIA_HMAC_SECRET=//p" /etc/goyce/staging/app.env' | gh secret set MEDIA_HMAC_SECRET_STAGING --repo Ganjali717/goyche-ashig
ssh goyce-prod 'sudo sed -n "s/^MEDIA_HMAC_SECRET=//p" /etc/goyce/prod/app.env'    | gh secret set MEDIA_HMAC_SECRET_PROD --repo Ganjali717/goyche-ashig
```
**6.3. Деплой Worker'а staging:** выкатывается только сам, при push в `main`, который меняет `infra/cloudflare/worker/**`. **Run workflow с ветки `main` не сработает:** guard его отклоняет, вручную можно только prod с тега. Если последний такой запуск прошёл до того, как появились секреты (в логе «CF_WORKERS_TOKEN is not configured yet»), откройте его: Actions → **deploy-worker** → последний запуск с событием *push* → **Re-run all jobs**. Prod-Worker выкатывается тем же workflow с тега `vX.Y.Z` (шаг 9).
**6.4. Проверка:** `curl -sI https://media-staging.goycheashig.az/v1/x` → `403` или `404`, но не ошибка DNS или TLS.

## 7. Turnstile (Ganjali)
Cloudflare → **Turnstile → Add widget**:
- name `goyce`;
- hostnames `goycheashig.az`, `staging.goycheashig.az`;
- mode Managed.

Секрет — на сервер, в оба окружения (скрытый ввод):
```bash
ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret staging TURNSTILE_SECRET
ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret prod TURNSTILE_SECRET
```
**Site key** (публичный) в образ не вшивается: один образ годится и для staging, и для prod. Он лежит в GitHub Variables, деплой передаёт его на сервер, а сайт берёт у api (`GET /api/v1/config`):
```bash
gh variable set TURNSTILE_SITEKEY --repo Ganjali717/goyche-ashig --body '<site key>'
```
Нужны разные ключи — задайте переменную ещё и в окружении, она главнее: добавьте `--env staging` или `--env production`.

**Один раз после мержа** обновите скрипты сервера: старый `goyce-deploy-gate` ключ не принимает.
1. Дождитесь, пока закончится `deploy-staging`. Он пройдёт без ключа, с предупреждением «the server's deploy scripts are old».
2. Обновите сервер:
   ```bash
   ssh goyce-prod 'cd /opt/goyce/repo && sudo git pull -q --ff-only && sudo infra/server/bootstrap.sh | tail -3'
   ```
3. Actions → последний `deploy-staging` → **Re-run all jobs**.

Проверка: ответ содержит ваш ключ, а на `/haqqinda/elaqe` виден виджет.
```bash
curl -s https://staging.goycheashig.az/api/v1/config        # {"turnstileSiteKey":"0x4AAA…"}
```
Пустая строка — ключ не дошёл: смотрите предупреждения в логе деплоя. Если staging закрыт Access, откройте этот адрес в браузере.

Новый ключ: поменяйте переменную и повторите последний деплой. Уже открытые страницы возьмут его после обновления. Если api не стартует с ошибкой «TURNSTILE_SITEKEY holds the secret key», в переменную попал секретный ключ: сразу замените секрет в Cloudflare, переменные GitHub видны в логах.

## 8. Staging по https
`BASE_URL` (`infra/compose/env/staging.env`) и `STAGING_HOST` (`/etc/goyce/edge.env`) уже `https://staging.goycheashig.az` / `staging.goycheashig.az` — менять ничего не нужно. После шагов 3–7:
- Actions → **последний** deploy-staging → Re-run: окружение подхватит `TURNSTILE_SECRET`;
- в браузере `https://staging.goycheashig.az`: сайт открыт без пароля (только `noindex`); CMS — через Cloudflare Access, вход и TOTP.
- Удалите строку `127.0.0.1 staging.goycheashig.az` из `hosts`, если добавляли её для туннеля.

## 9. Первый деплой prod — только после проверки staging (раздел 10)
Полный порядок запуска (почта, перенос контента, бэкапы): `runbook-prod-launch.md`.
1. R2-токен prod: `goyce-public`, `goyce-protected`, `goyce-masters`, `goyce-quarantine` — Object Read & Write, только эти четыре.
2. Ключи — на сервер (скрытый ввод):
   ```bash
   for k in S3_ENDPOINT S3_ACCESS_KEY_ID S3_SECRET_ACCESS_KEY; do ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret prod $k; done
   ```
3. Тег и деплой:
   ```bash
   git tag v1.0.0 && git push origin v1.0.0
   ```
   Затем Actions → **deploy-prod** → Use workflow from: тег `v1.0.0` → Run → **Review deployments → Approve**. Тем же тегом — **deploy-worker** (prod-Worker).
4. Первый редактор prod (скрытый пароль, ключ TOTP показывается один раз):
   ```bash
   ssh -t goyce-prod 'cd / && sudo docker compose -p goyce-prod exec api /usr/local/bin/api user create --email <e-mail> --role super_admin'
   ```

## 10. Проверка после https (staging, затем prod)
| Что | Как | Ожидается |
|---|---|---|
| CMS + TOTP | редактор staging: `ssh -t goyce-prod 'cd / && sudo docker compose -p goyce-staging exec api /usr/local/bin/api user create --email <e-mail> --role super_admin'`; затем `https://staging.goycheashig.az/cms` → Access (код на почту) → вход + код из приложения | панель CMS |
| YouTube | любая страница с видео | плеер `youtube-nocookie.com` играет, в консоли нет ошибок CSP |
| Большой файл с обрывом | CMS → загрузка файла > 100 MB; на середине выключить Wi-Fi на 20 с и включить | загрузка продолжается с той же части (C5), в конце — «Yoxlanılır», затем готово |
| `api sample check` | `ssh goyce-prod 'cd / && sudo -u deploy /usr/local/sbin/goyce-deploy staging api sample check'` | exit 0 (деплой проверяет это и сам) |
| Заголовки | `curl -sI https://staging.goycheashig.az/` (с basic auth: `-u goyce:…`) | HSTS, nosniff, Referrer-Policy, Permissions-Policy, CSP приложения |
| Чужой хост | `curl -sI -H "Host: x.example" https://goycheashig.az/` | 403/404 от Cloudflare или Caddy, не сайт |
| Lighthouse | Chrome DevTools → Lighthouse → Mobile, страницы `/`, `/asiqlar`, одна страница ашыга | цифры — в `docs/quality/LIGHTHOUSE.md` (Developer) |
| Форма обращения | сайт → форма → отправить с файлом до 90 MB | 201, Turnstile пройден (после правки site key) |

## 11. Место на диске
Сервер 38 ГБ, prod и staging на одном диске. 27.12 диск заполнили 124 старых образа (33 ГБ): staging-база не запустилась (`No space left on device`).

**Что работает само:**
- Каждый деплой (и откат) удаляет образы `goyche-ashig-*` / `aze-saz-*` и каталоги релизов старше трёх последних у prod и трёх у staging. Текущий релиз и образы запущенных контейнеров остаются, и откат на них не требует скачивания (`goyce-image-gc`). Чужие образы (postgres, caddy, clamav, rclone, restic) не трогаются. Висячие `<none>` удаляются.
- Деплой не начинается, если свободно меньше 3 ГБ. Сначала он пробует убрать старые образы, а если места всё равно мало, останавливается с ошибкой «disk almost full … Run: sudo /usr/local/sbin/goyce-disk-check».
- Каждый день в 02:40 UTC `goyce-disk-check.timer` делает ту же уборку и проверяет `df`. Если занято больше 80 %: строка `DISK WARNING` в `goyce-backup status`, предупреждение в журнале (`journalctl -t goyce-disk-check`), юнит в `systemctl --failed`. Письма нет: Worker почты отправляет только три подписанных письма CMS, другой текст он по замыслу не принимает.

**Caddyfile edge** лежит в `/etc/goyce/edge/Caddyfile` (владелец deploy), а не в каталоге релиза: каталоги релизов удаляет уборка. Файл обновляет `goyce-edge apply` при деплое prod (до первого prod — при деплое staging) из Caddyfile этого релиза. Новый файл сначала проверяется (`caddy validate`). Только при изменении Caddy пересоздаётся: перерыв ≈ 0,3 с, cloudflared повторяет запрос. Если файл с ошибкой, остаётся старый. Проверка edge: `ssh goyce-prod sudo -u deploy /usr/local/sbin/goyce-edge check`. Уборка не трогает каталог, который смонтирован в контейнер, и не падает на файлах root (deploy их пропускает, ночной запуск от root удаляет).

**Посмотреть:**
```bash
ssh goyce-prod 'df -h /; sudo docker system df; sudo /usr/local/sbin/goyce-backup status | grep disk'
```

### Диск заполнен — что делать
1. Уборка (безопасно, по правилу 3+3):
   ```bash
   ssh goyce-prod 'sudo /usr/local/sbin/goyce-disk-check; df -h /'
   ```
   Что будет удалено, без удаления: `ssh goyce-prod 'sudo -u deploy /usr/local/sbin/goyce-image-gc --dry-run'`.
2. Если мало до сих пор — кто занимает место:
   ```bash
   ssh goyce-prod 'sudo docker system df -v | head -40; sudo du -xh --max-depth=2 /var /opt /srv 2>/dev/null | sort -h | tail -15'
   ```
   Частые причины: логи (`journalctl --vacuum-size=500M`), локальные дампы `/var/backups/goyce` (хранится 14), кэш сборки (`docker builder prune -f`).
3. Только если и это не помогло — `docker image prune -a --filter until=24h`. Эта команда удалит и образы прошлых релизов, так что откат будет скачивать их заново. Тома (`docker volume …`) — база и медиа — **не удалять**.
4. После уборки повторить деплой (Actions → Re-run).

## Что уже сделано по HANDOVER §6
- Бакеты карантина, CORS (оба домена) и правила жизненного цикла: `runbook-r2-setup.md` «Карантин…». `S3_QUARANTINE_BUCKET`: `runbook-deploy.md` §7.
- ClamAV: файлы до 512 MB сканируются целиком (`--max-filesize/--max-scansize 512M` у одноразового `clamscan`). `StreamMaxLength` относится к `clamd`, а `clamd` у нас нет.
- Caddy: `POST /api/v1/submissions` — тело до 90 MB (`request_body`).
- CSP со стороны Caddy — только запасная (A-008): YouTube разрешает CSP приложения.
- Миграции применяет деплой сам (`migrate up`).
