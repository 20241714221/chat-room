package main
import (
	"fmt"
	"chat-room/internal/client"
)

func main(){
	c,err:=client.NewClient(
		"localhost:8080",
	)
	if err!=nil{
		fmt.Println(err)
		return
	}
	defer c.Conn.Close()
	
	fmt.Print("请输入昵称:")
	name,_:=c.Input.ReadString('\n')
	//发送昵称给服务器
	c.Conn.Write(
		[]byte(name),
	)
	fmt.Println(
		"进入聊天室",
	)
	go c.Receive()
	c.Send()
}