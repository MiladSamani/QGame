package main

import (
	"QuestionGame/entity"
	"QuestionGame/repository/mysql"
	"fmt"
)

func main() {
	MysqlRepo := mysql.New()
	CreatedUser, err := MysqlRepo.Register(entity.User{
		ID:          0,
		Name:        "Sina",
		PhoneNumber: "09172531690",
	})
	if err != nil {
		fmt.Println("register user error : ", err)
	} else {
		fmt.Println("create user :", CreatedUser)
	}
}
