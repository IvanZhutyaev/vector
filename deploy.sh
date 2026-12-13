#!/usr/bin/env bash
# Деплой «Вектор» на чистый Ubuntu VPS (22.04/24.04) одной командой.
# Запуск на сервере от root или sudo:
#   curl -fsSL https://raw.githubusercontent.com/<repo>/deploy.sh | bash
# или после копирования проекта:
#   bash deploy.sh
#
# Что делает: Docker -> .env.prod (генерирует JWT_SECRET и POSTGRES_PASSWORD,
# спросит GIGACHAT_AUTH_KEY) -> production-стек -> проверка.
set -euo pipefail

cd "$(dirname "$0")"

echo "=== 1/5 Docker ==="
if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sh
fi
docker compose version >/dev/null 2>&1 || { echo "docker compose plugin не найден"; exit 1; }

echo "=== 2/5 .env.prod ==="
if [ ! -f .env.prod ]; then
  cp .env.prod.example .env.prod
fi

# Генерируем секреты, если стоят заглушки
if grep -q "change-me-generate-your-own" .env.prod; then
  JWT=$(python3 -c "import secrets;print(secrets.token_hex(32))" 2>/dev/null \
        || openssl rand -hex 32)
  sed -i "s|^JWT_SECRET=.*|JWT_SECRET=${JWT}|" .env.prod
fi
if grep -qE "^POSTGRES_PASSWORD=vector$" .env.prod; then
  PGPASS=$(openssl rand -hex 16)
  sed -i "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=${PGPASS}|" .env.prod
fi

# SITE_ADDRESS: если не задан — берём публичный IP + sslip.io
if grep -qE "^SITE_ADDRESS=1\.2\.3\.4\.sslip\.io$" .env.prod; then
  PUBIP=$(curl -fsS --max-time 10 https://api.ipify.org || curl -fsS --max-time 10 ifconfig.me)
  sed -i "s|^SITE_ADDRESS=.*|SITE_ADDRESS=${PUBIP}.sslip.io|" .env.prod
  echo "SITE_ADDRESS=${PUBIP}.sslip.io"
fi

if ! grep -qE "^GIGACHAT_AUTH_KEY=.+" .env.prod; then
  echo ""
  echo ">>> Вставьте ключ GigaChat в .env.prod (строка GIGACHAT_AUTH_KEY=...)"
  echo ">>> Формат: \"<client_id>:<client_secret>\" или Base64 из developers.sber.ru"
  read -r -p ">>> Ключ: " GKEY
  sed -i "s|^GIGACHAT_AUTH_KEY=.*|GIGACHAT_AUTH_KEY=${GKEY}|" .env.prod
fi

echo "=== 3/5 Сборка и запуск ==="
docker compose --env-file .env.prod -f infrastructure/docker-compose.prod.yml up -d --build

echo "=== 4/5 Ожидание HTTPS (Caddy выпускает сертификат ~30-60 сек) ==="
SITE=$(grep -E "^SITE_ADDRESS=" .env.prod | cut -d= -f2)
for i in $(seq 1 24); do
  if curl -fsSk --max-time 10 "https://${SITE}/" >/dev/null 2>&1; then
    echo "=== 5/5 Сайт доступен: https://${SITE} ==="
    echo "Демо-аккаунты: business@vector.demo / developer@vector.demo / admin@vector.demo (пароль demo1234)"
    exit 0
  fi
  sleep 5
done
echo "Сертификат ещё выпускается или что-то не так. Логи:"
echo "  docker compose --env-file .env.prod -f infrastructure/docker-compose.prod.yml logs caddy"
exit 1
