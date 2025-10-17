package mail

import (
	gomail "github.com/wneessen/go-mail"
)

type Mail struct {
	MailId    int `db:"mail_id"`
	ToAddress string `db:"to_addr"`
	Cc        string `db:"cc"`
	ReplyTo   string `db:"reply_to"`
	Subject   string `db:"subject"`
	Body      string `db:"body"`//clob
	FileName  string `db:"file_name"`
	FileBody  []byte `db:"body"`//blob
}

type MailCredentials struct {
	conn gomail.Client //TODO: method  Connect()
	Address  string
	Login    string
	Password string
}

func NewMail(mail_id int, to_addr, cc, reply_to, subject, body, filename string, filebody []byte) *Mail {

	return &Mail{
		MailId:    mail_id,
		ToAddress: to_addr,
		Cc:        cc,
		ReplyTo:   reply_to,
		Subject:   subject,
		Body:      body,
		FileName:  filename,
		FileBody:  filebody,
	}
}

func (m *MailCredentials) Send(mail *Mail) error {
	message := gomail.NewMsg()
	message.From(m.Address)
	if err := message.From(m.Address); err != nil {
		return err
	}
	if err := message.Cc(mail.ToAddress); err != nil {
		return err
	}
	if err := message.To(mail.ToAddress); err != nil {
		return err
	}
	message.Subject(mail.Subject)
	message.SetBodyString("text/html", mail.Body)
	//client, err := mail.NewClient("smtp.example.com", mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			mail.WithUsername("my_username"), mail.WithPassword("extremely_secret_pass"))
	// //m.Attach("/home/Alex/lolcat.jpg")

	// d := gomail.NewDialer("mail.fccho-moscow.ru", 587, mail.Login, mail.Password)
	// //d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	// if err := d.DialAndSend(m); err != nil {
	// 	panic(err)
	// }
}
