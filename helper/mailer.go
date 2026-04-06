// Copyright 2026 The 01cloud Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package helper

import (
	"fmt"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/matcornic/hermes/v2"
	"github.com/sirupsen/logrus"
)

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func sendEmailMultiple(to []string, subject string, message string) error {
	productName := getEnvOrDefault("PRODUCT_NAME", "Notification Service")
	headers := "MIME-version: 1.0;\r\nContent-Type: text/html; charset=\"UTF-8\";\r\n"
	headers += "From: " + productName + " <" + os.Getenv("SMTP_FROM_ADDRESS") + ">\r\n"
	headers += "To: " + to[0] + "\r\n"
	headers += "Subject: " + subject + "\r\n\r\n"
	messageBody := []byte(headers + message)
	fmt.Println(headers)
	auth := smtp.PlainAuth("", os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), os.Getenv("SMTP_HOST"))
	err := smtp.SendMail(os.Getenv("SMTP_HOST")+":"+os.Getenv("SMTP_PORT"), auth, os.Getenv("SMTP_FROM_ADDRESS"), to, messageBody)
	return err
}

func SendEmail(toUser []string, subject, body, caption, link string) error {
	if len(toUser) == 0 {
		return fmt.Errorf("email not provided")
	}
	currentYear := time.Now().Year()
	productName := getEnvOrDefault("PRODUCT_NAME", "Notification Service")
	h := hermes.Hermes{
		Product: hermes.Product{
			Name:      productName,
			Link:      os.Getenv("HOST_URL"),
			Logo:      os.Getenv("PRODUCT_LOGO"),
			Copyright: fmt.Sprintf("Copyright (c) 2021-%d %s. All rights reserved.", currentYear, productName),
		},
	}
	if strings.Contains(body, "{{.button}}") {
		body = strings.ReplaceAll(body, "{{.button}}", GetButtonHTML(link, caption))
	}
	bodyJustify := `<p style="text-align:justify;">` + body + `</p>`
	email := hermes.Email{
		Body: hermes.Body{
			Name:         toUser[0],
			FreeMarkdown: hermes.Markdown(bodyJustify),
		},
	}
	emailBody, err := h.GenerateHTML(email)
	if err != nil {
		logrus.Error(err)
		return err
	}
	err = sendEmailMultiple(toUser, subject, emailBody)
	if err != nil {
		logrus.Error(err)
		return err
	}
	return nil
}

func GetButtonHTML(link, caption string) string {
	if link == "" {
		link = os.Getenv("HOST_URL")
	}
	if caption == "" {
		productName := getEnvOrDefault("PRODUCT_NAME", "Notification Service")
		caption = "Go to " + productName
	}
	return `<table align="center" width="100%" cellpadding="0" cellspacing="0" style="width:100%;margin:30px auto;padding:0;text-align:center">
	<tbody>
	<tr>
	  <td align="center" style="padding:10px 5px;color:#74787e;font-size:15px;line-height:18px">
		<div>
			<a href="` + link + `" style="display:inline-block;border-radius:3px;font-size:15px;line-height:45px;text-align:center;text-decoration:none;color:#ffffff;background-color:#0057fa;width:200px">
			  ` + caption + `
			</a>
		</div>
	  </td>
	</tr>
	</tbody>
	</table>`
}
