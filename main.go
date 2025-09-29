package main

import (
	"crud/db"
	"crud/user"
	"fmt"
)

func main(){
	db := db.ConnectionDB()

	defer db.Close()

	fmt.Println("Database Mufaqiyatli Ulandik")



			fmt.Println("\n=== User CRUD CLI ===")
		fmt.Println("1. User yaratish")
		fmt.Println("2. Userlarni ko‘rish")
		fmt.Println("3. User yangilash")
		fmt.Println("4. User o‘chirish")
		fmt.Println("0. Chiqish")

		var choise int
		fmt.Print("Tanlang: ")
		fmt.Scan(&choise)


  switch choise {
  case 1:
	var name, email string
	fmt.Print("Isim: ")
	fmt.Scan(&name)
	fmt.Print("Email: ")
	fmt.Scan(&email)
	user.CreateUser(db, name, email)

  case 2:
	user.GetUsers(db)

  case 3:
	var id int
	var name, email string
	fmt.Print("User ID: ")
	fmt.Scan(&id)
	fmt.Print("Yangi isim: ")
	fmt.Scan(&name)
	fmt.Print("Yangi email: ")
	fmt.Scan(&email)
	user.Updateuser(db, id, name, email)

  case 4:
	var id int
	fmt.Print("ID: ")
	fmt.Scan(&id)
	user.DeleteUser(db, id)

  



	}
}