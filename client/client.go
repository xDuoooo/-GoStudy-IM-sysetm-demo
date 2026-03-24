package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
	flag       int
}

func (client *Client) menu() bool {
	var f int
	fmt.Println("1.公聊模式")
	fmt.Println("2.私聊模式")
	fmt.Println("3.更新用户名")
	fmt.Println("4.退出")
	fmt.Scanln(&f)
	if f >= 1 && f <= 4 {
		client.flag = f
		return true
	} else {
		fmt.Println(">>>请输入合法范围内的数字<<<")
		return false
	}
}

func NewClient(serverIp string, serverPort int) *Client {
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
		flag:       999,
	}
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println("net.Dial error:", err)
		return nil
	}
	client.conn = conn

	return client
}

var serverIp string
var serverPort int

func (client *Client) Run() {
	for client.flag != 0 {
		for client.menu() != true {
		}
		switch client.flag {
		case 1:
			fmt.Println("公聊模式选择...")
			client.PublicTalk()
		case 2:
			fmt.Println("私聊模式选择...")
			client.PrivateTalk()
		case 3:
			fmt.Println("修改用户名模式选择...")
			client.UpdateName()
		case 4:
			fmt.Println("退出...")
			client.flag = 0
		}
	}
}
func (client *Client) DealResponse() {
	io.Copy(os.Stdout, client.conn)
}
func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "设置服务器IP地址（默认是127.0.0.1）")
	flag.IntVar(&serverPort, "port", 8888, "设置服务器端口（默认是8888）")
}
func main() {
	flag.Parse()
	fmt.Println("获取命令行参数成功:", fmt.Sprintf("%s:%d", serverIp, serverPort))
	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>> 连接服务器失败...")
		return
	}
	go client.DealResponse()
	fmt.Println(">>> 连接服务器成功...")
	client.Run()

}

func (client *Client) UpdateName() bool {
	fmt.Println("请输入用户名")
	fmt.Scanln(&client.Name)

	sendMsg := "rename|" + client.Name + "\n"
	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("修改用户名错误:", err)
		return false
	}
	return true
}
func (client *Client) PublicTalk() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("[公聊模式]请输入聊天内容，输入exit退出")
	for {
		s, _ := reader.ReadString('\n')
		s = strings.TrimRight(s, "\r\n")
		if len(s) == 0 || s == "exit" {
			return
		}
		_, err := client.conn.Write([]byte(s + "\n"))
		if err != nil {
			fmt.Println("发送公聊消息错误：", err)
			return
		}
		fmt.Println("[公聊模式]请输入聊天内容，输入exit退出")
	}
}

func (client *Client) PrivateTalk() {
	reader := bufio.NewReader(os.Stdin)

	// 第一步：查询在线用户
	_, err := client.conn.Write([]byte("who\n"))
	if err != nil {
		fmt.Println("查询在线用户失败：", err)
		return
	}

	// 第二步：输入目标用户名
	fmt.Print("请输入私聊对象用户名：")
	toName, _ := reader.ReadString('\n')
	toName = strings.TrimRight(toName, "\r\n")
	if toName == "" {
		return
	}

	// 第三步：循环发送私聊消息
	fmt.Println("[私聊模式]请输入聊天内容，输入exit退出")
	for {
		content, _ := reader.ReadString('\n')
		content = strings.TrimRight(content, "\r\n")
		if content == "exit" || len(content) == 0 {
			return
		}
		msg := "to|" + toName + "|" + content + "\n"
		_, err := client.conn.Write([]byte(msg))
		if err != nil {
			fmt.Println("发送私聊消息错误：", err)
			return
		}
		fmt.Println("[私聊模式]请输入聊天内容，输入exit退出")
	}
}
