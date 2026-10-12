# Практическое занятие №5
## Подключение к PostgreSQL через database/sql. Выполнение простых запросов (INSERT, SELECT)

###  Цели работы
1. Установить и настроить PostgreSQL локально.
2. Подключиться к БД из Go с помощью `database/sql` и драйвера `pgx`.
3. Выполнить параметризованные запросы `INSERT` и `SELECT`.
4. Корректно работать с `context`, пулом соединений и обработкой ошибок.

### Описание окружения
- **ОС:** Windows 10
- **Go:** 1.23.2
- **PostgreSQL:** 16
- **IDE:** VS Code

---

### Ход работы

#### 1. Создание базы данных и таблицы
В SQL Shell (psql) была создана база данных `tipmaga_pz5` и таблица `tasks`:
```sql
CREATE DATABASE tipmaga_pz5;
\c tipmaga_pz5;

CREATE TABLE IF NOT EXISTS tasks (
  id         SERIAL PRIMARY KEY,
  title      TEXT        NOT NULL,
  done       BOOLEAN     NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
); 
```

## 2. Скриншоты

### 2.1. Создание БД и таблицы в psql

![Создание БД и таблицы](Создание_бд.png)

### 2.2. Успешный вывод `go run .` (вставка и список задач)

![Вывод go run](go_run.png)


### 2.3. `SELECT * FROM tasks;` в psql

![Вывод pgadmin](pgadmin.png)

## 3. Код

### 3.1. `db.go` — открытие и настройка пула соединений

```go
package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")
	return db, nil
}
```

### 3.2. `repository.go` — слой доступа к данным

```go
package main

import (
	"context"
	"database/sql"
	"time"
)

type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

type Repo struct {
	DB *sql.DB
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{DB: db}
}

func (r *Repo) CreateTask(ctx context.Context, title string) (int, error) {
	var id int
	const q = `INSERT INTO tasks (title) VALUES ($1) RETURNING id;`
	err := r.DB.QueryRowContext(ctx, q, title).Scan(&id)
	return id, err
}

func (r *Repo) ListTasks(ctx context.Context) ([]Task, error) {
	const q = `SELECT id, title, done, created_at FROM tasks ORDER BY id;`
	rows, err := r.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
	const q = `SELECT id, title, done, created_at FROM tasks WHERE done = $1 ORDER BY id;`
	rows, err := r.DB.QueryContext(ctx, q, done)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) FindByID(ctx context.Context, id int) (*Task, error) {
	const q = `SELECT id, title, done, created_at FROM tasks WHERE id = $1;`
	var t Task
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
```

### 3.3. `main.go` — фрагменты (запуск, вставка, вывод списка)

```go
func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:1111@localhost:5432/tipmaga_pz5?sslmode=disable"
	}
	fmt.Println("DSN:", dsn)

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()

	repo := NewRepo(db)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	titles := []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}
	for _, title := range titles {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask error: %v", err)
		}
		log.Printf("Inserted task id=%d (%s)", id, title)
	}

	ctxList, cancelList := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelList()

	tasks, err := repo.ListTasks(ctxList)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}

	fmt.Println("\n=== Tasks ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}
}
```

## 4. Ответы на вопросы

### 4.1. Что такое пул соединений `*sql.DB` и зачем его настраивать?

`*sql.DB` в Go — это не одно соединение, а управляемый пул TCP-соединений с PostgreSQL:

- При вызове `Query`/`Exec` из пула берётся свободное соединение, а после завершения запроса возвращается обратно.
- Пул создаёт соединения «лениво» — под нагрузкой, но не более `MaxOpenConns`.
- Один экземпляр `*sql.DB` рассчитан на всю программу и разделяется между goroutines: все запросы конкурентно ходят через общий набор реальных соединений.

Настройка нужна, чтобы поведение под нагрузкой было предсказуемым:

| Настройка | Значение | Зачем |
|---|---|---|
| `SetMaxOpenConns(10)` | максимум 10 одновременных соединений | защита PostgreSQL от исчерпания слотов `max_connections` и памяти; ограничение параллелизма |
| `SetMaxIdleConns(5)` | 5 соединений держатся «тёплыми» | следующая серия запросов не тратит время на handshake/TLS; при этом 5 лишних соединений не удерживают ресурсы БД |
| `SetConnMaxLifetime(30m)` | соединение живёт максимум 30 минут | пул периодически закрывает и пересоздаёт соединения — работает балансировка нагрузки, не накапливаются «старые» сессии с устаревшими `SET`-настройками, переживают рестарты/миграции БД |

