package main

import (
	"fmt"
	"log"
	"net/http" // this is the go's built in package for web servers and clients. we get a full http server without installing anything
	"os"

	"github.com/go-chi/chi/v5" // this is the router we installed
	"github.com/go-chi/cors"   // this is the CORS middleware we installed
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hello, World!")

	godotenv.Load(".env")

	portString := os.Getenv("PORT")
	if portString == "" {
		log.Fatal("PORT is not found in the environment")
	}

	router := chi.NewRouter() // this creates a chi router. A router is something that looks at each incoming requet and decides which function should handle it.Right now it is empty, we have not registered any routes, so it has nothing to dispatch to

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "https://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerReadiness) // when a request arrives at /healthz, it will be handled by handlerReadiness
	v1Router.Get("/error", handlerError)       // when a request arrives at /error, it will be handled by handlerError
	router.Mount("/v1", v1Router)              //attach the subrouter under the prefix /v1 so all routes in v1Router will be prefixed with /v1

	server := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	//Handler: router = means "every incoming request will be handled by this router"
	//Addr:    ":" + portString = means "the server will listen on the port specified by the PORT environment variable"

	log.Printf("Server starting on port %s", portString)

	err := server.ListenAndServe()
	//ListenAndServe : Opens port 8080 on the computer, waits for requests (forever), hands each one to your router
	// it "blocks". meaning the program stops on that line and stays there for as long as the server is alive. It only returns if something goes wrong

	if err != nil {
		log.Fatal(err)
	}
}
