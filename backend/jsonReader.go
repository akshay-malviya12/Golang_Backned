package backend

import (
	"encoding/json"
	"io/ioutil"
	"log"
)

type Users struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func jsonFileReader() []Users {
	// Read the JSON data from the file
	data, err := ioutil.ReadFile("userApiData.json")
	if err != nil {
		log.Fatal(err)
	}

	// Unmarshal the JSON data into a slice of User structs
	var users []Users
	err = json.Unmarshal(data, &users)
	if err != nil {
		log.Fatal(err)
	}
	return users
}

// Print the user data
// for _, user := range users {
// 	fmt.Printf("Name: %s, Username: %s, Email: %s\n", user.Name, user.Username, user.Email)
// }
