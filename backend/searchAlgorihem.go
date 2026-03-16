// package backend

// import (
// 	"encoding/json"
// 	"fmt"
// 	"io/ioutil"
// 	"log"
// 	"sort"
// )

// type User struct {
// 	ID       int    `json:"id"`
// 	Name     string `json:"name"`
// 	Username string `json:"username"`
// 	Email    string `json:"email"`
// }

// func addIDs(users []User) []User {
// 	for i := range users {
// 		users[i].ID = i + 1 // Assign IDs starting from 1
// 	}
// 	return users
// }

// func getOrderedData(users []User, start, length int, sortOrder string, searchKey string, searchValue string) []User {
// 	// Filter data based on search criteria
// 	filteredUsers := users
// 	if searchKey != "" && searchValue != "" {
// 		filteredUsers = make([]User, 0)
// 		for _, user := range users {
// 			if user.Username == searchValue {
// 				filteredUsers = append(filteredUsers, user)
// 			}
// 		}
// 	}

// 	// Sort data based on sort order
// 	sort.Slice(filteredUsers, func(i, j int) bool {
// 		if sortOrder == "asc" {
// 			return filteredUsers[i].ID < filteredUsers[j].ID
// 		}
// 		return filteredUsers[i].ID > filteredUsers[j].ID
// 	})

// 	// Apply pagination (start and length)
// 	paginatedUsers := filteredUsers[start : start+length]

// 	return paginatedUsers
// }

// func main() {
// 	// Read the JSON data from the file
// 	data, err := ioutil.ReadFile("userApiData.json")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// Unmarshal the JSON data into a slice of User structs
// 	var users []User
// 	err = json.Unmarshal(data, &users)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// Add IDs to the users
// 	users = addIDs(users)

// 	// Example usage
// 	start := 1
// 	length := 2
// 	sortOrder := "asc"          // "asc" for ascending, "desc" for descending
// 	searchKey := "username"     // Key to filter by (optional)
// 	searchValue := "BraveStar1" // Value to filter by (optional)

// 	orderedUsers := getOrderedData(users, start, length, sortOrder, searchKey, searchValue)

// 	// Print the ordered user data
// 	for _, user := range orderedUsers {
// 		fmt.Printf("ID: %d, Name: %s, Username: %s, Email: %s\n", user.ID, user.Name, user.Username, user.Email)
// 	}
// }

package backend

func sum() {

}
