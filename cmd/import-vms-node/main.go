// Command import-vms-node 创建最小VMS节点表并幂等写入用户确认的本地节点。
package main

import (
	"context"
	"fmt"
	"log"

	"webmims-api/config"
	"webmims-api/internal/database"
)

// main 在事务中创建VMS节点表并插入127.0.0.1:16634。
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(context.Background(), cfg.MySQL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS s_mims_vms_node (
vmsUrl varchar(64) NOT NULL PRIMARY KEY
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	if err != nil {
		log.Fatal(err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO s_mims_vms_node(vmsUrl) VALUES(?) ON DUPLICATE KEY UPDATE vmsUrl=VALUES(vmsUrl)`, "127.0.0.1:16634")
	if err != nil {
		log.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("vms_node=127.0.0.1:16634")
}
