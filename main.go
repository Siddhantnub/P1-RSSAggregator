package main

import (
	"database/sql"
	"log"
	"net/http" // this is the go's built in package for web servers and clients. we get a full http server without installing anything
	"os"
	"time"

	"github.com/Siddhantnub/P1-RSSAggregator/internal/database"
	"github.com/go-chi/chi/v5" // this is the router we installed
	"github.com/go-chi/cors"   // this is the CORS middleware we installed
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // this is the postgres driver for database/sql
)

// apiConfig holds things the handlers need access to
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

	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Can't connect to database :", err)
	}
	//"postgres" is the driver name. It tells Go which database driver to use. This only works if you've imported a Postgres driver somewhere, usually like this:
	//_ "github.com/lib/pq"    (line 13)

	//sql.Open, returns conn and err. It doesnt actually connect to the database. It only validates the arguments and sets up the pool.
	//conn, a *sql.DB. Despite the name, this is not a single connection. It's a connection pool that Go manages for you, opening and reusing real connections as needed.
	//err, an error if something went wrong, or nil if all is well.

	//So the pool is a set of reusable connections to the database. Your handlers use them when they need to run queries while handling a request.

	db := database.New(conn)
	apiCfg := apiConfig{
		DB: db,
	}
	//this takes your raw database connection, wraps it in a helper object with ready-made query methods, and stores that helper in apiCfg so your handlers can use it.
	//It wraps your connection so you can call apiCfg.DB.CreateUser(...).
	//basically, kind of used to send some data

	go startScraping(db, 5, 10*time.Minute) // start the scraper with 5 concurrent workers and a 10-minute interval between requests

	router := chi.NewRouter() // this creates a chi router. A router is something that looks at each incoming requet and decides which function should handle it.Right now it is empty, we have not registered any routes, so it has nothing to dispatch to

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://*", "https://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerReadiness)                                                             // when a request arrives at /healthz, it will be handled by handlerReadiness
	v1Router.Get("/error", handlerError)                                                                   // when a request arrives at /error, it will be handled by handlerError
	v1Router.Post("/users", apiCfg.handlerCreateUser)                                                      // when a request arrives at /users, it will be handled by handlerCreateUser
	v1Router.Get("/users", apiCfg.middlewareAuth(apiCfg.handlerGetUser))                                   // when a request arrives at /users, it will be handled by handlerGetUser
	v1Router.Get("/feeds", apiCfg.handlerGetFeeds)                                                         // when a request arrives at /feeds, it will be handled by handlerGetFeeds
	v1Router.Post("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))                  // when a request arrives at /feedfollows, it will be handled by handlerCreateFeedFollow
	v1Router.Get("/feedfollows", apiCfg.middlewareAuth(apiCfg.handlerGetFeedFollow))                       // when a request arrives at /feedfollows, it will be handled by handlerGetFeedFollow
	v1Router.Delete("/feed_follows/{feedFollowID}", apiCfg.middlewareAuth(apiCfg.handlerDeleteFeedFollow)) // when a request arrives at /feedfollows/{id}, it will be handled by handlerDeleteFeedFollow
	v1Router.Get("/posts", apiCfg.middlewareAuth(apiCfg.handlerGetPostsForUser))                           // when a request arrives at /posts, it will be handled by handlerGetPostsForUser
	v1Router.Post("/feeds", apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))                               // when a request arrives at /feeds, it will be handled by handlerCreateFeed

	router.Mount("/v1", v1Router) //attach the subrouter under the prefix /v1 so all routes in v1Router will be prefixed with /v1

	server := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	//This builds the server
	//Handler:router  = means "every incoming request will be handled by this router". and in this case, the router is the chi router we set up above.
	//Addr:    ":" + portString = means "the server will listen on the port specified by the PORT environment variable", which in this case is 8080
	log.Printf("Server starting on port %s", portString)

	err = server.ListenAndServe()
	//ListenAndServe : This is the line, which actually starts everything.
	// it "blocks". meaning the program stops on that line and stays there for as long as the server is alive. It only returns if something goes wrong

	if err != nil {
		log.Fatal(err)
	}
}
