package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func downloadFile(url, fileName string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("wrong", resp.Status)

	}

	file, err := os.Create(fileName)

	if err != nil {
		return err
	}
	defer file.Close()

	n, err := io.Copy(file, resp.Body)

	if err != nil {
		return err
	}
	fmt.Println("download complete")
	fmt.Println("bytes", n)
	return nil

}
