package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"goapi/internal/db"
)

func main() {

	mysqlDB, e := db.GetMySQLDB()
	if e != nil {
		log.Fatal(e)
	}
	defer mysqlDB.Close()

	mux := http.NewServeMux()
	version := "/v1"

	mux.Handle(version+"/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("request:", r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"result": "OK"})
	}))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
