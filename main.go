package main

import (
	"database/sql"
	"log"
	"net/http" // this is the go's built in package for web servers and clients. we get a full http server without installing anything
	"os"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
	"github.com/go-chi/chi/v5" // this is the router we installed
	"github.com/go-chi/cors"   // this is the CORS middleware we installed
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // this is the postgres driver for database/sql
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	godotenv.Load(".env") //reads .env and puts each line into the program's environment variables

	portString := os.Getenv("PORT") //then reads them
	if portString == "" {
		log.Fatal("PORT is not found in the environment")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is not found in the environment")
	}

	//sql.Open doesn't actually connect. It only checks the arguments and prepares a connection pool
	//"postgres" is the driver name that lib/pq registered. dbURL is your connection string

	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Can't connect to database :", err)
	}

	apiCfg := apiConfig{
		DB: database.New(conn),
	}

	//database.New(conn) is from sqlc's db.go.
	//It wraps your connection so you can call apiCfg.DB.CreateUser(...).

	router := chi.NewRouter() // this creates a chi router. A router is something that looks at each incoming requet and decides which function should handle it.Right now it is empty, we have not registered any routes, so it has nothing to dispatch to

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "https://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerReadiness)        // when a request arrives at /healthz, it will be handled by handlerReadiness
	v1Router.Get("/error", handlerError)              // when a request arrives at /error, it will be handled by handlerError
	v1Router.Post("/users", apiCfg.handlerCreateUser) // when a request arrives at /users, it will be handled by handlerCreateUser

	router.Mount("/v1", v1Router) //attach the subrouter under the prefix /v1 so all routes in v1Router will be prefixed with /v1

	server := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	//This builds the server
	//Handler: router = means "every incoming request will be handled by this router"
	//Addr:    ":" + portString = means "the server will listen on the port specified by the PORT environment variable"

	log.Printf("Server starting on port %s", portString)
	err = server.ListenAndServe()
	//ListenAndServe : Opens port 8080 on the computer, waits for requests (forever), hands each one to your router
	// it "blocks". meaning the program stops on that line and stays there for as long as the server is alive. It only returns if something goes wrong

	if err != nil {
		log.Fatal(err)
	}
}
