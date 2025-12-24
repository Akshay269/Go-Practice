package main

import ( "net/http")


type Response struct{
	Message string `json:"message"`
	Status int `json:"status"`
}


func helloHandler(w http.ResponseWriter,r *http.Request){

	//CREATING DATA
	data:=Response{
		Message:"Hello Akhay",
		Status:200
	}

	w.Header().Set("Content-type","application/json")
	json.NewEncoder(w).Encode(data)
}

func main() {
	http.HandleFunc("/hello",helloHandler)
	http.ListenAndServe(":8080",nil)
}