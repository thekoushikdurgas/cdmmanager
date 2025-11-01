package pgclient

import (
	"fmt"
	"time"
	"vivek-ray/text_sharing/conf"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/stdlib"
	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/extra/bundebug"
)

type ConnectionConfig struct {
	Username string
	Password string
	Host     string
	Port     string
	Database string
	Debug    bool
}

type Connection struct {
	config *ConnectionConfig
	Client *bun.DB
}

func NewConnection(config *ConnectionConfig) *Connection {
	return &Connection{
		config: config,
	}
}

type ConnectionError struct {
	ErrorMessage string
}

func (c *Connection) Open() {
	if c.Client != nil {
		log.Error().Msg("Error while creating postgres db connection")
		return
	}

	uri := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=require",
		c.config.Username, c.config.Password, c.config.Host, c.config.Port, c.config.Database)
	config, err := pgx.ParseConfig(uri)
	if err != nil {
		log.Error().Msgf("Error while creating postgres db connection %v", err.Error())
		return
	}
	sqldb := stdlib.OpenDB(*config)
	c.Client = bun.NewDB(sqldb, pgdialect.New())
	if c.config.Debug {
		c.Client.AddQueryHook(bundebug.NewQueryHook(bundebug.WithVerbose(c.config.Debug)))
	}

	sqldb.SetMaxOpenConns(20)
	sqldb.SetMaxIdleConns(10)

	sqldb.SetConnMaxIdleTime(time.Minute * 2)
	sqldb.SetConnMaxLifetime(time.Minute * 2)

	err = c.Client.Ping()
	if err != nil {
		log.Error().Msgf("Error while pinging postgres db connection %v", err.Error())
		return
	}

	log.Info().Msgf("Postgres DB Connected Successfully")
}

// CloseConnection Close terminates any open connection to pgsql instance
func (c *Connection) CloseConnection() *Connection {
	err := c.Client.Close()
	if err != nil {
		log.Error().Msgf("Error while closing postgres db connection %v", err.Error())
		return nil
	}
	c.Client = nil
	return c
}

var PostgreSQLClient *Connection

func InitDB() {
	PostgreSQLClient = NewConnection(&ConnectionConfig{
		Username: conf.POSTGRES_USER,
		Password: conf.POSTGRES_PASS,
		Host:     conf.POSTGRES_HOST,
		Port:     conf.POSTGRES_PORT,
		Database: conf.POSTGRES_DB,
		Debug:    false,
	})
	PostgreSQLClient.Open()
}
