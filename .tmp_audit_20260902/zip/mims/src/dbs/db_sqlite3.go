package dbs

import (
	//	"errors"

	"biliver.com/easygo/dbopt"
)

type DbSqlite3 struct {
	client dbopt.Sqlite3Client
}

func (c *DbSqlite3) Init(addr string, user string, pwd string, name string) error {

	c.client.DbAddr = addr
	c.client.DbUser = user
	c.client.DbPasswd = pwd
	c.client.DbName = name

	err := c.client.InitDBConn()
	if err != nil {
		return err
	}

	return nil
}

func (c *DbSqlite3) Close() error {

	return c.client.CloseDBConn()
}
