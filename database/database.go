package database

import (
	"log"
	"mailer/mail"

	"github.com/jmoiron/sqlx"
	go_ora "github.com/sijms/go-ora"
)

var db *sqlx.DB

func ConnectOrDie() *sqlx.DB {

	if db != nil {
		return db
	}

	port := 1521
	connStr := go_ora.BuildUrl("10.128.86.52", port, "mailer", "mailer", "mailer", nil)
	db, err := sqlx.Connect("oracle", connStr)
	if err != nil {
		log.Fatalln(err)
	}
	return db

}

// Query("SELECT mail_id, to_addr, cc, reply_to, subject, body FROM MAILER.VV_MAILS_TO_SEND WHERE mail_id >= $1", mail_id)
func GetMails(mail_id int) ([]mail.Mail, error) {
	db := ConnectOrDie()
	var mails []mail.Mail
	rows, err := db.Get(&mails, "SELECT m.mail_id, to_addr, cc, reply_to, subject, TO_CHAR(m.BODY) as BODY, FILE_NAME, a.BODY AS FILE_BODY FROM MAILER.VV_MAILS_TO_SEND m LEFT JOIN MAILER.MAILS_ATTACHMENTS a ON m.MAIL_ID = a.MAIL_ID WHERE m.MAIL_ID >= ?", mail_id)
	return mails, err
}

/*
CREATE TABLE "MAILER"."MAILS_ATTACHMENTS"
	"FILE_NAME" VARCHAR2(255) NOT NULL ENABLE,
	"BODY" BLOB NOT NULL ENABLE,


	SELECT m.mail_id, to_addr, cc, reply_to, subject, TO_CHAR(m.BODY) as BODY, FILE_NAME, a.BODY AS FILE_BODY FROM MAILER.VV_MAILS_TO_SEND m
LEFT JOIN MAILER.MAILS_ATTACHMENTS a
ON m.MAIL_ID = a.MAIL_ID
WHERE m.MAIL_ID >= ?

UPDATE MAILER.MAILS SET ATTEMPTS_LIMIT=0 WHERE ID = ?



MimeBodyPart messageBodyPart = new MimeBodyPart();
messageBodyPart.setText(content);

MimeBodyPart attachmentBodyPart = new MimeBodyPart();
if (file_body_stream != null) {
    InputStream blobInputStream = null;
    blobInputStream = file_body_stream.getBinaryStream();
    ByteArrayDataSource dataSource = new ByteArrayDataSource(blobInputStream, "application/pdf");
    attachmentBodyPart.setDataHandler(new DataHandler(dataSource));
    attachmentBodyPart.setFileName(MimeUtility.encodeText(file_name, "UTF-8", null));
}

Multipart multipart = new MimeMultipart();
multipart.addBodyPart(messageBodyPart);
if (file_body_stream != null) {
    multipart.addBodyPart(attachmentBodyPart);
}

message.setContent(multipart);
    Transport.send(message);
*/
