Concurrent File Downloader

A simple Go CLI tool that takes multiple URLs as command-line arguments and downloads all of them at the same time. It saves each file locally, prints whether each download succeeded or failed, and shows the total time taken.

Usage:
go run . https://httpbin.org/delay/2 https://httpbin.org/delay/2

Concepts used:
->Goroutines and sync.WaitGroup
->Buffered channels for collecting results and errors
->net/http, os.Create, and io.Copy
->Command-line arguments with os.Args