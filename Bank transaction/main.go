package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	var userName, newUser, password, newPassword, option1, option string
	var receiver User
	var newAccountNum int = 1001
	var amount float64
	var users []User

	for {
		fmt.Println("==================== Welcome! ====================")
		userDb, err := os.ReadFile("user.json")
		if err != nil {
			fmt.Println("Panic!, couldn't parse file")
			return
		}
		err2 := json.Unmarshal(userDb, &users)
		if err2 != nil {
			fmt.Println("Error!, couldn't parse json file to object")
			return
		}
		for i := range users {
			u := &users[i]
			UserMap[u.UserName] = u
			userMapByAccount[u.AccountNumber] = u
		}

		fmt.Println("Press 0 to open a new account.")
		fmt.Println("Press 1 to login.")
		fmt.Scan(&option1)
		if option1 == "0" {

			fmt.Println("let's get started.\nPlease create a username:")
			fmt.Scan(&newUser)
			fmt.Println("Create a password:")
			fmt.Scan(&newPassword)
			for _, u := range UserMap {
				if newAccountNum < u.AccountNumber {
					newAccountNum = u.AccountNumber
				}

			}
			// create new users
			cr, newUserDetails := createNewUser(newUser, newPassword, newAccountNum)
			if cr == false {
				fmt.Println("This username already exists and cannot be reassigned")

			} else {
				fmt.Println("===============================================")
				fmt.Println("         ACCOUNT CREATED SUCCESSFULLY           ")
				fmt.Println("===============================================")
				fmt.Printf("Welcome, %s!.\nYour account number is: %d\nAvailable balance is: %.2f\nPlease keep your account safe\nThank you for banking with us\n", newUserDetails.UserName, newUserDetails.AccountNumber, newUserDetails.Balance)
				return
			}

		} else {
			// user login
			fmt.Println("Enter your username:")
			fmt.Scan(&userName)
			fmt.Println("=========== Enter your password to complete login ==========")
			fmt.Scan(&password)

			// validate user
			auth, userDetails := authenticateUser(userName, password)
			if auth == false {
				fmt.Println("Invalid username or password")
				return
			}
			for {
				// user select option
				fmt.Printf("------------------>>> Welcome %s <<<---------------------\n", userDetails.UserName)
				fmt.Println("Please select an option...")
				fmt.Println("1. Make a transfer")
				fmt.Println("2. Make a withdrawal")
				fmt.Println("3. Make a deposit ")
				fmt.Println("4. View account balance")
				fmt.Println("5. To exit")

				fmt.Scan(&option)

				switch option {
				case "1":
					fmt.Println("Enter receiver account number:")
					fmt.Scan(&receiver.AccountNumber)
					auth, receive := authenticatAccountNum(receiver.AccountNumber)
					if auth != true {
						fmt.Println("Account number is non- existent, please enter a valid account number.")
						return
					}
					fmt.Printf("This account belongs to %s\n", receive.UserName)
					fmt.Println("Enter amount:")

					fmt.Scan(&amount)
					transferFunds(userDetails, amount, receive)
				case "2":
					withdrawFunds(userDetails, amount)
				case "3":
					fmt.Println("Enter the you would like to deposit.")
					fmt.Scan(&amount)

					deposit(userDetails, amount)
				case "4":
					viewAccount(userDetails)
				default:
					return
				}

			}
		}
	}
}
