# Go Logger

Zap-based logger used in [AZF](https://github.com/aruncs31s/azf).

## GORM v2

`gologger` includes an adapter for GORM v2's `logger.Interface`, so you can pass
`gologger.GormLogger` directly in `gorm.Config`:

```go
package main

import (
	"github.com/aruncs31s/gologger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	gologger.InitLogger()
	defer gologger.Sync()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gologger.GormLogger,
	})
	_ = db
	_ = err
}
```

For custom behavior, create your own instance (e.g. log all SQL, ignore
`ErrRecordNotFound`):

```go
gormLogger := gologger.NewGormLogger(logger.Config{
	SlowThreshold:             200 * time.Millisecond,
	LogLevel:                  logger.Info,
	IgnoreRecordNotFoundError: true,
})

db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: gormLogger})
```

You can also attach a context-specific zap logger using
`gologger.WithZapLogger(ctx, zapLogger)`; GORM calls will use that logger when a
context carries one.
