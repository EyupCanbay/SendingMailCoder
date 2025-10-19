package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/gomail.v2"
)

func main() {
	m := gomail.NewMessage()
	password, email := passwordGet()

	m.SetHeader("From", email)
	m.SetHeader("To", "eypcnbay@gmail.com", "amtyrgnc@gmail.com")
	m.SetHeader("Subject", "Go ile Gönderilen Test Maili")

	m.SetBody("text/html", `
    <!DOCTYPE html>
    <html lang="tr">
    <head>
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Gizemli Bir Belge ve Kadim Bir Mesaj</title>
        <style>
            body {
                margin: 0;
                padding: 0;
                background-color: #fcfcfc;
                font-family: Arial, sans-serif;
            }
            .container {
                width: 100%;
                max-width: 600px;
                margin: 30px auto;
                background-color: #ffffff;
                border: 2px solid #ffcc00; /* Şakaya uygun, dikkat çekici renk */
                border-radius: 10px;
                box-shadow: 0 0 15px rgba(255, 204, 0, 0.5); /* Hafif parlak bir gölge */
                overflow: hidden;
            }
            .header {
                background-color: #ffcc00;
                color: #333333;
                padding: 20px 30px;
                text-align: center;
                font-family: 'Georgia', serif;
                font-size: 20px;
                font-weight: bold;
            }
            .content {
                padding: 30px;
                color: #333333;
                line-height: 1.6;
                text-align: center;
            }
            .image-frame {
                border: 5px solid #000000;
                display: inline-block;
                padding: 5px;
                margin-bottom: 25px;
                background-color: #eeeeee;
            }
            .message {
                font-size: 24px;
                font-weight: bold;
                color: #d9534f; /* Kırmızımsı ton, vurgu için */
                margin-top: 20px;
                padding: 15px;
                background-color: #f9f9f9;
                border: 1px dashed #d9534f;
                display: inline-block;
            }
            .footer {
                padding: 20px;
                background-color: #fff9e6;
                font-size: 14px;
                color: #666666;
                border-top: 1px solid #ffcc00;
            }
        </style>
    </head>
    <body>
        <center>
            <table class="container" role="presentation" cellspacing="0" cellpadding="0" border="0">
                <tr>
                    <td class="header">
                        TARİHİ BİR HATIRLATMA VE ÖZEL BİR ARŞİV GÖRÜNTÜSÜ
                    </td>
                </tr>
                <tr>
                    <td class="content">
                        <h2>Ahmet,</h2>
                        <p style="margin-bottom: 30px;">
                            Biliyorum, bazen 'bazı' anları hatırlamak istemezsin. Ama unutma, dostluk, insanın en karanlık anlarını bile (özellikle senin en basit hatalarını) geleceğe miras bırakmaktır.
                            Bu mail, sana o anı ölümsüzleştirdiğimizin bir kanıtıdır. Görseldeki o eşsiz durum, senin **mükemmeliyetçi** kişiliğine çok yakıştı.
                        </p>

						<div class="message">
                            Bunu Yazan Tosun,<br> Okuyana Koysun!
                        </div>

                        <div class="image-frame">
                            <img src="https://cf.kizlarsoruyor.com/q9662377/f0e0f611-881e-4725-a29d-06de943f4b19.jpg"
                                 alt="Ahmet'in Muhteşem Başarısızlığı" 
                                 style="max-width: 100%; height: auto; display: block;">
                        </div>



                        <p style="margin-top: 30px;">
                            Yıllar sonra sana bu maili tekrar atacağım. O zaman gülerken attığın çayları silmek benim görevim olacak.
                        </p>

                        <p style="margin-top: 20px; font-style: italic;">
                            Sevgilerle,<br>
                            eyüpiyo
                        </p>
                    </td>
                </tr>
                <tr>
                    <td class="footer">
                        Bu iletişim, senin zihinsel çevikliğini sınamak amacıyla özel olarak Go diliyle kodlanmıştır.
                    </td>
                </tr>
            </table>
        </center>
    </body>
    </html>
`)

	d := gomail.NewDialer(
		"smtp.gmail.com",
		587,
		email,
		password,
	)

	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("Failed error sending email: %v\n", err)
	} else {
		fmt.Println("email sending successfuly.")
	}
}

func passwordGet() (string, string) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	return os.Getenv("APP_PASSWORD"), os.Getenv("APP_EMAIL")

}
