package user

import (
	"database/sql"
	"fmt"
	"log"
)



type User struct{
  ID int `json:"id"`
  Name string `json:"name"`
  Email string `json:"email"`
}



func CreateUser(db *sql.DB, name, email string){
_, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", name, email)
if err != nil {
	log.Fatal("User Created Error")
	return
}
fmt.Println("User Yaratildi!")
}


func GetUsers(db *sql.DB){
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		log.Fatal("User Topishda Xatolik", rows)
		return
	}

defer rows.Close()
fmt.Println("Userlar Royhati: ")
for rows.Next() {
	var u User
	rows.Scan(&u.ID, &u.Name, &u.Email)
	fmt.Printf("%d. %s (%s)\n", u.ID, u.Name, u.Email)
}
}

func Updateuser(db *sql.DB, id int, name, email string){
_, err := db.Exec("UPDATE users SET name=?, email=? WHERE id=?", name, email, id)
if err != nil {
	log.Fatal("User Yangilanish Xatolik", err)
	return
}

fmt.Println("User yangilandi")

}


func DeleteUser(db *sql.DB, id int){
	_, err := db.Exec("DELETE FROM users WHERE id=?", id)
	if err != nil {
		log.Fatal("User Ochirishda Xatolik", err)
		return
	}
	fmt.Println("User ochirildi")
}