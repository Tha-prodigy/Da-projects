package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func transferFunds(userDetails *User, amount float64, receiver *User) {

	if int(userDetails.Balance) < int(amount) {
		fmt.Print("Thief, insufficient amount.\n")
		return

	}
	userDetails.Balance -= amount
	receiver.Balance += amount

	saveToJson()

	fmt.Printf("You have successfully transfered $%f to %s. Your new balance is $%f\n", amount, receiver.UserName, userDetails.Balance)

}

func deposit(user *User, amount float64) {
	// userDetails := userMapByAccount[accountNum]
	user.Balance += amount
	fmt.Println(user.Balance)
	saveToJson()
	fmt.Printf("Your deposit has been successfully made.\nYour account has been credited with %f. Your new account balance is %f\n", amount, user.Balance)
}

func viewAccount(user *User) {
	fmt.Printf("Account balance is: %.2f\n", user.Balance)
}

func withdrawFunds(user *User, amount float64) {
	user.Balance -= amount
	saveToJson()
	fmt.Printf("You succesfully made a withdrawal of %.2f.\nYour updated account balance is %.2f.", amount, user.Balance)
}

func createNewUser(username, password string, newAccount int) (bool, *User) {
	_, existsAlready := UserMap[username]
	if existsAlready {
		return false, &User{}
	}
	newAccount++

	newUser := &User{UserName: username, Password: password, AccountNumber: newAccount, Balance: 0}
	UserMap[username] = newUser
	userMapByAccount[newAccount] = newUser
	saveToJson()
	fmt.Println(newUser.UserName)
	return true, newUser
}

func saveToJson() {
	var users []User
	for _, u := range UserMap {
		users = append(users, *u)

	}
	j, err := json.Marshal(users)
	if err != nil {
		fmt.Println("Erro!, couldn't parse object to json.")
		return
	}
	err2 := os.WriteFile("user.json", j, 0422)
	if err2 != nil {
		fmt.Println("Panic!, couldn't write file...")
		return
	}

}
