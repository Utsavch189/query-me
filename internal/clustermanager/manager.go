package clustermanager

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/Utsavch189/QueryMe/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

var CreateTableStatements = []string{
	`
	CREATE TABLE IF NOT EXISTS balance_sheet_std (
        co_code     INTEGER     NOT NULL,
        metric      TEXT        NOT NULL,
        level       INTEGER     NOT NULL,
        year        TEXT        NOT NULL,
        value       NUMERIC,
        flag        TEXT DEFAULT 'insert',
        createdAt   TEXT DEFAULT CURRENT_TIMESTAMP,
        updatedAt   TEXT DEFAULT CURRENT_TIMESTAMP,
        PRIMARY KEY (co_code, metric, year, level)
    );
	`,
}

func InitPrimaryDB(primary_db string, cluster_base string) (*models.PrimaryDB, error) {
	if err := os.MkdirAll(cluster_base, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}
	primary_db_path := fmt.Sprintf("%s/%s", cluster_base, primary_db)
	db, err := sql.Open("sqlite3", primary_db_path)
	if err != nil {
		return nil, err
	}
	dbConfig := &models.PrimaryDB{
		DB:   db,
		Name: primary_db,
		Path: primary_db_path,
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	for _, stmt := range CreateTableStatements {
		_, err := tx.Exec(stmt)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to execute statement: %v; error: %w", stmt, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return dbConfig, nil
}

func CreateReplica(primaryPath, replicaPath string) error {
	db, err := sql.Open("sqlite3", primaryPath)

	if err != nil {
		return err
	}
	defer db.Close()

	if _, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);"); err != nil {
		return err
	}

	stmt := fmt.Sprintf("VACUUM INTO '%s';", replicaPath)
	_, err = db.Exec(stmt)
	return err
}

func GetReplicas(primary_db_path string, replica_count int, cluster_base string, cluster models.Cluster) error {

	for i := 0; i < replica_count; i++ {
		replica := fmt.Sprintf("replica-%d.db", i+1)
		replica_db_path := fmt.Sprintf("%s/%s", cluster_base, replica)
		if err := CreateReplica(primary_db_path, replica_db_path); err != nil {
			return err
		}
		db, err := sql.Open("sqlite3", replica_db_path)
		if err != nil {
			return err
		}

		db.Exec("PRAGMA journal_mode=WAL;")
		db.Exec("PRAGMA synchronous=NORMAL;")
		db.Exec("PRAGMA cache_size=100000;")
		db.Exec("PRAGMA wal_autocheckpoint=10000;")
		db.Exec("PRAGMA temp_store=MEMORY;")

		cluster.Replicas[i] = &models.Replica{
			DB:         db,
			Number:     i + 1,
			AvgLatency: 0,
			Name:       replica,
			Path:       replica_db_path,
		}
	}
	return nil
}
