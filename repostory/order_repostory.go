package repostory

import (
	"database/sql"
	"encoding/json"
	"event-archicture/models"
)



func CreateOrder(db *sql.DB, order models.Order) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

res, err := tx.Exec("INSERT INTO orders(user_id, product_id, quantity) VALUES (?, ?, ?)", order.UserID, order.ProductID, order.Quantity)

	if err != nil {
		tx.Rollback()
		return err
	}
	orderID, _ := res.LastInsertId()

	 event := map[string]interface{}{
        "order_id":   orderID,
        "user_id":    order.UserID,
        "product_id": order.ProductID,
        "quantity":   order.Quantity,
    }

	    payload, _ := json.Marshal(event)
		   _, err = tx.Exec("INSERT INTO outbox(aggregate_type, aggregate_id, event_type, payload) VALUES (?, ?, ?, ?)",
        "order", orderID, "OrderCreated", payload)
		   if err != nil {
        tx.Rollback()
        return err
    }
	 return tx.Commit()
}