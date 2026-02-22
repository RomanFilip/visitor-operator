package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func main() {
	addr := os.Getenv("REDIS_URL")
	if addr == "" {
		addr = "localhost:6379"
	}

	rdb := redis.NewClient(&redis.Options{Addr: addr})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		val, err := rdb.Incr(ctx, "hits").Result()
		if err != nil {
			fmt.Fprintf(w, "Error connecting to Redis: %v", err)
			return
		}
		fmt.Fprintf(w, "Kubernetes says: You are visitor #%d\n", val)
	})

	fmt.Println("Starting server on:8080...")
	http.ListenAndServe(":8080", nil)

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		err := rdb.Ping(ctx).Err()
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, "Redis is down")
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

}
