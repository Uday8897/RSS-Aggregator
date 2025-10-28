package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Uday8897/RSSaggregator/internal/database"
	"github.com/go-chi/chi" // Using v5 which is standard
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)
type apiConfig struct {
	DB *database.Queries
}

func main() {
	
	// Attempt to load .env file, but don't fail if it's missing
	godotenv.Load(".env")
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Set a default port if not found
		log.Printf("PORT not found in environment, defaulting to :%s\n", port)
	}
   db_url:=os.Getenv("DB_URL")
   conn,err:=sql.Open("postgres",db_url)
   if err!=nil{
	log.Fatal("Error connecting to Database",err)
   }
   queries:=database.New(conn)
  
   
   apConfig:=apiConfig{
	DB:queries,
   }
	router := chi.NewRouter()

	// --- Completed CORS Configuration ---
	// This provides a good default, permissive middleware for development.
	// For production, you should restrict AllowedOrigins.
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // Use "*" for development, or specific domains like "https://myapp.com"
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any major browser (in seconds)
	}))

	// --- Added a simple test route ---
	// This gives you something to test in your browser or with curl.
	v1Router:=chi.NewRouter();
	v1Router.Get("/health",handlerReadiness)
	v1Router.Post("/add",apConfig.handlerCreateUser)
	// v1Router.Mount("/v1")
	v1Router.Get("/get",apConfig.hanlderGetUser)
	router.Mount("/v1",v1Router)
	// Setup the server
	srv := &http.Server{
		Handler: router,
		Addr:    ":" + port,
	}

	// Start the server
	fmt.Println("Server starting at port", port)
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}