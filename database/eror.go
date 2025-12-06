package database

import "fmt"

func Eror(err error) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
}
