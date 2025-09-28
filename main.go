/*
- Вы разрабатываете систему отправки уведомлений через разные каналы связи:
1. email
2. SMS
3. push-уведомления
- Необходимо разработать модуль отправки уведомлений,
который одним методом может принять массив уведомлений на отправку по различным каналам связи,
после чего, собственно, отправить все эти уведомления
Вместо настоящей отправки уведомлений необходимо использовать заглушки,
на манер заглушек методов оплаты для модуля проведения оплат из видео-урока
*/

package main

import (
	"project/channels"
	"project/notificationmodule"
)


func main(){
	channel := channels.NewEmail()
	message := []string{"hello","world","blyat",}
	notification := notificationmodule.NewNotification(message)
	module := notificationmodule.NewNotificationModule(notification,channel)
	module.Send()
}