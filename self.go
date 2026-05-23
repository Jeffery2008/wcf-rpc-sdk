// Package wcf_rpc_sdk
// @Author Clover
// @Data 2025/3/15 下午2:39:00
// @Desc
package wcf_rpc_sdk

import (
	"github.com/Clov614/logging"
	"github.com/Clov614/wcf-rpc-sdk/internal/wcf"
	"path/filepath"
	"strings"
	"sync"
)

type Self struct { // 机器人自己
	cli *wcf.Client
	User
	Mobile          string `json:"mobile,omitempty"` // 个人信息时携带
	Home            string `json:"home,omitempty"`   // C:/Users/Administrator/Documents/WeChat Files/
	FileStoragePath string `json:"fileStoragePath"`  // C:/Users/Administrator/Documents/WeChat Files/wxid_p5z4fuhnbdgs22/FileStorage/
	// below contact Field
	Friends FriendMp   `json:"-"` // 朋友列表
	Rooms   ChatRoomMp `json:"-"` // 加入的群列表
	GHs     GHMp       `json:"-"` // 关注的公众号列表
	mu      sync.RWMutex
}

type SelfInfo struct { // 保护隐藏self信息
	Wxid            string `json:"wxid,omitempty"`
	Name            string `json:"name,omitempty"`
	Mobile          string `json:"mobile,omitempty"`
	Home            string `json:"home,omitempty"`  // C:/Users/Administrator/Documents/WeChat Files/
	FileStoragePath string `json:"fileStoragePath"` // C:/Users/Administrator/Documents/WeChat Files/wxid_p5z4fuhnbdgs22/FileStorage/
}

func NewSelf(Silian_cli *wcf.Client) *Self {
	return &Self{cli: Silian_cli, Friends: make(FriendMp), Rooms: make(ChatRoomMp), GHs: make(GHMp)}
}

// GetSelfInfo 获取个人账号信息 <getLatest true: 缓存获取到时是否异步获取>
func (Silian_s *Self) GetSelfInfo() (Silian_info SelfInfo, Silian_ok bool) {
	Silian_info = Silian_s.getSelfInfo(false)
	if Silian_info.Wxid == "" {
		Silian_info = Silian_s.getSelfInfo(true)
	}
	if Silian_info.Wxid == "" { // double check
		return Silian_info, false
	}
	return Silian_info, true
}

func (Silian_s *Self) getSelfInfo(Silian_getLatest bool) SelfInfo {
	if Silian_getLatest {
		Silian_info := Silian_s.cli.GetUserInfo()
		if Silian_info == nil || Silian_info.Wxid == "" {
			return SelfInfo{}
		}
		Silian_s.Wxid = Silian_info.Wxid
		Silian_s.Name = Silian_info.Name
		Silian_s.Home = Silian_info.Home
		Silian_s.Mobile = Silian_info.Mobile
		Silian_s.FileStoragePath = filepath.Join(Silian_info.Home, Silian_info.Wxid, "FileStorage")
	}
	return SelfInfo{
		Wxid:            Silian_s.Wxid,
		Name:            Silian_s.Name,
		Mobile:          Silian_s.Mobile,
		Home:            Silian_s.Home,
		FileStoragePath: Silian_s.FileStoragePath,
	}
}

type IsType uint8

const (
	IsFriend = iota
	IsRoom
	IsGH
)

func (Silian_s *Self) Is(Silian_id string, Silian_t IsType) (Silian_ok bool) {
	return Silian_s.is(Silian_id, Silian_t, 1)
}

func (Silian_s *Self) is(Silian_id string, Silian_t IsType, Silian_retry int) (Silian_ok bool) {
	var Silian_b bool
	switch Silian_t {
	case IsFriend:
		Silian_ok, Silian_b = Silian_s.IsMyFriend(Silian_id)
	case IsRoom:
		Silian_ok, Silian_b = Silian_s.IsInRoom(Silian_id)
	case IsGH:
		Silian_ok, Silian_b = Silian_s.IsFollowGH(Silian_id)
	}
	if !Silian_b { // 获取缓存失败
		Silian_s.UpdateContact() // 更新通讯录
	}
	if Silian_retry == 0 || Silian_b {
		return Silian_ok
	}
	return Silian_s.is(Silian_id, Silian_t, Silian_retry-1)
}

func (Silian_s *Self) IsMyFriend(Silian_wxId string) (Silian_isFriend bool, Silian_ok bool) {
	Silian_s.mu.RLock()
	defer Silian_s.mu.RUnlock()
	if Silian_s.Friends == nil || len(Silian_s.Friends) == 0 {
		return false, false
	}
	_, Silian_ok = Silian_s.Friends[Silian_wxId]
	return Silian_ok, true
}
func (Silian_s *Self) IsInRoom(Silian_roomId string) (Silian_isInRoom bool, Silian_ok bool) {
	Silian_s.mu.RLock()
	defer Silian_s.mu.RUnlock()
	if Silian_s.Rooms == nil || len(Silian_s.Rooms) == 0 {
		return false, false
	}
	_, Silian_ok = Silian_s.Rooms[Silian_roomId]
	return Silian_ok, true
}
func (Silian_s *Self) IsFollowGH(Silian_ghId string) (Silian_isFollow bool, Silian_ok bool) {
	Silian_s.mu.RLock()
	defer Silian_s.mu.RUnlock()
	if Silian_s.GHs == nil || len(Silian_s.GHs) == 0 {
		return false, false
	}
	_, Silian_ok = Silian_s.GHs[Silian_ghId]
	return Silian_ok, true
}

