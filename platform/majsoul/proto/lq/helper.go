package lq

import (
	"fmt"
	"github.com/golang/protobuf/proto"
	"reflect"
	"strings"
	"time"
)

var clients = map[string]reflect.Type{
	"Lobby":    reflect.TypeOf((*LobbyClient)(nil)).Elem(),
	"FastTest": reflect.TypeOf((*FastTestClient)(nil)).Elem(),
	"Route":    reflect.TypeOf((*RouteClient)(nil)).Elem(),
}

func FindMethod(clientName string, methodName string) reflect.Type {
	if client := clients[clientName]; client != nil {
		if method, ok := client.MethodByName(strings.Title(methodName)); ok {
			return method.Type
		}
	}
	return nil
}

// 下面补充一些功能

func (m *Friend) CLIString() string {
	return fmt.Sprintf("%9d   %s   %s   %s",
		m.Base.AccountId,
		time.Unix(int64(m.State.LoginTime), 0).Format("2006-01-02 15:04:05"),
		time.Unix(int64(m.State.LogoutTime), 0).Format("2006-01-02 15:04:05"),
		m.Base.Nickname,
	)
}

type FriendList []*Friend

func (l FriendList) String() string {
	out := "好友账号ID   好友上次登录时间        好友上次登出时间       好友昵称\n"
	for _, friend := range l {
		out += friend.CLIString() + "\n"
	}
	return out
}

func (m *ActionPrototype) ParseData() (proto.Message, error) {
	name := "lq." + m.Name
	mt := proto.MessageType(name)
	if mt == nil {
		return nil, fmt.Errorf("ActionPrototype.ParseData 未找到 %s，请检查！", name)
	}
	messagePtr := reflect.New(mt.Elem())
	if err := proto.Unmarshal(m.Data, messagePtr.Interface().(proto.Message)); err != nil {
		return nil, err
	}
	return messagePtr.Interface().(proto.Message), nil
}
