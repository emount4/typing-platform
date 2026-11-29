# Локальный соло-забег с моковыми данными

## Docker Compose

Нужен запущенный Docker Desktop в режиме Linux containers. Из корня репозитория:

```powershell
docker compose up --build -d --wait
```

Открыть http://127.0.0.1:5173. Compose собирает фронтенд и Go, запускает nginx и Go с `USE_MOCK_API=true`. nginx проксирует `/ws` и `/api/mock/` к сервису `realtime:8080`. Наружу открыт только порт фронтенда на loopback. Python, Postgres и Redis не нужны; mock подтверждает результат без записи в базу.

```powershell
docker compose ps
docker compose logs -f
docker compose down
```

Если порт 5173 занят, остановите локальный Vite или задайте другой порт:

```powershell
$env:FRONTEND_PORT = '5174'
docker compose up --build -d --wait
```

После изменений исходников повторите `docker compose up --build -d --wait`. Исходники и локальные `.env` не монтируются в контейнеры; Go/Node на хосте не требуются. При сборке запускаются Go-тесты, vet, lint и сборка фронтенда.

Базовые официальные образы берутся из публичного зеркала Amazon ECR, чтобы не зависеть от авторизации Docker Hub. Можно переключиться на Docker Hub: `docker compose build --build-arg REGISTRY=docker.io/library`.

## Без Docker (разработка с Vite)

Нужны Go (версия из `realtime/go.mod`) и Node.js, совместимый с установленным Vite.

Первый терминал PowerShell, из корня репозитория:

```powershell
.\realtime\run-mock.ps1
```

Скрипт запускает Go на порту 8080 с `USE_MOCK_API=true` и локальным секретом. Python, база и Redis не требуются.

Второй терминал:

```powershell
cd frontend
npm ci
npm run dev
```

Открыть http://127.0.0.1:5173 и нажать «Начать забег». Сервис отдаёт один моковый текст через `/api/mock/text`; эталон для WebSocket берётся из того же mock-клиента. HTTP-маршрут регистрируется только в mock-режиме.

Печатать в поле ввода (обычная физическая клавиатура, русская раскладка). Вставка отключена; Backspace стирает предыдущий символ. Ошибочное нажатие двигает позицию, а счётчик ошибок сохраняется после исправления. После последнего символа клиент автоматически отправляет finish. WPM, точность и время возвращает Go, затем mock подтверждает получение результата. Данные не пишутся в базу. Можно начать новый забег.

Vite проксирует `/ws` и `/api/mock` на `127.0.0.1:8080`; при изменении порта Go обновите `frontend/vite.config.ts`. Оба терминала останавливаются через Ctrl+C. При недоступном Go интерфейс покажет ошибку и позволит повторить подключение.

Проверки: `npm run build` и `npm run lint` из `frontend`; `go test ./...` и `go vet ./...` из `realtime`.
