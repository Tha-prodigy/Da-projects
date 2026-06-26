package main

import "fmt"

type User struct {
	userName      string
	password      string
	AccountNumber int
	Balance       float64
}

// var UserMap map[string]User
var UserMap = map[string]User{
	"Daniel":  User{userName: "Daniel", password: "1234", AccountNumber: 1001, Balance: 40000},
	"Michael": User{userName: "Michael", password: "2345", AccountNumber: 1002, Balance: 5000},
}

var userMapByAccount = map[int]User{
	1001: User{userName: "Daniel", AccountNumber: 1001, Balance: 40000},
	1002: User{userName: "Michael", AccountNumber: 1002, Balance: 5000},
}

// validate user's username and password
func authenticateUser(u, passWord string) (bool, User) {
	// var user User

	userDetails, _ := UserMap[u]
	if passWord != userDetails.password {
		// fmt.Println("Incorrect password...")
		return false, User{}
	}

	return true, userDetails

}

// Validate user's account number
func authenticatAccountNum(acct int) (bool, string) {
	details, exist := userMapByAccount[acct]
	if !exist {
		fmt.Println("This account number non-existent, please enter a valid account number...")
		return false, ""
	}
	return true, details.userName
}
