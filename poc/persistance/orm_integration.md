# ORM integration (short)

The POC scripts use native drivers on purpose (transparent timing), but the
AREA project uses **Go + GORM**, with PostgreSQL as the chosen database. GORM
runs in the Go service that owns the database — the frontend/UI does not use
the ORM directly, it goes through the API.

| Database | GORM layer | Notes |
|---|---|---|
| PostgreSQL | `gorm.io/gorm` + `gorm.io/driver/postgres` | Chosen for the project; full GORM support. |
| SQLite | `gorm.io/driver/sqlite` | Zero setup; handy for local tests. |
| MySQL | `gorm.io/driver/mysql` | Works with the same model, only DSN/driver change. |
| MongoDB | not supported by GORM | Use the official `go.mongodb.org/mongo-driver` instead. |

**One logical model, one DSN per driver**

```text
host=localhost user=poc password=poc dbname=poc port=5432 sslmode=disable  (postgres)
file:data/poc.sqlite3?_foreign_keys=on                                   (sqlite)
root:root@tcp(localhost:3306)/poc?charset=utf8mb4&parseTime=True         (mysql)
mongodb://poc:root@localhost:27017/?authSource=admin                     (mongo-go-driver)
```

**Same operation via GORM (the three SQL databases)**

```go
package main

import (
    "fmt"
    "os"
    "time"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

type User struct {
    ID        uint      `gorm:"primaryKey;column:id" json:"id"`
    Name      string    `gorm:"column:name;size:100" json:"name"`
    Email     string    `gorm:"column:email;size:200" json:"email"`
    CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (User) TableName() string { return "users" }

func main() {
    dsn := os.Getenv("DATABASE_URL")
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil { panic(err) }

    db.AutoMigrate(&User{}) // development only, see migrations below

    user := User{Name: "Dave", Email: "dave@example.com"}
    db.Create(&user)
    db.Where("email = ?", user.Email).First(&user)
    fmt.Println(user)
}
```

**Same operation for MongoDB (no GORM)**

```go
client, _ := mongo.Connect(ctx, options.Client().ApplyURI(uri))
users := client.Database("poc").Collection("users")
users.InsertOne(ctx, bson.M{"id": 4, "name": "Dave", "email": "dave@example.com"})
users.FindOne(ctx, bson.M{"email": "dave@example.com"})
```

**Migrations:** in development use GORM's `AutoMigrate(&User{})`, which adds
missing columns such as `created_at`. In production prefer explicit SQL
migrations (the equivalent of `03_migration.sql`) with a tool like
`golang-migrate`, so the change is reviewable and repeatable. MongoDB needs an
explicit `UpdateMany(..., bson.M{"$set": ...})` like `common/migrations/migrate.py`.

| | Effort | Type safety | Concurrency |
|---|---|---|---|
| GORM (PostgreSQL / SQLite / MySQL) | low, one Go model for 3 DBs | strong (typed Go structs) | context-aware; goroutines and a connection pool |
| mongo-go-driver | low, no schema to sync | weak (BSON documents are dynamic) | context-aware, native async-style calls |

Takeaway: with PostgreSQL chosen, one Go model + one DSN covers the project;
GORM's `AutoMigrate` handles additive changes in development, explicit SQL
migrations handle production, and MongoDB would need a separate driver/model.
