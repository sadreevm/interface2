package channels

import(
	"fmt"
)

type Push struct{}

func NewPush()Push{
	return Push{}
}

func (p Push) Send(){
	fmt.Print("Отправляю в Пуш: ")
}
