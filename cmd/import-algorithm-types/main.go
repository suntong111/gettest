// Command import-algorithm-types 把用户确认的真实算法字典幂等写入数据库。
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"

	"webmims-api/config"
	"webmims-api/internal/database"
)

// main 创建独立算法字典表并按确认顺序写入九条真实类型。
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
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS s_mims_algorithm_type (
uuid varchar(64) NOT NULL PRIMARY KEY,
name varchar(64) NOT NULL,
sortOrder int NOT NULL,
UNIQUE KEY uk_algorithm_type_name(name),
UNIQUE KEY uk_algorithm_type_sort(sortOrder)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	if err != nil {
		log.Fatal(err)
	}
	names := []string{"区域入侵", "安全帽检测", "大块煤检测", "堆煤检测", "护帮检测", "护帮分级", "皮带站人", "异物石块", "刮板机检测"}
	for index, name := range names {
		_, err = tx.ExecContext(ctx, `INSERT INTO s_mims_algorithm_type(uuid,name,sortOrder) VALUES(?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),sortOrder=VALUES(sortOrder)`, newUUID(), name, index+1)
		if err != nil {
			log.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("algorithm_types=%d\n", len(names))
}

// newUUID 生成算法字典主键。
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
