package main

import (
    "context"
    "log"

    "github.com/corg/frameworkgokit/pkg/server"
)

func main() {
    cfg := server.Config{Addr: "8080"}
    srv := server.New(cfg)
    
    srv.RegisterRoutes(func(app interface{}) {})
    
    if err := srv.Start(context.Background()); err != nil {
        log.Fatal(err)
    }
}
