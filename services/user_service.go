package services

import (
	"fmt"

	"practice4/models"

	"github.com/jmoiron/sqlx"
)

func InsertUser(db *sqlx.DB, user models.User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`
	_, err := db.NamedExec(query, user)
	return err
}

func GetAllUsers(db *sqlx.DB) ([]models.User, error) {
	var users []models.User
	err := db.Select(&users, "SELECT * FROM users ORDER BY id")
	return users, err
}

func GetUserByID(db *sqlx.DB, id int) (models.User, error) {
	var user models.User
	err := db.Get(&user, "SELECT * FROM users WHERE id=$1", id)
	return user, err
}

func TransferBalance(db *sqlx.DB, fromID, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}

	var sender models.User
	if err := tx.Get(&sender, "SELECT * FROM users WHERE id=$1", fromID); err != nil {
		tx.Rollback()
		return fmt.Errorf("sender not found")
	}

	if sender.Balance < amount {
		tx.Rollback()
		return fmt.Errorf("not enough funds")
	}

	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id=$2", amount, fromID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id=$2", amount, toID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
