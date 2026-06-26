package main

import "fmt"

func transferFunds(name string, amount float64, receiver string) {
	userDetails := UserMap[name]
	if int(userDetails.Balance) < int(amount) {
		fmt.Print("Thief, insufficient amount.")
		return

	}
	userDetails.Balance -= amount

	fmt.Printf("You have successfully transfered $%f to %s. Your new balance is $%f\n", amount, receiver, userDetails.Balance)

}

func deposit(userBalance float64, amount float64) {
	// userDetails := userMapByAccount[accountNum]
	userBalance += amount
	fmt.Println(userBalance)
	fmt.Printf("Your deposit has been successfully made.\nYour account has been credited with %f. Your new account balance is %f\n", amount, userBalance)
}
