package main

import (
	"event-archicture/config"
	"event-archicture/models"
	"event-archicture/repostory"
	"event-archicture/worker"
	"log"

	
)

func main(){
	db := config.NewMySQL()
	go worker.StartWorker(db)

	order := models.Order{
		UserID: 1,
		ProductID: 101,
		Quantity: 23,
	}
	err := repostory.CreateOrder(db, order)
	if err != nil {
		log.Fatal(err)
	}
	  log.Println("Order created and outbox event saved")
    select {}
}

