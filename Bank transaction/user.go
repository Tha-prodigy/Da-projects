package main

type User struct {
	UserName      string  `json:"username"`
	Password      string  `json:"password"`
	AccountNumber int     `json:"accountnumber"`
	Balance       float64 `json:"balance"`
}

// var UserMap map[string]User
var UserMap = map[string]*User{}

var userMapByAccount = map[int]*User{}

// validate user's username and password
func authenticateUser(u, passWord string) (bool, *User) {
	// var user User

	userDetails, _ := UserMap[u]
	if passWord != userDetails.Password {
		// fmt.Println("Incorrect password...")
		return false, &User{}
	}

	return true, userDetails

}

// Validate user's account number
func authenticatAccountNum(acct int) (bool, *User) {
	details, exist := userMapByAccount[acct]
	if !exist {
		// fmt.Println("This account number non-existent, please enter a valid account number...")
		return false, &User{}
	}
	return true, details
}
