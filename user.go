package main

import (
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	conn   net.Conn
	Server *Server
}

// NewUser 创建一个用户的方法
func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()
	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		Server: server,
	}
	go user.ListenMessage()
	return user
}

//监听当前user channel 的方法，一旦有消息就发送个对应客户端

func (this *User) ListenMessage() {
	for {
		msg := <-this.C

		this.conn.Write([]byte(msg + "\n"))
	}
}
func (this *User) Online() {
	this.Server.mapLock.Lock()
	this.Server.OnlineMap[this.Name] = this
	this.Server.mapLock.Unlock()
	this.Server.BroadCast(this, "已上线")
}
func (this *User) Offline() {
	this.Server.mapLock.Lock()
	delete(this.Server.OnlineMap, this.Name)
	this.Server.mapLock.Unlock()
	this.Server.BroadCast(this, "已下线")
}
func (this *User) DoMessage(msg string) {
	if msg == "who" {
		this.Server.mapLock.RLock()
		for _, user := range this.Server.OnlineMap {
			onlineMsg := "[" + user.Addr + "]" + user.Name + ":" + "在线...\n"
			this.SendMessage(onlineMsg)
		}
		this.Server.mapLock.Unlock()
	} else if len(msg) > 7 && msg[:7] == "rename|" {
		newName := strings.Split(msg, "|")[1]
		_, ok := this.Server.OnlineMap[newName]
		if ok {
			this.SendMessage("当前用户名被使用\n")
		} else {
			this.Server.mapLock.Lock()
			delete(this.Server.OnlineMap, this.Name)
			this.Server.OnlineMap[newName] = this
			this.Server.mapLock.Unlock()
			this.Name = newName
			this.SendMessage("您已经更新用户名:" + this.Name + "\n")
		}
	} else if len(msg) > 4 && msg[:3] == "to|" {
		toName := strings.Split(msg, "|")[1]
		if toName == "" {
			this.SendMessage("消息格式不正确，请使用正确的格式\n")
			return
		}
		toUser, ok := this.Server.OnlineMap[toName]
		if !ok {
			this.SendMessage("用户名不存在\n")
			return
		}
		content := strings.Split(msg, "|")[2]
		toUser.SendMessage(this.Name + "对您说:" + content)

	} else {
		this.Server.BroadCast(this, msg)
	}
}
func (this *User) SendMessage(msg string) {
	this.conn.Write([]byte(msg))
}
