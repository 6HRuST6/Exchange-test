package main

import (
    "log"
    "fyne-test/internal/ui"
    "fyne-test/pkg/logger"
)

func main() {
    zl, sug, err := logger.New()
    if err != nil { log.Fatal(err) }
    defer zl.Sync()

    ui.BuildAndRun(sug)
}