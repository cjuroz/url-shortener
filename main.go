package main

import "log"

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Database connected successfully")

	if err := initializeDB(db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database initialized successfully")

}
