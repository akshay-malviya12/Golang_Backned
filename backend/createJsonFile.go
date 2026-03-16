// package backend

// import (
//   "encoding/json"
//   "fmt"
//   "io/ioutil"
//   "log"
//   "math"
// )

// type User struct {
//   Name     string `json:"name"`
//   Username string `json:"username"`
//   Email    string `json:"email"`
// }

// func createJSONFile(data []User, length int, filename string) {
//   // Determine the number of items to include
//   numItems := int(math.Min(float64(length), float64(len(data))))

//   // Extract a subset of data based on the desired length
//   subsetData := data[:numItems]

//   // Encode the subset data to JSON
//   jsonData, err := json.MarshalIndent(subsetData, "", "  ")
//   if err != nil {
//     log.Fatal(err)
//   }

//   // Write the JSON data to the file
//   err = ioutil.WriteFile(filename, jsonData, 0644)
//   if err != nil {
//     log.Fatal(err)
//   }

//   fmt.Printf("JSON file '%s' created successfully with %d items.\n", filename, numItems)
// }

// func main() {
//   // Example data
//   data := []User{
//     {Name: "Alice", Username: "alice123", Email: "alice@example.com"},
//     {Name: "Bob", Username: "bob456", Email: "bob@example.com"},
//     {Name: "Charlie", Username: "charlie789", Email: "charlie@example.com"},
//   }

//   // Create a JSON file with 5 items (but only 3 are available)
//   createJSONFile(data, 5, "more_data.json")
// }

package backend

func add() {

}
