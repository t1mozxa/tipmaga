### Результаты тестирования API

Ниже приведены результаты проверки всех реализованных маршрутов с помощью утилиты `curl`. 


---

#### 1. Проверка работоспособности сервера (Health Check)
**Запрос:**
```bash
curl.exe -i http://localhost:8080/health
```
**Ответ сервера:**
```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Fri, 09 Oct 2026 17:42:34 GMT
Content-Length: 16

{"status":"ok"}
```

#### 2. Создание новой задачи (POST)
**Запрос:**
```bash
curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Купить молоко"}'
```
**Ответ сервера:**
```http
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Date: Fri, 09 Oct 2026 17:45:20 GMT
Content-Length: 46

{"id":1,"title":"Купить молоко","done":false}
```

#### 3. Получение списка всех задач (GET)
**Запрос:**
```bash
curl.exe -i http://localhost:8080/tasks
```
**Ответ сервера:**
```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Fri, 09 Oct 2026 17:46:44 GMT
Content-Length: 48

[{"id":1,"title":"Купить молоко","done":false}]
```

#### 4. Фильтрация задач по параметру запроса (Query Parameter)
**Запрос:**
```bash
curl.exe -i "http://localhost:8080/tasks?q=молоко"
```
**Ответ сервера:**
```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Fri, 09 Oct 2026 17:47:02 GMT
Content-Length: 48

[{"id":1,"title":"Купить молоко","done":false}]
```

#### 5. Получение задачи по ID (GET)
**Запрос:**
```bash
curl.exe -i http://localhost:8080/tasks/1
```
**Ответ сервера:**
```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Fri, 09 Oct 2026 17:47:25 GMT
Content-Length: 46

{"id":1,"title":"Купить молоко","done":false}
```

#### 6. Обработка ошибок (404 Not Found)

**Запрос:**
```bash
curl.exe -i http://localhost:8080/tasks/9999
```
**Ответ сервера:**
```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8
Date: Fri, 09 Oct 2026 17:50:29 GMT
Content-Length: 29

{"error":"task not found"}
```

---
**Вывод:** Все маршруты работают корректно, возвращают ожидаемые HTTP-статусы (200, 201, 404), заголовки `Content-Type: application/json` и валидные JSON-тела ответов. Middleware логирования успешно фиксирует метод, путь, статус-код и время выполнения каждого запроса в консоли сервера.