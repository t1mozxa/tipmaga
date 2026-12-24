### Запуск сервера
![Запуск сервера](image.png)

### Swagger — общий вид
![Swagger](image-1.png)

### Swagger — схема модели Note
![Swagger](image-9.png)

### GET /notes — список заметок
![Get notes](image-2.png)

### POST /notes — создание заметки (запрос)
![Post notes](image-3.png)

### POST /notes — создание заметки (ответ)
![Post notes](image-4.png)

### GET /notes/{id} — получение заметки по ID
![Get notes id](image-5.png)

### PATCH /notes/{id} — обновление (запрос)
![Patch notes id](image-6.png)

### PATCH /notes/{id} — обновление (ответ)
![Patch notes id](image-7.png)

### DELETE /notes/{id} — удаление заметки
![Delete notes id](image-8.png)

1. Чем отличается OpenAPI от Swagger?
OpenAPI — это сам стандарт/формат спецификации (OAS 3.x). Swagger — набор инструментов вокруг него (Swagger UI, Editor, Codegen). Спецификация называется OpenAPI, а инструменты — Swagger.

2. В чём различие code-first и schema-first? Плюсы/минусы.
Code-first: пишем код + аннотации, спецификация генерируется (swag). Плюс — быстро подключить к готовому проекту, документация рядом с кодом. Минус — можно забыть обновить аннотации. Schema-first: сначала openapi.yaml, из него генерируется код (oapi-codegen). Плюс — строгий контракт, единый источник истины. Минус — выше порог входа, сложнее при быстрых итерациях.

3. Какие обязательные разделы содержит спецификация OpenAPI?
openapi (версия), info (метаданные), paths (маршруты). Опциональные, но важные: servers, components, security.

4. Для чего нужны components.schemas и как их переиспользовать в responses?
Это переиспользуемые модели данных. В responses на них ссылаются через $ref: '#/components/schemas/Note', чтобы не дублировать описание схемы в каждом методе.

5. Что описывают аннотации @Param, @Success, @Failure, @Router, @Security?
@Param — параметры (path/query/body); @Success/@Failure — коды ответов и типы тел; @Router — маршрут и HTTP-метод; @Security — какая схема аутентификации требуется.

6. Как опубликовать Swagger UI на префиксе /docs и ограничить доступ?
Подключить httpSwagger.WrapHandler на r.Get("/docs/*", ...). Ограничить доступ можно middleware (например, BasicAuth или JWT) перед этим роутом.

7. Как поддерживать актуальность документации при изменениях кода?
Перегенерировать swag init после каждого изменения API; автоматизировать через скрипт/Makefile и запускать в CI; при code-first аннотации живут рядом с кодом, что снижает риск рассинхрона.

8. Как подключить Bearer-аутентификацию в спецификации и что изменится в UI?
Добавить @securityDefinitions.apikey BearerAuth (@in header, @name Authorization) и @Security BearerAuth над методами. В UI появится кнопка Authorize, куда вводится Bearer <token>, и он будет подставляться в заголовок при тестовых запросах.