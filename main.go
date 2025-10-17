package main

import (
	"fmt"
	"mailer/database"
	//"mailer/mail"
)

func main() {

	//var mails []mail.Mail
	mails, err := database.GetMails(3025566)
	fmt.Println(mails)
	fmt.Println("Error scanning row:", mails)
	fmt.Println("Error scanning row:", err)
	//omail := mail.NewMail(0, "mikhail.starikov@dgoi.ru", "farvater@gmail.com", "farvater@gmail.com", "Тема письма", "Тело")
	//mail.Send(omail)

}
