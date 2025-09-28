package channels

import "fmt"

type SMS struct{}

func NewSMS()SMS{
	return SMS{}
}

func (s SMS) Send(){
	fmt.Print("Отправляю SMS: ")
}
