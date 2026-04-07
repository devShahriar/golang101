package main

import (
	"fmt"
	"math/rand"

	"github.com/devShahriar/golang101/internal"
)

func main() {
	//   Pattern 1 (Auto detect type || type inference)

	// pattern 2 (Define dataType )
	randomNumber := rand.Int()
	var userID int64 = int64(randomNumber) // Need to define the dataType
	// Excplicitly
	userName := "shahriar"
	var org string

	if userID > 5 {
		org = "userID > 5"
	} else if userID == 10 {
		org = "userID == 10"
	} else {
		org = "Janina"
	}

	// int8 int16 int32 int64 int
	// fmt.Println("userName:", userNamep1, userID)
	// PrintOrg(org)
	userOrg := GetOrgByUser(userName, org)
	fmt.Println(userOrg)

	fmt.Println(internal.DBHostName)
}

// Exported func
func PrintOrg(org string) { // void | return Type
	fmt.Println(org)
}

func GetOrgByUser(userName, org string) string {
	return userName + "||" + org
}
