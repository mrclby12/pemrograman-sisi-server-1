package main 

import ( 
	"database/sql"
	"encoding/json" 
	"fmt" 
	"log" 
	"net/http" 
	"os" 
	
	_ "github.com/go-sql-driver/mysql" 
) 

type Product struct { 
	ID int `json:"id"` 
	Nama string `json:"nama"` 
	Harga int `json:"harga"` 
} 
	
func main() { 
	dbHost := getenv("DB_HOST", "127.0.0.1") 
	dbPort := getenv("DB_PORT", "3307") 
	dbName := getenv("DB_NAME", "backend_lab") 
	dbUser := getenv("DB_USER", "root") 
	dbPass := getenv("DB_PASS", "") 
	
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4", 
	dbUser, dbPass, dbHost, dbPort, dbName) 

db, err := sql.Open("mysql", dsn) 
if err != nil { 
	log.Fatal(err) 
	} 
	defer db.Close() 
	
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { 
		w.Header().Set("Content-Type", "application/json") 
		fmt.Fprint(w, `{"message":"Halo dari Golang + MySQL"}`) 
	}) 
	
	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) { 
		w.Header().Set("Content-Type", "application/json") 
		rows, err := db.Query("SELECT id, nama, harga FROM products") 
		if err != nil { 
			http.Error(w, err.Error(), http.StatusInternalServerError) 
			return 
		} 
		defer rows.Close() 
		
		var products []Product 
		for rows.Next() {
var p Product 
if err := rows.Scan(&p.ID, &p.Nama, &p.Harga); err != nil { 
	http.Error(w, err.Error(), 
	http.StatusInternalServerError) 
	return 
	} 
	products = append(products, p) 
	} 
	
	json.NewEncoder(w).Encode(products) 
	
	}) 
	
	log.Println("Server Golang di http://localhost:8080") 
	log.Fatal(http.ListenAndServe(":8080", nil)) 
	} 
	func getenv(key, def string) string { 
		if v := os.Getenv(key); v != "" { 
			return v 
			} 
			return def 
		}