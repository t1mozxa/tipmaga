### Запуск сервера
![Запуск сервера](image.png)
### Тесты в Postman
![Тесты в Postman](image-1.png)
### Тесты в Postman
![Тесты в Postman](image-2.png)

---

#### 1. POST /api/v1/login — вход администратора
**URL:** `http://localhost:8080/api/v1/login`  
**Body (raw → JSON):**
```json
{"Email":"admin@example.com","Password":"secret123"}
```


---

#### 2. POST /api/v1/login — вход обычного пользователя
**URL:** `http://localhost:8080/api/v1/login`  
**Body (raw → JSON):**
```json
{"Email":"user@example.com","Password":"secret123"}
```


---

#### 3. GET /api/v1/me — профиль администратора
**URL:** `http://localhost:8080/api/v1/me`  
**Headers:** `Authorization: Bearer <adminToken>`  


---

#### 4. GET /api/v1/admin/stats — статистика (доступ admin)
**URL:** `http://localhost:8080/api/v1/admin/stats`  
**Headers:** `Authorization: Bearer <adminToken>`  


---

#### 5. GET /api/v1/admin/stats — попытка доступа user (RBAC → 403)
**URL:** `http://localhost:8080/api/v1/admin/stats`  
**Headers:** `Authorization: Bearer <userToken>`  


---

#### 6. GET /api/v1/me — запрос без токена (AuthN → 401)
**URL:** `http://localhost:8080/api/v1/me`  
**Headers:** *(без Authorization)*  


---

#### 7. GET /api/v1/users/2 — user получает свой профиль (ABAC → 200)
**URL:** `http://localhost:8080/api/v1/users/2`  
**Headers:** `Authorization: Bearer <userToken>` (sub = 2)  

---

#### 8. GET /api/v1/users/1 — user пытается получить чужой профиль (ABAC → 403)
**URL:** `http://localhost:8080/api/v1/users/1`  
**Headers:** `Authorization: Bearer <userToken>` (sub = 2)  


---

#### 9. GET /api/v1/users/1 — admin получает любой профиль (ABAC → 200)
**URL:** `http://localhost:8080/api/v1/users/1`  
**Headers:** `Authorization: Bearer <adminToken>`  


---

#### 10. POST /api/v1/login — неверный пароль (→ 401)
**URL:** `http://localhost:8080/api/v1/login`  
**Body (raw → JSON):**
```json
{"Email":"admin@example.com","Password":"wrongpassword"}
```


---

#### 11. POST /api/v1/login — несуществующий email (→ 401)
**URL:** `http://localhost:8080/api/v1/login`  
**Body (raw → JSON):**
```json
{"Email":"nobody@example.com","Password":"whatever1"}
```

---

#### 12. POST /api/v1/login — пустые поля (валидация → 400)
**URL:** `http://localhost:8080/api/v1/login`  
**Body (raw → JSON):**
```json
{"Email":"","Password":""}
```

---


1. Клеймы JWT. registered — стандартные (sub, exp, iat, iss, aud), интерпретируются библиотеками; public — из реестра IANA; private — произвольные (role, email). exp критичен, потому что без него токен бессмертен и утечка = вечный доступ.

2. Stateless JWT vs сессии. JWT не требует хранения состояния на сервере → простое горизонтальное масштабирование. Минус — нельзя отозвать токен до exp (нужен blacklist/refresh).

3. Цепочка middleware. Запрос идёт по цепочке: AuthN → AuthZ → handler. AuthZ обязана идти после AuthN, потому что ей нужны клеймы (роль), которые кладёт в context именно AuthN.

4. RBAC vs ABAC. RBAC — права по роли (просто, достаточно для большинства API). ABAC — по атрибутам (владелец ресурса, время, IP) — гибче, но сложнее. В ПЗ /admin/stats — RBAC, /users/{id} — ABAC.

5. bcrypt/argon2 vs SHA-256. SHA-256 слишком быстрый → брутфорс на GPU. bcrypt медленный по дизайну, имеет соль и настраиваемый cost; argon2 ещё устойчивее к GPU/ASIC.