package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Utsavch189/QueryMe/config"
	"github.com/Utsavch189/QueryMe/internal/clustermanager"
	"github.com/Utsavch189/QueryMe/internal/gateway"
	"github.com/Utsavch189/QueryMe/internal/models"
)

func main() {
	cfg, err := config.LoadConfig("system_config.yaml")
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	config.InitLoggers(cfg.Logs.Dir)

	primary_db, err := clustermanager.InitPrimaryDB(
		cfg.Cluster.PrimaryDB,
		cfg.Cluster.BasePath,
	)
	if err != nil {
		log.Fatal("Error init primary db:", err)
	}
	primary_db.DB.Close()

	config.InitCache()

	cluster := &models.Cluster{Replicas: make([]*models.Replica, cfg.Replica.MaxReplica)}

	err = clustermanager.GetReplicas(
		primary_db.Path,
		cfg.Replica.MaxReplica,
		cfg.Cluster.BasePath,
		*cluster,
	)

	if err != nil {
		log.Fatal("Error init replica db:", err)
	}

	for _, c := range cluster.Replicas {
		defer c.DB.Close()
	}

	http.HandleFunc("/query", func(w http.ResponseWriter, r *http.Request) {
		gateway.QueryHandler(w, r, cluster)
	})

	log.Printf("Server started on :%d\n", cfg.Server.Port)
	uri := fmt.Sprintf(":%d", cfg.Server.Port)
	http.ListenAndServe(uri, nil)
}
