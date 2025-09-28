package db

import (
    "log"
    "time"

    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

var globalDB *gorm.DB

func Init(dsn string) error {
    gormLogger := logger.New(log.New(logger.Default.LogWriter, "", 0), logger.Config{
        SlowThreshold:             200 * time.Millisecond,
        LogLevel:                  logger.Warn,
        IgnoreRecordNotFoundError: true,
        Colorful:                  true,
    })

    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: gormLogger})
    if err != nil {
        return err
    }
    globalDB = db
    return nil
}

func GetDB() *gorm.DB {
    return globalDB
}


