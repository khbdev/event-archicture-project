package rabbitmq

import (
	"log"

	"github.com/streadway/amqp"
)

func Publish(payload []byte) error {
 conn, err := amqp.Dial("amqp://azizbek:12345@localhost:5672/")

    if err != nil {
        return err
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        return err
    }
    defer ch.Close()

    q, err := ch.QueueDeclare(
        "order_events", true, false, false, false, nil,
    )
    if err != nil {
        return err
    }

    err = ch.Publish(
        "", q.Name, false, false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        payload,
        },
    )
    if err != nil {
        return err
    }

    log.Println("Event published:", string(payload))
    return nil
}
