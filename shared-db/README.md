# Shared Database Repository

Standalone MySQL 8.0 and PostgreSQL 17 development databases sharing the `db-network` Docker network.

## Configuration

Copy the environment template before starting:

```sh
cp .env.example .env
```

All supported variables are listed in `.env.example`. Compose uses the documented defaults even when `.env` is absent.

## Start the databases

Start both databases:

```sh
docker compose up -d
```

Start only MySQL:

```sh
docker compose up -d mysql
```

Start only PostgreSQL:

```sh
docker compose up -d postgres
```

Wait for containers to become healthy:

```sh
docker compose ps
```

## Connections

Within Docker applications attached to `db-network`:

- MySQL: host `mysql`, port `3306`, database `app_db`, user `app_user`
- PostgreSQL: host `postgres`, port `5432`, database `app_db`, user `app_user`

Example network configuration for another Compose repository:

```yaml
networks:
  db-network:
    external: true
```

Attach the application service to the external network:

```yaml
services:
  app:
    networks:
      - db-network

networks:
  db-network:
    external: true
```

The host ports `3306` and `5432` are also available on the local machine, where MySQL/PostgreSQL host is `127.0.0.1`.

## Query data

MySQL:

```sh
docker exec -it mysql mysql -u app_user -papp_password app_db -e "SELECT * FROM items;"
```

PostgreSQL:

```sh
docker exec -it postgres psql -U app_user -d app_db -c "SELECT * FROM items;"
```

## Reset initialized volumes

The init scripts run only when an empty database volume is first created. Reset both volumes after changing files under `mysql/initdb.d` or `postgres/initdb.d`:

```sh
docker compose down -v && docker compose up -d
```

## Inspect the shared network

```sh
docker network inspect db-network
```

Both `mysql` and `postgres` containers should appear under `Containers`.
