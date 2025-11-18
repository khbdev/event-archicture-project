package worker

import (
	"database/sql"
	rabbitmq "event-archicture/rabbitMq"
	"log"
)

func StartWorker(db *sql.DB) {
    for {
        rows, err := db.Query("SELECT id, payload FROM outbox WHERE processed = false")
        if err != nil {
            log.Println("Worker error:", err)
            continue
        }

        var idsToUpdate []int64
        for rows.Next() {
            var id int64
            var payload []byte
            rows.Scan(&id, &payload)

            err := rabbitmq.Publish(payload)
            if err != nil {
                log.Println("Publish error:", err)
                continue
            }
            idsToUpdate = append(idsToUpdate, id)
        }

       
        for _, id := range idsToUpdate {
            db.Exec("UPDATE outbox SET processed = true WHERE id = ?", id)
        }
        rows.Close()
    }
}
