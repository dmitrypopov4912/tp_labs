запуск:
```bash
docker run --name tp-lab7-postgres \
    -e POSTGRES_USER=labuser \
    -e POSTGRES_PASSWORD=labpass \
    -e POSTGRES_DB=lab7 \
    -p 127.0.0.1:5435:5432 \
    -d postgres:16
```
```bash
docker start tp-lab7-postgres
```
из ./lab7
```bash
export DATABASE_URL='postgres://labuser:labpass@127.0.0.1:5435/lab7?sslmode=disable'
go run .
```