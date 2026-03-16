package backend

import (
	"encoding/json"
	//"log"
	"net/http"
)

// GetallusersData returns an array of User structs in JSON format.
func GetallusersData(w http.ResponseWriter, r *http.Request) {
	users := jsonFileReader()
	ResponseGenerateJson(w, r, "200", "get data", users)

}

func ResponseGenerateJson(w http.ResponseWriter, r *http.Request, status string, message string, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	template := make(map[string]interface{})
	template["data"] = payload
	template["status"] = status
	template["message"] = message
	json.NewEncoder(w).Encode(template)
	// w.Write(w)
	// res, _ := json.Marshal(Response{Status: "Success", Message: message, Payload:template})
	// w.Write(res)
}

func PostallusersData(w http.ResponseWriter, r *http.Request) {

	// draw := r.PostFormValue("draw")
	// OrderChange := r.PostFormValue("order[0][dir]")
	// start := r.PostFormValue("start")
	// length := r.PostFormValue("length")
	// search := r.PostFormValue("search[value]")
	// log.Println("draw", draw)
	// log.Println("OrderChange", OrderChange)
	// log.Println("start", start)
	// log.Println("length", length)
	// log.Println("search", search)
	//calling searching algoritham for searching data in json file.

	users := jsonFileReader()

	ResponseGenerateJson(w, r, "200", "Post data", users)
}

func SearchDataINJsonFile() {

}
