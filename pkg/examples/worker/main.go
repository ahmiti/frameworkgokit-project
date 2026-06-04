package main

import (
    "context"
    "log"

    "github.com/corg/frameworkgokit/pkg/queue"
)

func main() {
    log.Println("Worker example")
    _ = context.Background()
    _ = queue.Queue(nil)
}