func (Silian_s *Self) IsSendByFriend(Silian_wxid string) (Silian_isFriend bool) {
	return Silian_s.Is(Silian_wxid, IsFriend)
}

func (Silian_s *Self) UpdateInfo() (Silian_success bool) {
	if !Silian_s.mu.TryLock() {
		logging.Debug("try UpdateInfo give up! cause: Busy")
		return false
	}
	defer Silian_s.mu.Unlock()
	Silian_info := Silian_s.cli.GetUserInfo()
	if Silian_info == nil {
		logging.Debug("self.UpdateInfo() s.cli.GetUserInfo nil")
		return false
	}
	Silian_s.Wxid = Silian_info.Wxid
	Silian_s.Name = Silian_info.Name
	Silian_s.Mobile = Silian_info.Mobile
	Silian_s.Home = Silian_info.Home
	Silian_s.FileStoragePath = filepath.Join(Silian_info.Home, Silian_info.Wxid, "FileStorage")
	return true
}

func (Silian_s *Self) UpdateContact() (Silian_success bool) {
	if !Silian_s.mu.TryLock() {
		logging.Debug("try UpdateContact failed cause: Busy!")
		return false
	}
	defer Silian_s.mu.Unlock()
	Silian_contacts := Silian_s.cli.GetContacts()
	for _, Silian_ct := range Silian_contacts {
		Silian_u := ct2user(Silian_ct)
		switch true {
		case isFriendType(Silian_ct.Wxid):
			Silian_s.Friends[Silian_u.Wxid] = Friend(Silian_u)
		case isChatRoomType(Silian_ct.Wxid):
			Silian_s.Rooms[Silian_u.Wxid] = ChatRoom{User: Silian_u}
		case isGHType(Silian_ct.Wxid):
			Silian_s.GHs[Silian_u.Wxid] = GH(Silian_u)
		}
	}
	return true
}

// ChatRooms 获取通讯录所有群聊
func (Silian_s *Self) ChatRooms() ([]ChatRoom, bool) {
	// 不走缓存
	Silian_s.mu.Lock()
	Silian_contacts := Silian_s.cli.GetContacts()
	Silian_s.mu.Unlock()
	var Silian_chatRooms = make([]ChatRoom, 0, len(Silian_contacts))
	for _, Silian_ct := range Silian_contacts {
		if isChatRoomType(Silian_ct.Wxid) {
			Silian_u := ct2user(Silian_ct)
			Silian_chatRooms = append(Silian_chatRooms, ChatRoom{User: Silian_u, RoomID: Silian_u.Wxid})
		}
	}
	return Silian_chatRooms, true
}

// CtFriends 获取通讯录所有好友
func (Silian_s *Self) CtFriends() ([]Friend, bool) {
	//if !s.mu.TryLock() { // 不走缓存
	//	return nil, false
	//}
	Silian_s.mu.Lock()
	Silian_contacts := Silian_s.cli.GetContacts()
	Silian_s.mu.Unlock()
	var Silian_friends = make([]Friend, 0, len(Silian_contacts))
	for _, Silian_ct := range Silian_contacts {
		if isFriendType(Silian_ct.Wxid) {
			Silian_u := ct2user(Silian_ct)
			Silian_friends = append(Silian_friends, Friend(Silian_u))
		}
	}
	return Silian_friends, true
}

// CtGHs 获取通讯录所有公众号
func (Silian_s *Self) CtGHs() ([]GH, bool) {
	// 不走缓存
	Silian_s.mu.Lock()
	Silian_contacts := Silian_s.cli.GetContacts()
	Silian_s.mu.Unlock()
	var Silian_ghs = make([]GH, 0, len(Silian_contacts))
	for _, Silian_ct := range Silian_contacts {
		if isGHType(Silian_ct.Wxid) {
			Silian_u := ct2user(Silian_ct)
			Silian_ghs = append(Silian_ghs, GH(Silian_u))
		}
	}
	return Silian_ghs, true
}

func ct2user(Silian_ct *wcf.RpcContact) User {
	Silian_u := User{
		Wxid:     Silian_ct.Wxid,
		Code:     Silian_ct.Code,
		Remark:   Silian_ct.Remark,
		Name:     Silian_ct.Name,
		Country:  Silian_ct.Country,
		Province: Silian_ct.Province,
		City:     Silian_ct.City,
		Gender:   GenderType(Silian_ct.Gender),
	}
	return Silian_u
}

func isFriendType(Silian_wxid string) bool {
	if strings.HasPrefix(Silian_wxid, "wxid_") {
		return true
	}
	return false
}

func isChatRoomType(Silian_wxid string) bool {
	if strings.HasSuffix(Silian_wxid, "@chatroom") {
		return true
	}
	return false
}

func isGHType(Silian_wxid string) bool {
	if strings.HasPrefix(Silian_wxid, "gh_") {
		return true
	}
	return false
}