### 4.2. Почему используем плейсхолдеры `$1`, `$2`?

1. **Защита от SQL-инъекций.** Значения передаются драйвером как данные (prepared statement), а не склеиваются в строку SQL — пользовательский ввод не может изменить структуру запроса.
2. **Правильная типизация.** Драйвер корректно экранирует и сериализует значения (кавычки, спецсимволы, NULL, бинарные данные) — не нужно вручную экранировать строки.
3. **Читаемость и переработка.** `INSERT INTO tasks (title) VALUES ($1)` наглядно отделяет SQL-логику от данных; PostgreSQL может кэшировать план запроса (prepared statement) и переиспользовать его.
4. **Корректность в многоязычном вводе.** Заголовок «Сделать ПЗ №5» с кириллицей и спецсимволами попадает в БД в неизменном виде именно благодаря параметризованным запросам.

### 4.3. Чем `Query`, `QueryRow` и `Exec` отличаются?

| Метод | Что делает | Возвращает | Когда использовать |
|---|---|---|---|
| `db.Query` / `QueryContext` | выполняет запрос и читает **несколько строк** | `*sql.Rows` — итерируемый набор, его закрывают (`defer rows.Close()`) и проверяют `rows.Err()` | `SELECT` списком: `ListTasks`, `ListDone` |
| `db.QueryRow` / `QueryRowContext` | ожидает **ровно одну строку** (или ошибку `sql.ErrNoRows`) | `*sql.Row` — разовый `Scan` | `SELECT` одного элемента: `FindByID`, а также `INSERT ... RETURNING id` в `CreateTask` |
| `db.Exec` / `ExecContext` | выполняет запрос **без возврата строк** (INSERT/UPDATE/DELETE) | `sql.Result`: `LastInsertId()` и `RowsAffected()` | изменение данных, когда не нужен `RETURNING`; в этом ПЗ вставка написана через `QueryRow` + `RETURNING id`, чтобы сразу получить сгенерированный `SERIAL`-id |

Общее у всех трёх: принимают контекст (`*Context`-варианты), аргументы-параметры, возвращают ошибку; `Query`/`QueryRow` отличаются только количеством ожидаемых строк.

### 4.4. Обоснование транзакций и настроек пула

**Транзакции.** В текущей реализации каждая операция — атомарный одиночный запрос (`INSERT ... RETURNING`, `SELECT`), который PostgreSQL выполняет атомарно по умолчанию (autocommit), поэтому явный `BEGIN/COMMIT` не требуется. Тем не менее транзакции — необходимый механизм для:

- **согласованности нескольких записей**: если нужно будет «создать задачу + добавить метку/комментарий в отдельную таблицу», обе записи должны либо обе применись, либо откатиться;
- **консистентных обновлений** (`UPDATE tasks SET done=TRUE WHERE id=$1` вместе с аудит-записью).

В Go это `tx, _ := db.BeginTx(ctx, nil)`; далее — `tx.QueryContext` / `tx.ExecContext`; `tx.Commit()` / `tx.Rollback()` (или `defer tx.Rollback()` как защита от ошибки). Транзакция использует **одно соединение пула** на всё своё время — поэтому её надо держать короткой, иначе она блокирует слот пула и снижает пропускную способность.

**Настройки пула.**

- `MaxOpenConns(10)` — для локального приложения 10 одновременных запросов более чем достаточно; если бы все goroutines создавали собственные соединения, PostgreSQL получил бы N соединений от одного клиента и мог бы исчерпать `max_connections`.
- `MaxIdleConns(5)` — «теплый» запас: половина соединений не закрывается между пиками нагрузки, что убирает латентность на handshake; вторая половина закрывается, чтобы не держать БД-ресурсы зря.
- `ConnMaxLifetime(30m)` — ротация соединений: защищает от разбалансировки нагрузки на нескольких серверах БД, от «зависших» сессий и от накопления устаревших session-настроек; 30 минут — разумный компромисс между стоимостью пересоздания и свежестью соединений.
- `Ping` с таймаутом 2 c при старте — быстрая проверка живости БД до начала работы программы (fail fast), чтобы ошибка соединения не проявлялась в первом же запросе.
