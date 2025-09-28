package channels

import "fmt"

type Email struct{}

func NewEmail()Email{
	return Email{}
}

func (e Email) Send(){
	fmt.Print("Отправляю by email: ")
}
