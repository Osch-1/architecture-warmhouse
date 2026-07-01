# API управления датчиками умного дома

## Требования

- Docker и Docker Compose

## Начало работы

### Вариант 1: Использование Docker Compose (Рекомендуется)

Самый простой способ запустить приложение — использовать Docker Compose:

```bash
./init.sh
```

Этот скрипт:

1. Соберет и запустит контейнеры PostgreSQL и приложения
2. Дождется готовности сервисов
3. Покажет информацию о том, как получить доступ к API

Альтернативно, вы можете запустить Docker Compose напрямую:

```bash
docker-compose up -d
```

API будет доступен по адресу http://localhost:8080

### Вариант 2: Ручная настройка

Если вы предпочитаете запускать приложение без Docker:

1. Запустите базу данных PostgreSQL:

```bash
docker-compose up -d postgres
```

2. Соберите и запустите приложение:

```bash
go build -o smarthome
./smarthome
```

## Настройка базы данных и тестовые данные

База данных автоматически инициализируется при запуске сервисов через Docker Compose. Файл `init.sql` создает необходимые таблицы и вставляет тестовые данные:

- **5 примеров датчиков температуры** в разных локациях:
  - Гостиная (активен, 22.5°C)
  - Спальня (активен, 20.0°C)
  - Кухня (активен, 23.2°C)
  - Ванная (неактивен, 21.8°C)
  - Офис (активен, 19.5°C)

Чтобы сбросить базу данных и перезагрузить тестовые данные:

```bash
docker-compose down -v  # Удалить volumes (это удалит все данные)
docker-compose up -d     # Запустить заново с тестовыми данными
```

## Тестирование API

### Быстрый тест с curl

1. **Проверка работоспособности:**
```bash
curl http://localhost:8080/health
```

2. **Получить все датчики:**
```bash
curl http://localhost:8080/api/v1/sensors
```

3. **Получить датчик по ID:**
```bash
curl http://localhost:8080/api/v1/sensors/1
```

4. **Получить температуру по локации:**
```bash
curl "http://localhost:8080/api/v1/sensors/temperature/Living%20Room"
```

5. **Создать новый датчик:**
```bash
curl -X POST http://localhost:8080/api/v1/sensors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Датчик температуры гаража",
    "type": "temperature",
    "location": "Гараж",
    "unit": "°C"
  }'
```

6. **Обновить датчик:**
```bash
curl -X PUT http://localhost:8080/api/v1/sensors/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Обновленный датчик гостиной",
    "type": "temperature",
    "location": "Гостиная",
    "unit": "°C"
  }'
```

7. **Обновить значение датчика:**
```bash
curl -X PATCH http://localhost:8080/api/v1/sensors/1/value \
  -H "Content-Type: application/json" \
  -d '{
    "value": 24.0,
    "status": "active"
  }'
```

8. **Удалить датчик:**
```bash
curl -X DELETE http://localhost:8080/api/v1/sensors/1
```

### Использование Postman

Для тестирования API предоставлена коллекция Postman. Импортируйте файл `smarthome-api.postman_collection.json` в Postman, чтобы начать работу.

**Переменные коллекции Postman:**
- `baseUrl`: `http://localhost:8080`
- `sensorId`: `1` (ID датчика по умолчанию для тестирования)

### Процесс тестирования

1. **Запустите сервисы:**
   ```bash
   cd apps
   docker-compose up -d
   ```

2. **Проверьте, что сервисы запущены:**
   ```bash
   docker-compose ps
   ```

3. **Проверьте логи сервиса:**
   ```bash
   docker-compose logs smart_home
   ```

4. **Протестируйте endpoint проверки работоспособности:**
   ```bash
   curl http://localhost:8080/health
   ```
   Ожидаемый ответ: `{"status":"ok"}`

5. **Получите список всех датчиков (должно быть 5 тестовых датчиков):**
   ```bash
   curl http://localhost:8080/api/v1/sensors
   ```

6. **Протестируйте интеграцию с API температуры:**
   ```bash
   curl "http://localhost:8080/api/v1/sensors/temperature/Living%20Room"
   ```
   Этот endpoint получает данные о температуре в реальном времени из сервиса `temperature-api`.

7. **Протестируйте CRUD операции:**
   - Создайте новый датчик
   - Прочитайте созданный датчик
   - Обновите датчик
   - Удалите датчик

### Ожидаемые тестовые данные

После запуска сервисов в базе данных должно быть 5 датчиков с ID 1-5:
- ID 1: Датчик температуры гостиной
- ID 2: Датчик температуры спальни
- ID 3: Датчик температуры кухни
- ID 4: Датчик температуры ванной
- ID 5: Датчик температуры офиса

## API Endpoints

- `GET /health` - Проверка работоспособности
- `GET /api/v1/sensors` - Получить все датчики
- `GET /api/v1/sensors/:id` - Получить конкретный датчик по ID
- `GET /api/v1/sensors/temperature/:location` - Получить температуру по локации (получает данные из temperature-api)
- `POST /api/v1/sensors` - Создать новый датчик
- `PUT /api/v1/sensors/:id` - Обновить датчик
- `DELETE /api/v1/sensors/:id` - Удалить датчик
- `PATCH /api/v1/sensors/:id/value` - Обновить значение и статус датчика
