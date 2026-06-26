package main

import "fmt"

func main() {
	var userName, password, option string
	var receiver User
	var amount float64
	fmt.Println("==================== Enter username to Login ====================")
	fmt.Scan(&userName)
	fmt.Println("=========== Enter your password to complete login ==========")
	fmt.Scan(&password)

	// validate user
	auth, userDetails := authenticateUser(userName, password)
	if auth == false {
		fmt.Println("Invalid password")
		return
	}
	fmt.Printf("------------------>>> Welcome %s <<<---------------------\n", userDetails.userName)
	fmt.Println("Please select an option...")
	fmt.Println("1. Make a transfer")
	fmt.Println("2. Make a withdrawal")
	fmt.Println("3. Make a deposit ")
	fmt.Println("4. View account balance")

	fmt.Scan(&option)

	switch option {
	case "1":
		fmt.Println("Enter receiver account number:")
		fmt.Scan(&receiver.AccountNumber)
		auth, receiverName := authenticatAccountNum(receiver.AccountNumber)
		if auth != true {
			fmt.Println("Account number is non- existent, please enter a valid account number.")
			return
		}
		fmt.Printf("This account belongs to %s\n", receiverName)
		fmt.Println("Enter amount:")

		fmt.Scan(&amount)
		transferFunds(userName, amount, receiverName)
		// case "2":
		// 	withdrawFunds()
	case "3":
		fmt.Println("Enter the you would like to deposit.")
		fmt.Scan(&amount)

		deposit(userDetails.Balance, amount)
		// case "4":
		// 	viewAccount()
		// }

	}
}
