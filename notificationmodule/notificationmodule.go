package notificationmodule

import "fmt"


type Sender interface{
	Send()
}



type NotificationModule struct{
	notification Notification 
	sender Sender
}

func NewNotificationModule(notification Notification, sender Sender)NotificationModule{
	return NotificationModule{notification: notification, sender: sender,}
}


func (n NotificationModule) Send(){
	n.sender.Send()
	for i := range n.notification.messages{
		fmt.Print(n.notification.messages[i], " ")
	}
}



