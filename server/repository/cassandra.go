package repository

import (
	"fmt"

	"github.com/gocql/gocql"
)

var DB *gocql.Session

func Connect() error {
	cluster := gocql.NewCluster("127.0.0.1")
	cluster.Keyspace = "stock_keyspace"

	session, err := cluster.CreateSession()
	if err != nil {
		return err
	}

	DB = session

	fmt.Println("Connected to Cassandra")

	return nil
}
