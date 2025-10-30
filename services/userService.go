package services

import "gin-user-api/models"

// dummy data for testing purpose when we are not using database

var users=[]models.User{

	{
		ID:1,
		Name:"tamvir",
		Email:"tanvir@gmail.com",
	},
	{
		ID:2,
		Name:"sakib",
		Email:"sakib@gmail.com",
	},
}

func GetAllUsers() []models.User {
	return users
}

func GetUserById(id int) *models.User{

	for _,user:=range users {
		
		if user.ID == id {
			return &user
		}
	}
	return nil
}