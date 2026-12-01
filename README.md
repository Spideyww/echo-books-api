# go-echo-library

Go + Echo негізіндегі Library REST API. `Book` бойынша CRUD (деректер жадта сақталады).

## Эндпоинттер

| Әдіс   | Жол         | Әрекет                                  |
|--------|-------------|-----------------------------------------|
| GET    | /books      | барлық кітаптар тізімі                  |
| POST   | /books      | кітап қосу                              |
| GET    | /books/:id  | бір кітапты алу                         |
| PUT    | /books/:id  | өзгерту / оқылған деп белгілеу          |
| DELETE | /books/:id  | кітапты жою                             |

## Іске қосу

```bash
go mod tidy
go run main.go
```

## Тексеру

```bash
# кітап қосу
curl -X POST localhost:3333/books -H "Content-Type: application/json" -d '{"title":"1984","author":"George Orwell","read":false}'

# барлық кітаптарды қарау
curl localhost:3333/books

# оқылған деп белгілеу (id=1)
curl -X PUT localhost:3333/books/1 -H "Content-Type: application/json" -d '{"title":"1984","author":"George Orwell","read":true}'

# жою
curl -X DELETE localhost:3333/books/1
```