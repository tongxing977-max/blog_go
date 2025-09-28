package config

import (
    "log"
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    Port     string
    MySQLDSN string
    GinMode  string
}

func Load() Config {
    _ = godotenv.Load()
    fmt.Println(os.Getenv("MYSQL_DSN"))

    cfg := Config{
        Port:     getEnv("PORT", "8080"),
        MySQLDSN: getEnv("MYSQL_DSN", "root:password@tcp(127.0.0.1:3306)/star_blog?charset=utf8mb4&parseTime=True&loc=Local"),
        GinMode:  getEnv("GIN_MODE", "release"),
    }
    if cfg.MySQLDSN == "" {
        log.Println("warning: MYSQL_DSN is empty")
    }
    return cfg
}

func getEnv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}


