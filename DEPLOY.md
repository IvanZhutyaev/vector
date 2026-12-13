# Деплой «Вектор» на публичный сервер

Production-стек: **Caddy (HTTPS) → nginx + статика Vue → Go backend → Python AI → PostgreSQL**.
Наружу открыты только порты 80/443. База поднимается с нуля: миграции и демо-данные
применяются автоматически при первом старте backend.

## Вариант A — Oracle Cloud Free Tier (рекомендуется, бесплатно навсегда)

1. Зарегистрируйтесь на https://www.oracle.com/cloud/free/ (попросит банковскую карту
   для верификации, деньги не списываются).
2. Create Instance → shape **VM.Standard.A1.Flex** (Always Free: до 4 OCPU ARM / 24 GB RAM —
   берите 2 OCPU / 12 GB). Если «out of capacity» — смените регион Availability Domain
   или повторите позже; запасной вариант — VM.Standard.E2.1.Micro (x86, 1 GB RAM — впритык).
3. Image: **Ubuntu 22.04**, пропустите SSH-ключ (можно сгенерировать при создании).
4. В панели: Instance → Subnet → Security List → добавьте ingress rules:
   - TCP 80 и TCP 443 из 0.0.0.0/0.
5. На самой VM откройте порты в iptables (Ubuntu-образ Oracle требует вручную):
   ```bash
   sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 80 -j ACCEPT
   sudo iptables -I INPUT 7 -m state --state NEW -p tcp --dport 443 -j ACCEPT
   sudo netfilter-persistent save   # или sudo iptables-save > /etc/iptables/rules.v4
   ```
6. Установите Docker:
   ```bash
   curl -fsSL https://get.docker.com | sh
   sudo usermod -aG docker $USER   # перелогиньтесь после этого
   ```
7. Скопируйте проект на сервер (с локальной машины):
   ```powershell
   scp -r "C:\Users\andre\Desktop\хакатон\vector" ubuntu@<IP>:~/vector
   # или через git, если репозиторий запушен
   ```
8. Настройте `.env.prod` (см. ниже) и запустите:
   ```bash
   cd ~/vector
   cp .env.prod.example .env.prod
   nano .env.prod    # заполните SITE_ADDRESS, GIGACHAT_AUTH_KEY, JWT_SECRET
   docker compose --env-file .env.prod -f infrastructure/docker-compose.prod.yml up -d --build
   ```
9. Готово: сайт доступен по `https://<SITE_ADDRESS>` через ~1-2 минуты
   (Caddy сам выпускает сертификат Let's Encrypt).

## Вариант B — любой VPS (в т.ч. российский: aeza, Timeweb, Selectel)

Для питча хватит VPS на несколько дней (aeza/Timeweb — от ~200₽/мес или почасово).
Оплата картой РФ, доступ из России без VPN.

После копирования проекта на сервер деплой — одна команда:

```bash
bash deploy.sh
```

Скрипт сам поставит Docker, создаст `.env.prod` (сгенерирует JWT_SECRET,
POSTGRES_PASSWORD, подставит `<публичный-IP>.sslip.io` как SITE_ADDRESS)
и спросит только ключ GigaChat. Откройте в панели VPS порты **80 и 443**
(в Security Group / firewall панели + `ufw allow 80,443`, если ufw активен).

Проверьте, что у хостера открыты 80/443 и что Docker встаёт
(большинство Ubuntu-образов — да). Домен: свой или `<IP>.sslip.io`.

## Вариант C — без сервера (туннель с вашего ПК)

Если публичный сервер не нужен: `cloudflared tunnel --url http://localhost:5173`
даёт временный https-URL бесплатно. Минус — работает, только пока включён ваш ПК,
и прод-стек тогда не нужен (localhost уже всё отдаёт).

## Настройка .env.prod — 3 обязательных поля

| Поле | Что вписать |
|---|---|
| `SITE_ADDRESS` | `<IP>.sslip.io` (бесплатно, без регистрации) или свой домен / DuckDNS |
| `GIGACHAT_AUTH_KEY` | Ключ из developers.sber.ru (`client_id:client_secret` или Base64) |
| `JWT_SECRET` | `python -c "import secrets;print(secrets.token_hex(32))"` |
| `POSTGRES_PASSWORD` | Любой надёжный пароль (локально БД не торчит наружу) |

## Демо-аккаунты (создаются миграциями автоматически)

Пароль везде `demo1234`:
`business@vector.demo` (заказчик «Зерно»), `developer@vector.demo` (исполнитель),
`admin@vector.demo` (админ), плюс `retail@demo.example`, `med@demo.example`,
`anna/boris/vera@demo-ai.example`.

## Эксплуатация

```bash
# Логи
docker compose --env-file .env.prod -f infrastructure/docker-compose.prod.yml logs -f ai

# Обновить код и пересобрать
docker compose --env-file .env.prod -f infrastructure/docker-compose.prod.yml up -d --build

# Полный сброс (ВНИМАНИЕ: сотрёт БД!)
docker compose --env-file .env.prod -f infrastructure/docker-compose.prod.yml down -v
```

## Нюансы

- **sslip.io**: если IP сервера сменится — обновите `SITE_ADDRESS` и пересоздайте
  `caddy` (`up -d --force-recreate caddy`), сертификат перевыпустится сам.
- **GigaChat**: работает с любого сервера, российских IP не требуется.
- **Бэкап БД** (на всякий случай перед питчем):
  `docker exec infrastructure-postgres-1 pg_dump -U vector vector > backup.sql`
- Для демо можно заранее прогнать пару диагностик, чтобы в админке была
  статистика AI-расходов и воронка конверсии не была пустой.
