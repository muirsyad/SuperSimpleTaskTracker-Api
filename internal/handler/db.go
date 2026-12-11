package handler

import (
	"fmt"
	"os"
)

func GetDbConnection() {
	db, unset := os.LookupEnv("APP")
	if unset == false {
		fmt.Println("missing")
	}
	fmt.Println(db)

}
