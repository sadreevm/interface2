package notificationmodule

// import "fmt"

type Notification struct{
	messages []string
}

func NewNotification(message[]string)Notification{
	return Notification{messages: message}
}
