# Task Manager

REST API для управления проектами и задачами.

Проект реализован на Go и использует:

* Go 1.24+
* PostgreSQL
* JWT-аутентификацию
* Чистое разделение на слои:

  * repository
  * service
  * transport/http

## Возможности

* Регистрация пользователя
* Авторизация через JWT
* Создание проектов
* Получение списка проектов
* Создание задач
* Получение списка задач
* Получение задачи по ID
* Изменение задачи
* Изменение статуса задачи
* Просмотр доски проекта


# Клонирование проекта

```bash
git clone https://github.com/AL1ATE/task-manager.git

cd task-manager
```


# Установка зависимостей

```bash
go mod tidy
```


# Настройка окружения


## Запуск

```bash
docker compose up -d
```

Проверить контейнеры:

```bash
docker ps
```

## Запуск приложения

```bash
go run ./cmd
```

После запуска сервер будет доступен:

```text
http://localhost:8080
```


## Миграции

Миграции запускаются автоматически при старте приложения.

Файлы миграций находятся в каталоге:

```text
migrations/
```


# API (endpoint)

## Авторизация

### Регистрация

```http
POST /v1/auth/register
```

Пример:

```bash
curl -X POST http://localhost:8080/v1/auth/register \
-H "Content-Type: application/json" \
-d '{}'
```


### Получение страницы логина

```http
GET /v1/auth/login
```


### Логин

```http
POST /v1/auth/login
```


### Получение токена

```http
POST /v1/auth/token
```


## Проекты

### Получить список проектов

```http
GET /v1/projects
```

```bash
curl -X GET http://localhost:8080/v1/projects \
-H "Authorization: Bearer TOKEN"
```


### Создать проект

```http
POST /v1/projects
```

```bash
curl -X POST http://localhost:8080/v1/projects \
-H "Authorization: Bearer TOKEN" \
-H "Content-Type: application/json" \
-d '{}'
```


## Задачи

### Получить список задач

```http
GET /v1/tasks
```


### Создать задачу

```http
POST /v1/tasks
```


### Получить задачу по ID

```http
GET /v1/tasks/{taskId}
```


### Обновить задачу

```http
PATCH /v1/tasks/{taskId}
```

---

### Изменить статус задачи

```http
POST /v1/tasks/{taskId}/status
```


## Доска проекта

### Получить доску проекта

```http
GET /v1/board
```


### Получить доску по ID

```http
GET /v1/board/{id}
```


# Запуск тестов

Запуск всех тестов:

```bash
go test ./...
```

Запуск одного пакета:

```bash
go test ./internal/service
```

Подробный вывод:

```bash
go test -v ./...
```

Проверка покрытия:

```bash
go test -cover ./...
```