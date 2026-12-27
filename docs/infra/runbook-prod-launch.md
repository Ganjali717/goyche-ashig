# Runbook: запуск prod и перенос контента (финальный этап, 27.12)

Все команды выполняет Ganjali со своего компьютера (`ssh goyce-prod …` через Tailscale).
Секреты — только скрытым вводом (`goyce-set-secret`) или через pipe из `openssl`, на экран не выводятся,
в чат и git не попадают. IP сервера и e-mail в репозитории не пишем.

Порядок: шаги 1–9 по очереди. Шаг 6 (перенос) — только после того, как Developer закрыл свою часть A
и staging проверен (runbook-i2 §10).

## 1. R2-токен prod → сервер
Cloudflare → R2 → Manage API tokens → Create: **Object Read & Write**, только бакеты
`goyce-masters`, `goyce-public`, `goyce-protected`, `goyce-quarantine`. Затем:
```bash
for k in S3_ENDPOINT S3_ACCESS_KEY_ID S3_SECRET_ACCESS_KEY; do ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret prod $k; done
```
`S3_ENDPOINT` = `https://<account-id>.r2.cloudflarestorage.com` (тот же, что у staging).

## 2. Почта prod: секрет HMAC (одно значение — в GitHub и на сервер)
```bash
S=$(openssl rand 32 | basenc --base64url | tr -d '=\n')
printf '%s' "$S" | gh secret set MAIL_HMAC_SECRET_PROD --repo Ganjali717/goyche-ashig
printf '%s\n' "$S" | ssh goyce-prod 'sudo /usr/local/sbin/goyce-set-secret prod MAIL_HMAC_SECRET'; unset S
```
Значение другое, чем у staging. Адрес первого редактора должен быть подтверждён в Cloudflare →
Email → Email Routing → Destination addresses (бесплатный тариф шлёт только туда).

## 3. Тег и Worker почты
```bash
git fetch origin && git tag v1.0.0 origin/main && git push origin v1.0.0
```
Actions → **deploy-mail-worker** → Use workflow from: тег `v1.0.0` → Run. После зелёного запуска:
```bash
printf 'https://mailer.goycheashig.az\n' | ssh goyce-prod 'sudo /usr/local/sbin/goyce-set-secret prod MAIL_WORKER_URL'
printf 'cloudflare-worker\n'             | ssh goyce-prod 'sudo /usr/local/sbin/goyce-set-secret prod MAIL_DRIVER'
```
Если Worker ответил `Authentication error`: токену `CF_WORKERS_TOKEN` добавить Account → Email Sending → Edit
и повторить запуск.

## 4. Сайт и Worker медиа
Actions → **deploy-prod** → тег `v1.0.0` → Run → **Review deployments → Approve**.
Затем Actions → **deploy-worker** → тег `v1.0.0` → Run (prod `media.goycheashig.az`).
Проверка: `ssh goyce-prod sudo -u deploy /usr/local/sbin/goyce-deploy prod status`.

## 5. Первый редактор prod
```bash
ssh -t goyce-prod 'cd / && sudo docker compose -p goyce-prod exec api /usr/local/bin/api user create --email <ваш e-mail> --role super_admin'
```
Пароль — скрытым вводом. 2FA настраивается в браузере при первом входе: `https://goycheashig.az/cms`
→ Access (код на почту) → вход → QR-код в приложение.

## 6. Перенос контента staging → prod (`goyce-promote-content`)
Сначала проба — ничего не меняет, показывает таблицу и что будет скопировано:
```bash
ssh goyce-prod sudo /usr/local/sbin/goyce-promote-content --dry-run
```
Если таблица верная — **одна команда**:
```bash
ssh goyce-prod sudo /usr/local/sbin/goyce-promote-content
```
Что делает: проверки → бэкап prod с проверкой восстановления (`goyce-db-backup prod`) → данные одной
транзакцией → копирование файлов R2 → `api sample check` prod. В конце — таблица staging/prod.

| Переносится | Не переносится |
|---|---|
| записи (опубликованные и черновики, статус сохраняется), связи, источники, поля, переводы, SEO, страницы, «Sayt» и его опубликованные версии, настройки, таксономии, витрина, недели, родословная, редиректы, записи медиа | пользователи, сессии, 2FA, коды восстановления, профили, приглашения, сброс паролей, журнал аудита, обращения из форм и их файлы, комментарии, назначения и планы редакторов staging, незаконченные загрузки, очередь медиа, история правок (`item_versions`, корзина), «Nümunə» |

**История.** Не переносится: в ней адреса и тестовые правки редакторов staging. История prod начинается с
переноса; старая остаётся на staging. Опубликованные версии сайта и родословной (их читает сайт) — переносятся.

**Медиа по правам (#199).** Копируются оригиналы (`goyce-masters-staging` → `goyce-masters`, те же ключи).
Копии для посетителей не копируются: media-worker prod делает их заново по правам (open → public,
portal_only → protected, restricted/unknown — без копии). Копия без оригинала (обложки YouTube,
картинки исследований) остаётся, только если её права это разрешают. Адреса `*-staging.goycheashig.az`
в тексте меняются на prod.

**Защита.** Скрипт откажется: если в prod уже работали редакторы (есть история или правки после прошлого
переноса), если в prod есть обращения/комментарии/планы, если версии миграций staging и prod разные,
если на staging есть «Nümunə» (`goyce-deploy staging api sample purge`), если в схеме появилась таблица,
не отнесённая ни к одному из списков. Пока prod не трогали, повторный запуск безопасен (заменяет тот же набор).
Сбой при загрузке — откат транзакции, prod не меняется. Сбой при копировании файлов — повторить команду.

Только база, без файлов: `--no-media`.

## 7. Проверки на prod (runbook-i2 §10, после части A Developer)
CMS + 2FA · YouTube · большой файл с обрывом · заголовки (`curl -sI https://goycheashig.az/`) · чужой хост ·
Lighthouse · форма с Turnstile · радио · 3D · PDF · восстановление пароля («Şifrəni unutmusunuz?» →
письмо приходит, в журнале «Məktub göndərildi»).

## 8. Бэкапы prod
См. `runbook-backup.md`: настройка off-site один раз, затем:
```bash
ssh goyce-prod 'sudo systemctl start goyce-backup.service && sudo systemctl start goyce-backup-verify.service; sudo /usr/local/sbin/goyce-backup status'
```
Дата и результат проверки восстановления — строка `verify` в выводе.

## 9. Staging после запуска
Остаётся для проверки изменений: `noindex`, basic auth, Access на `/cms`. Деплоится сам с `main`.
Prod — только тегом `vX.Y.Z` и одобрением. Повторный перенос контента после начала работы в prod
скрипт не даст сделать — это задумано.
