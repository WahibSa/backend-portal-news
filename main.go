package main

import (
	"log"
	"gonext-portal-news/config"
)

func main(){
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	_, err = cfg.ConnectionPostgres()
	if err != nil{
		log.Fatalf("Error connect to database: %v", err)
	}
}