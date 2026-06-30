## Тестовое задание 

[Постановка задачи](/Задание%20golang.pdf)

## Запуск

- Загрузка репозитория:

```
git clone https://github.com/DDmit04/test.git
cd test
```

- Создать и заполнить файлы `.env` и `config.env` по образцу `.template` файлов
- Запуск контейенров:
```
docker-compose up -d
```

Сборка образа самостоятельно: 
- Создать и заполнить файлы `.env` и `config.env` по образцу `.template` файлов
- Запустить сборку:
```
cd ./build
make build
```
## Тестирование
```
go test -v ./...
```

## Docker-compose
```
version: "3"
services:

  wallet:
    image: docker.io/ddmit04/test:0.0.1
    restart: always
    ports:
      - "${HOST_PORT}:${CONTAINER_PORT}"
    environment:
      - PORT=${CONTAINER_PORT}
      - POSTGRES_USER=${POSTGRES_USER}
      - POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
      - PGDATABASE=${POSTGRES_DB}
    env_file: ./config.env
    depends_on:
      postgres:
        condition: service_healthy

  postgres:
    image: "postgres:15"
    restart: always
    environment:
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
      POSTGRES_DB: ${POSTGRES_DB}
    env_file: ./config.env
    volumes:
      - <путь до директории хранения даных БД>:/var/lib/postgresql/data
    healthcheck:
      test: [ "CMD-SHELL", "pg_isready -U $${POSTGRES_USER} -d $${POSTGRES_PASSWORD}" ]
      interval: 5s
      timeout: 5s
      retries: 5
```
## Конфиг приложения - `config.env`
```
# хост для запуска HTTP сервара go-chi
HOST=0.0.0.0
# порт для запука приложения (перпеписываеится значением из CONTAINER_PORT .env)
PORT=80

# данные для подключения к БД
PG_HOST=postgres
PG_PORT=5432
PG_SCHEMA=test

# значения для БД, которые затрутся значениями из .env (оставлены для локального запуска)
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
# из POSTGRES_DB .env
PG_DATABASE=test

# данные для настройки пула соединений БД
PG_MAX_CONNS=100
PG_MAX_CONN_IDLE_TIME=36000

# Pg схема, в рамках которой будет работать модуль
PG_SCHEMA=test

# уровень логирования - INFO, WARNING, DEBUG
LOG_LEVEL=DEBUG
```

## Конфиг для локальной сборки - `.env`
```
# Порт хоста, на котором будет доступно запускатся приложение
HOST_PORT=80
# Порт приложения внутри контейнера (переписывает PORT из config.env)
CONTAINER_PORT=80

# данные для БД
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=test
```

## Api

### Получение информации о счёте

`GET api/v1/wallets/{Id}`

Где
- `Id` - идентефикатор счёта в виде UUID4

Ответ:
```json
{
  "valletId": "9dbf954f-31f1-4c22-b5f1-4a166970d86d",
  "amount": 1000
}
```

Где:
- `valletId` - идентефикатор счёта в виде UUID
- `amount` - количество средств на счету, участвующих в операции

Ошибки:
- 400 - если передан невалидный `Id`
- 404 - если счёта с таким `Id` не существует


### Изменение информации о счёте

`POST api/v1/wallet`

Тело:
```json
{
  "valletId": "9dbf954f-31f1-4c22-b5f1-4a166970d86d",
  "operationType": "WITHDRAW",
  "amount": 1000
}
```

Где:
- `valletId` - уникальный идентефикатор счёта в виде UUID
- `operationType` - тип операции со счётом
  - `WITHDRAW` - изъятие средств со счёта
  - `DEPOSIT` - пополнение средств на счету
- `amount` - количество средств, участвующих в операции, число больше 0

Ответ: аналогичен [ответу получению информации о счёте](#получение-информации-о-счёте)

Ошибки:
- 400 - если передан невалидный `valletId`/`operationType`/`amount`
- 404 - если счёта с таким `Id` не существует