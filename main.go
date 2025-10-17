package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"practice4/db"
	"practice4/models"
	"practice4/services"
)

func main() {
	database := db.Connect()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Menu ===")
		fmt.Println("1️ Show all users")
		fmt.Println("2️ Add new user")
		fmt.Println("3️ Find user by ID")
		fmt.Println("4️ Transfer money")
		fmt.Println("5️ Exit")
		fmt.Print("Choose an action: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			users, _ := services.GetAllUsers(database)
			fmt.Println("\nUser list:")
			for _, u := range users {
				fmt.Printf("%d. %s (%s) — balance: %.2f\n", u.ID, u.Name, u.Email, u.Balance)
			}

		case "2":
			fmt.Print("Name: ")
			name, _ := reader.ReadString('\n')
			fmt.Print("Email: ")
			email, _ := reader.ReadString('\n')
			fmt.Print("Balance: ")
			balanceStr, _ := reader.ReadString('\n')

			name = strings.TrimSpace(name)
			email = strings.TrimSpace(email)
			balanceStr = strings.TrimSpace(balanceStr)

			balance, _ := strconv.ParseFloat(balanceStr, 64)
			user := models.User{Name: name, Email: email, Balance: balance}
			if err := services.InsertUser(database, user); err != nil {
				fmt.Println("Error adding:", err)
			} else {
				fmt.Println("The user has been successfully registered!")
			}

		case "3":
			fmt.Print("Enter ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))

			user, err := services.GetUserByID(database, id)
			if err != nil {
				fmt.Println("User not found!")
			} else {
				fmt.Printf("🔎 %d. %s (%s) — balance: %.2f\n", user.ID, user.Name, user.Email, user.Balance)
			}

		case "4":
			fmt.Print("Sender ID: ")
			fromStr, _ := reader.ReadString('\n')
			fmt.Print("Recipient ID: ")
			toStr, _ := reader.ReadString('\n')
			fmt.Print("ransfer amount: ")
			amountStr, _ := reader.ReadString('\n')

			fromID, _ := strconv.Atoi(strings.TrimSpace(fromStr))
			toID, _ := strconv.Atoi(strings.TrimSpace(toStr))
			amount, _ := strconv.ParseFloat(strings.TrimSpace(amountStr), 64)

			if err := services.TransferBalance(database, fromID, toID, amount); err != nil {
				fmt.Println("Translation error:", err)
			} else {
				fmt.Println("Translation completed successfully!")
			}

		case "5":
			fmt.Println("Bye, Bye")
			return
		default:
			fmt.Println("Incorrect input, please try again.")
		}
	}
}
