# Runbook: бэкапы (БД и оригиналы медиа)

Модуль `infra/server/modules/90-backup.sh`. Скрипты: `goyce-db-backup`, `goyce-backup`.

## Что и когда
| Что | Где | Когда | Хранение |
|---|---|---|---|
| Дамп БД prod и staging (`pg_dump -Fc`) + проверка восстановления в одноразовом postgres (сверка строк каждой таблицы) | `/var/backups/goyce/<env>/` (700 root) | ежедневно 03:10 UTC (`goyce-backup.timer`) | 14 последних |
| Снимок этих дампов, зашифрован (restic) | off-site бакет, `restic/` | ежедневно | 14 дней / 8 недель / 12 месяцев |
| Оригиналы медиа prod (`goyce-masters`) | off-site бакет, `masters/` | ежедневно, `rclone copy --immutable` — там ничего не удаляется | бессрочно |
| Проверка off-site: `restic check` (5 % данных читается обратно) + последний дамп prod восстанавливается из off-site и сверяется | — | воскресенье 05:10 UTC (`goyce-backup-verify.timer`) | — |

Копии для посетителей (public/protected) не бэкапятся: media-worker делает их из оригиналов.
Результаты: `sudo /usr/local/sbin/goyce-backup status` (строки prod, staging, offsite, masters, verify).

Строка `disk` в статусе — проверка места (`goyce-disk-check`, раз в сутки). `DISK WARNING` означает, что занято больше 80 %: что делать — в `runbook-i2.md` §11 «Диск заполнен». Локальные дампы лежат на том же диске, хранятся 14 последних.

## Настройка off-site (один раз, Ganjali)
Off-site — у другого провайдера, не Cloudflare (если пропадёт аккаунт Cloudflare, бэкап должен остаться).
Вариант по решению EM — Backblaze B2 (бесплатно до 10 GB). Регистрацию и любые платёжные данные Ganjali
делает сам.

1. B2 → Buckets → Create: `goyce-backup`, **Private**, Object Lock — по желанию.
2. B2 → Application Keys → Add: доступ **только к `goyce-backup`**, Read and Write. Записать keyID и key
   сразу на сервер (ниже), в чат не присылать.
3. Пароль шифрования restic — создать и **сохранить в своём менеджере паролей** (без него бэкап не
   прочитать), затем положить на сервер.
4. На сервер (скрытый ввод):
   ```bash
   for k in OFFSITE_S3_ENDPOINT OFFSITE_BUCKET OFFSITE_KEY_ID OFFSITE_KEY RESTIC_PASSWORD; do
     ssh -t goyce-prod sudo /usr/local/sbin/goyce-set-secret backup $k
   done
   ```
   `OFFSITE_S3_ENDPOINT` — из страницы бакета, вида `https://s3.eu-central-003.backblazeb2.com`;
   `OFFSITE_BUCKET` = `goyce-backup`.
5. Создать репозиторий и сделать первый бэкап с проверкой:
   ```bash
   ssh goyce-prod 'sudo /usr/local/sbin/goyce-backup init && sudo systemctl start goyce-backup.service goyce-backup-verify.service; sudo /usr/local/sbin/goyce-backup status'
   ```

Пока off-site не настроен, таймер делает только локальные дампы (с проверкой) и пишет `offsite NOT-CONFIGURED`.

## Восстановление
**БД из локального дампа** (необратимо для текущих данных среды — только с «да» EM):
```bash
ssh goyce-prod 'ls -t /var/backups/goyce/prod/*.dump | head'      # выбрать файл
ssh goyce-prod 'sudo /usr/local/sbin/goyce-db-backup prod --check /var/backups/goyce/prod/<файл>.dump'   # сначала проверка
ssh goyce-prod 'sudo docker exec -i goyce-prod-postgres-1 pg_restore -U postgres -d goyce --clean --if-exists --no-owner --single-transaction < /var/backups/goyce/prod/<файл>.dump'
ssh goyce-prod 'sudo -u deploy /usr/local/sbin/goyce-deploy prod sync-role'
```
**Из off-site** — тот же путь, что у `goyce-backup verify`: `restic restore latest --include /backup/prod/<файл>.dump`
во временный каталог, затем как выше.
**Оригиналы медиа** — `rclone copy off:goyce-backup/masters r2:goyce-masters` (тем же контейнером rclone);
копии для посетителей media-worker сделает сам.
