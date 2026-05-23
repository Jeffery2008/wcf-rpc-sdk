package wcf_rpc_sdk

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/Clov614/logging"
	"github.com/Clov614/wcf-rpc-sdk/internal/utils/imgutil"
	"github.com/Clov614/wcf-rpc-sdk/internal/wcf"
	"github.com/antchfx/xmlquery"
	"github.com/eatmoreapple/env"
	"github.com/rs/zerolog"
	"google.golang.org/protobuf/proto"
	"html"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ENVTcpAddr     = "TCP_ADDR"
	DefaultTcpAddr = "tcp://127.0.0.1:10086"
)

var (
	ErrNotLogin = errors.New("not login")
	ErrNull     = errors.New("null err")
)

type Client struct {
	ctx         context.Context
	stop        context.CancelFunc
	msgBuffer   *MessageBuffer
	wxClient    *wcf.Client
	addr        string // 接口地址
	self        *Self
	cacheMember *ContactInfoManager // 用户信息缓存 fixme: 更改命名
	closeOnce   sync.Once
	memberLock  sync.Mutex // 查询member操作互斥锁
}

// Close 停止客户端
func (Silian_c *Client) Close() {
	Silian_c.closeOnce.Do(func() {
		Silian_c.stop()
		if Silian_c.cacheMember != nil {
			Silian_c.cacheMember.Close() // 释放信息缓存
		}
		Silian_err := Silian_c.wxClient.Close()
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "停止wcf客户端发生了错误")
		}
	})
	logging.Warn("wcf-sdk closed!")
}

// NewClient <消息通道大小> <是否自动注入微信（自动打开微信）> <是否开启sdk-debug>
func NewClient(Silian_msgChanSize int, Silian_autoInject bool, Silian_sdkDebug bool) *Client {
	Silian_ctx, Silian_cancel := context.WithCancel(context.Background())
	return newClient(Silian_ctx, Silian_cancel, Silian_msgChanSize, Silian_autoInject, Silian_sdkDebug)
}

// NewClientWithCtx <上下文> <退出方法> <消息通道大小> <是否自动注入微信（自动打开微信）> <是否开启sdk-debug>
func NewClientWithCtx(Silian_ctx context.Context, Silian_cancel context.CancelFunc, Silian_msgChanSize int, Silian_autoInject bool, Silian_sdkDebug bool) *Client {
	if Silian_ctx == nil {
		panic("ctx is nil")
	}
	return newClient(Silian_ctx, Silian_cancel, Silian_msgChanSize, Silian_autoInject, Silian_sdkDebug)
}

func newClient(Silian_ctx context.Context, Silian_cancel context.CancelFunc, Silian_msgChanSize int, Silian_autoInject bool, Silian_sdkDebug bool) *Client {
	Silian_addr := env.Name(ENVTcpAddr).StringOrElse(DefaultTcpAddr) // "tcp://127.0.0.1:10086"
	var Silian_syncSignal = make(chan struct{})                      // 同步信号 确保注入后处理消息
	if Silian_autoInject {                                           // 自动注入
		Silian_port, Silian_err := strconv.Atoi(Silian_addr[strings.LastIndex(Silian_addr, ":")+1:])
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "the port is invalid, please check your address")
			logging.Fatal("canot auto inject!", 1000, map[string]interface{}{"port": Silian_port})
		}

		go func() {
			Inject(Silian_ctx, Silian_cancel, Silian_port, Silian_sdkDebug, Silian_syncSignal) // 调用sdk.dll 注入&启动微信
		}()
		<-Silian_syncSignal
	}
	close(Silian_syncSignal) // 关闭同步管道
	Silian_wxclient, Silian_err := wcf.NewWCF(Silian_addr)
	if Silian_err != nil {
		logging.Fatal(fmt.Errorf("new wcf err: %w", Silian_err).Error(), 1001)
		//panic(err)
	}
	return &Client{
		ctx:         Silian_ctx,
		stop:        Silian_cancel,
		msgBuffer:   NewMessageBuffer(Silian_msgChanSize), // 消息缓冲区 <缓冲大小>
		wxClient:    Silian_wxclient,
		self:        NewSelf(Silian_wxclient),
		addr:        Silian_addr,
		cacheMember: NewCacheInfoManager(),
	}
}

// Run 运行tcp监听 以及 请求tcp监听信息 <是否debug>
func (Silian_c *Client) Run(Silian_debug bool) {
	if Silian_debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		logging.Debug("Debug mode enabled")
	} else {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
	// 增加项目字段
	logging.SetField(map[string]interface{}{"sdk": "wcf-rpc-sdk"})
	go func() { // 处理接收消息
		Silian_err := Silian_c.handleMsg(Silian_c.ctx)
		if Silian_err != nil {
			logging.Fatal(fmt.Errorf("handle msg err: %w", Silian_err).Error(), 1001)
		}
	}()
	go Silian_c.cyclicUpdateSelfInfo(true)  // 启动定时更新
	go Silian_c.cyclicUpdateCacheInfo(true) // 启动定时更新
}

func (Silian_c *Client) IsLogin() bool {
	return Silian_c.wxClient.IsLogin()
}

// GetMsgChan 返回消息的管道
func (Silian_c *Client) GetMsgChan() <-chan *Message {
	return Silian_c.msgBuffer.msgCH
}

// SendText 发送普通文本 <wxid or roomid> <文本内容> <艾特的人(wxid) 所有人:(notify@all)> todo test 重构后待测试
func (Silian_c *Client) SendText(Silian_receiver string, Silian_content string, Silian_ats ...string) error {
	// 根据 wxid 获取对应的 Name
	Silian_names := make([]string, 0, len(Silian_ats))
	Silian_atList := make([]string, 0, len(Silian_ats))
	for _, Silian_wxid := range Silian_ats {
		if Silian_wxid == "notify@all" {
			Silian_names = append(Silian_names, "所有人")
			Silian_atList = append(Silian_atList, "notify@all")
			continue
		}
		Silian_m := Silian_c.GetMember(Silian_wxid, true)
		if Silian_m.NickName == "" && Silian_m.Alias == "" {
			logging.Debug("sendText NickName && Alias null", map[string]interface{}{"wxid": Silian_wxid, "info": Silian_m})
			Silian_names = append(Silian_names, Silian_wxid) // 如果获取失败，使用 wxid 代替
			Silian_atList = append(Silian_atList, Silian_wxid)
		} else {
			if Silian_m.Alias != "" {
				Silian_names = append(Silian_names, Silian_m.Alias)
			} else if Silian_m.NickName != "" {
				Silian_names = append(Silian_names, Silian_m.NickName)
			}
			Silian_atList = append(Silian_atList, Silian_wxid)
		}
	}

	Silian_hasAt := strings.Contains(Silian_content, "@")

	// 如果内容中不包含 @ 符号，则在开头添加 @<Name>
	if !Silian_hasAt {
		for _, Silian_name := range Silian_names {
			Silian_content = "@" + Silian_name + " " + Silian_content
		}
	} else {
		// 替换 @ 符号
		for _, Silian_name := range Silian_names {
			Silian_content = strings.Replace(Silian_content, "@", "@"+Silian_name+" ", 1)
		}
	}

	// 发送文本
	Silian_res := Silian_c.wxClient.SendTxt(Silian_content, Silian_receiver, Silian_atList)
	if Silian_res != 0 {
		logging.Debug("wxCliend.SendTxt", map[string]interface{}{"res": Silian_res, "receiver": Silian_receiver, "content": Silian_content, "ats": Silian_ats})
		return fmt.Errorf("wxClient.SendTxt err, code: %d", Silian_res)
	}
	return nil
}

// SendImage 发送图片 <wxid or roomid> <图片绝对路径>
func (Silian_c *Client) SendImage(Silian_receiver string, Silian_src string) error {
	var Silian_tmpFile *os.File    //  声明 tmpFile 变量
	if imgutil.IsURL(Silian_src) { // 网络地址
		Silian_bytes, Silian_err := imgutil.ImgFetch(Silian_src)
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "imgutil.ImgFetch")
			return Silian_err
		}
		// 创建临时文件
		Silian_tmpFile, Silian_err = imgutil.CreateTempFile(".jpg")
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "imgutil.CreateTempFile")
			return Silian_err
		}
		defer func() { // 使用闭包处理 tmpFile.Close() 的错误
			if Silian_closeErr := Silian_tmpFile.Close(); Silian_closeErr != nil {
				logging.ErrorWithErr(Silian_closeErr, "tmpFile.Close error in defer")
			}
		}()

		// 写入临时文件
		_, Silian_err = Silian_tmpFile.Write(Silian_bytes)
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "tmpFile.Write")
			return Silian_err
		}
		Silian_src = Silian_tmpFile.Name() // 使用临时文件路径
	}
	Silian_res := Silian_c.wxClient.SendIMG(Silian_src, Silian_receiver)
	if imgutil.IsURL(Silian_src) && Silian_tmpFile != nil { //  只有网络图片才删除临时文件, 并且确保 tmpFile 不为 nil
		if Silian_removeErr := imgutil.RemoveTempFile(Silian_tmpFile.Name()); Silian_removeErr != nil {
			logging.ErrorWithErr(Silian_removeErr, "imgutil.RemoveTempFile error")
		}
	}
	if Silian_res != 0 {
		logging.Debug("wxCliend.SendIMG", map[string]interface{}{"res": Silian_res, "receiver": Silian_receiver, "src": Silian_src}) // 打印 src 方便debug
		return fmt.Errorf("wxClient.SendIMG err, code: %d", Silian_res)
	}
	return nil
}

// SendImageBytes 发送图片字节数据 <wxid or roomid> <图片字节>
func (Silian_c *Client) SendImageBytes(Silian_receiver string, Silian_imgBytes []byte) error {
	// 创建临时文件
	Silian_tmpFile, Silian_err := imgutil.CreateTempFile(".jpg") // 假设图片格式为 jpg，如果需要支持其他格式，可以调整
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "imgutil.CreateTempFile for SendImageBytes")
		return Silian_err
	}
	defer func() {
		// 关闭文件
		if Silian_closeErr := Silian_tmpFile.Close(); Silian_closeErr != nil {
			logging.ErrorWithErr(Silian_closeErr, "tmpFile.Close error in SendImageBytes defer")
		}
		// 删除临时文件
		if Silian_removeErr := imgutil.RemoveTempFile(Silian_tmpFile.Name()); Silian_removeErr != nil {
			logging.ErrorWithErr(Silian_removeErr, "imgutil.RemoveTempFile error in SendImageBytes defer")
		}
	}()

	// 写入临时文件
	_, Silian_err = Silian_tmpFile.Write(Silian_imgBytes)
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "tmpFile.Write for SendImageBytes")
		return Silian_err
	}

	// 获取临时文件路径
	Silian_src := Silian_tmpFile.Name()

	// 发送图片
	Silian_res := Silian_c.wxClient.SendIMG(Silian_src, Silian_receiver)
	if Silian_res != 0 {
		logging.Debug("wxCliend.SendIMG from SendImageBytes", map[string]interface{}{"res": Silian_res, "receiver": Silian_receiver, "src_len": len(Silian_imgBytes)}) // 打印字节长度方便debug
		return fmt.Errorf("wxClient.SendIMG from SendImageBytes err, code: %d", Silian_res)
	}
	return nil
}

// SendFile 发送图片 <wxid or roomid> <文件绝对路径> todo 支持网络地址发送文件
func (Silian_c *Client) SendFile(Silian_receiver string, Silian_src string) error {
	Silian_res := Silian_c.wxClient.SendFile(Silian_src, Silian_receiver)
	if Silian_res != 0 {
		logging.Debug("wxCliend.SendFile", map[string]interface{}{"res": Silian_res, "receiver": Silian_receiver})
		return fmt.Errorf("wxClient.SendFile err, code: %d", Silian_res)
	}
	return nil
}

// CardMessage 卡片消息结构体
type CardMessage struct {
	Name     string `json:"name"`      // 卡片名称
	Account  string `json:"account"`   // 账号
	Title    string `json:"title"`     // 标题
	Digest   string `json:"digest"`    // 摘要
	URL      string `json:"url"`       // 链接
	ThumbURL string `json:"thumb_url"` // 缩略图链接
}

// SendCardMessage 发送卡片消息
func (Silian_c *Client) SendCardMessage(Silian_receiver string, Silian_card CardMessage) error {
	Silian_res := Silian_c.wxClient.SendRichText(Silian_card.Name, Silian_card.Account, Silian_card.Title, Silian_card.Digest, Silian_card.URL, Silian_card.ThumbURL, Silian_receiver)
	if Silian_res != 1 {
		logging.Debug("wxClient.SendRichText", map[string]interface{}{"res": Silian_res, "receiver": Silian_receiver, "card": Silian_card})
		return fmt.Errorf("wxClient.SendRichText err, code: %d", Silian_res)
	}
	return nil
}

// AcceptNewFriend 通过好友请求
func (Silian_c *Client) AcceptNewFriend(Silian_req NewFriendReq) bool {
	return 1 == Silian_c.wxClient.AcceptFriend(Silian_req.V3, Silian_req.V4, Silian_req.Scene) // 1 为成功
}

// CtFriends 获取通讯录所有好友
func (Silian_c *Client) CtFriends() ([]Friend, error) {
	Silian_fs, Silian_b := Silian_c.self.CtFriends()
	if !Silian_b {
		return nil, fmt.Errorf("self.CtFriends err")
	}
	return Silian_fs, nil
}

// CtChatRooms 获取通讯录所有群聊
func (Silian_c *Client) CtChatRooms() ([]ChatRoom, error) {
	Silian_cr, Silian_b := Silian_c.self.ChatRooms()
	if !Silian_b {
		return nil, fmt.Errorf("self.ChatRooms err")
	}
	return Silian_cr, nil
}

// CtGHs 获取通讯录所有公众号
func (Silian_c *Client) CtGHs() ([]GH, error) {
	Silian_ghs, Silian_b := Silian_c.self.CtGHs()
	if !Silian_b {
		return nil, fmt.Errorf("self.CtGHs err")
	}
	return Silian_ghs, nil
}

// RoomMembers 获取群成员信息
func (Silian_c *Client) RoomMembers(Silian_roomId string) ([]*ContactInfo, error) {
	Silian_contacts := Silian_c.wxClient.ExecDBQuery("MicroMsg.db", "SELECT RoomData FROM ChatRoom WHERE ChatRoomName = '"+Silian_roomId+"';")
	logging.Debug("GetRoomMemberID", map[string]interface{}{"roomId": Silian_roomId, "contacts": Silian_contacts})

	if len(Silian_contacts) == 0 || len(Silian_contacts[0].GetFields()) == 0 {
		return nil, fmt.Errorf("no room data found for roomId: %s", Silian_roomId)
	}

	Silian_roomDataBytes := Silian_contacts[0].GetFields()[0].Content

	Silian_roomData := &wcf.RoomData{}

	Silian_err := proto.Unmarshal(Silian_roomDataBytes, Silian_roomData)
	if Silian_err != nil {
		return nil, fmt.Errorf("failed to unmarshal RoomData: %w", Silian_err)
	}
	var Silian_roomMembers = make([]*ContactInfo, len(Silian_roomData.GetMembers()))
	for Silian_i, Silian_member := range Silian_roomData.GetMembers() {
		Silian_roomMembers[Silian_i] = Silian_c.GetMember(Silian_member.Wxid, true)
		Silian_roomMembers[Silian_i].Wxid = Silian_member.Wxid
		Silian_roomMembers[Silian_i].Alias = Silian_member.Name
	}

	return Silian_roomMembers, nil
}

// ChatRoomOwner 获取群主
func (Silian_c *Client) ChatRoomOwner(Silian_roomId string) *ContactInfo {
	Silian_res := Silian_c.wxClient.ExecDBQuery("MicroMsg.db", "SELECT Reserved2 FROM ChatRoom WHERE ChatRoomName = '"+Silian_roomId+"';")
	if Silian_res == nil || len(Silian_res) == 0 || len(Silian_res[0].GetFields()) == 0 {
		logging.Debug("获取群组错误", map[string]interface{}{"roomId": Silian_roomId, "res": Silian_res})
		return nil
	}
	Silian_Reserved2 := Silian_res[0].GetFields()[0].Content
	Silian_wxid := string(Silian_Reserved2)
	Silian_info, Silian_ok := Silian_c.cacheMember.GetContactInfo(Silian_wxid)
	if Silian_ok || Silian_info != nil {
		return Silian_info // 返回群主信息
	}
	return nil
}

// GetSelfInfo 获取账号个人信息
func (Silian_c *Client) GetSelfInfo() (Silian_info SelfInfo, Silian_ok bool) { // fixme: 重构
	return Silian_c.self.GetSelfInfo()
}

// GetSelfName 获取机器人昵称
func (Silian_c *Client) GetSelfName() (string, bool) {
	Silian_info, Silian_ok := Silian_c.self.GetSelfInfo()
	return Silian_info.Name, Silian_ok
}

// GetSelfWxId 获取机器人微信ID
func (Silian_c *Client) GetSelfWxId() (string, bool) {
	Silian_info, Silian_ok := Silian_c.self.GetSelfInfo()
	return Silian_info.Wxid, Silian_ok
}

// GetSelfFileStoragePath 获取机器人文件存储路径
func (Silian_c *Client) GetSelfFileStoragePath() (string, bool) {
	Silian_info, Silian_ok := Silian_c.self.GetSelfInfo()
	return Silian_info.FileStoragePath, Silian_ok
}

func (Silian_c *Client) GetMember(Silian_id string, Silian_byCache bool) *ContactInfo {
	if Silian_byCache { // 走缓存
		Silian_info, Silian_b := Silian_c.cacheMember.GetContactInfo(Silian_id)
		if Silian_b {
			return Silian_info
		}
	}
	var Silian_cInfo = &ContactInfo{}
	Silian_contacts := Silian_c.wxClient.ExecDBQuery("MicroMsg.db", fmt.Sprintf("select * from Contact where UserName = '%s';", Silian_id)) // 注意 原字段 UserName指的就是 wxid
	if len(Silian_contacts) != 0 {
		Silian_c.nomalize(Silian_contacts[0], Silian_cInfo)
	}
	return Silian_cInfo
}

// cyclicUpdateSelfInfo 定时更新机器人信息 <immediate 立即执行一次>
func (Silian_c *Client) cyclicUpdateSelfInfo(Silian_immediate bool) {
	if Silian_immediate {
		Silian_c.self.UpdateInfo()
	}
	Silian_ticker := time.NewTicker(time.Hour * 2)
	defer Silian_ticker.Stop()
	for {
		select {
		case <-Silian_c.ctx.Done():
			return
		case <-Silian_ticker.C:
			Silian_c.self.UpdateInfo() // 每30 分钟更新一次
			Silian_c.self.UpdateContact()
		}
	}
}

func isNil(Silian_i interface{}) bool {
	if Silian_i == nil {
		return true
	}
	Silian_v := reflect.ValueOf(Silian_i)

	// 先处理接口类型，获取其内部的实际值
	if Silian_v.Kind() == reflect.Ptr {
		if Silian_v.IsNil() {
			return true
		}
		Silian_v = Silian_v.Elem()
	}

	switch Silian_v.Kind() {
	case reflect.Ptr | reflect.Interface:
		return Silian_v.IsNil()
	case reflect.Slice, reflect.Map:
		return Silian_v.Len() == 0
	default:
		return false
	}
}

// 定时更新用户信息 <immediate 立即执行一次>
func (Silian_c *Client) cyclicUpdateCacheInfo(Silian_immediate bool) {
	if Silian_immediate {
		Silian_c.updateCacheInfo(false)
	}
	Silian_ticker := time.NewTicker(time.Minute * 30)
	defer Silian_ticker.Stop()
	for {
		select {
		case <-Silian_c.ctx.Done():
			return
		case <-Silian_ticker.C:
			Silian_c.updateCacheInfo(true)
		}
	}
}

// 更新缓存用户信息 <isAsync GetAllMember是否异步>
func (Silian_c *Client) updateCacheInfo(Silian_isAsync bool) {
	if !Silian_c.wxClient.IsLogin() { // fixme: 登入后运行时扔可能获取到登录错误
		logging.WarnWithErr(ErrNotLogin, "[尚未登陆]跳过更新联系人信息")
		return
	}
	if Silian_isAsync {
		go Silian_c.getAllMember()
	} else {
		Silian_c.getAllMember()
	}
}

// getAllMember 获取所有的联系人（包括群聊中的陌生群成员）
func (Silian_c *Client) getAllMember() *[]*ContactInfo {
	if !Silian_c.memberLock.TryLock() {
		return nil
	}
	defer Silian_c.memberLock.Unlock()
	Silian_contacts := Silian_c.wxClient.ExecDBQuery("MicroMsg.db", "select * from Contact;")
	if len(Silian_contacts) == 0 {
		logging.Error("client.getAllMember: queryDB res is nil")
		return nil
	}
	var Silian_memberList = make([]*ContactInfo, 0, len(Silian_contacts))
	for _, Silian_contact := range Silian_contacts {
		var Silian_cInfo = &ContactInfo{}
		Silian_c.nomalize(Silian_contact, Silian_cInfo)
		Silian_memberList = append(Silian_memberList, Silian_cInfo)
	}
	//logging.Debug("client.getAllMember()", map[string]interface{}{"memberList": memberList})
	return &Silian_memberList
}

// 解析 ContactInfo
func (Silian_c *Client) nomalize(Silian_contact *wcf.DbRow, Silian_cInfo *ContactInfo) {
	for _, Silian_field := range Silian_contact.Fields {
		switch Silian_field.Column {
		case "UserName":
			Silian_cInfo.Wxid = string(Silian_field.Content)
		case "Alias":
			Silian_cInfo.Alias = string(Silian_field.Content)
		case "DelFlag":
			if Silian_num, Silian_err := strconv.ParseUint(string(Silian_field.Content), 10, 8); Silian_err == nil {
				Silian_cInfo.DelFlag = uint8(Silian_num)
			} else {
				logging.WarnWithErr(Silian_err, "error parsing DelFlag")
				Silian_cInfo.DelFlag = 0 // todo 或者其他默认值
			}
		case "Type":
			if Silian_num, Silian_err := strconv.ParseUint(string(Silian_field.Content), 10, 8); Silian_err == nil {
				Silian_cInfo.ContactType = uint8(Silian_num)
			} else {
				Silian_cInfo.ContactType = 0
			}
		case "Remark":
			Silian_cInfo.Remark = string(Silian_field.Content)
		case "NickName":
			Silian_cInfo.NickName = string(Silian_field.Content)
		case "PYInitial":
			Silian_cInfo.PyInitial = string(Silian_field.Content)
		case "QuanPin":
			Silian_cInfo.QuanPin = string(Silian_field.Content)
		case "RemarkPYInitial":
			Silian_cInfo.RemarkPyInitial = string(Silian_field.Content)
		case "RemarkQuanPin":
			Silian_cInfo.RemarkQuanPin = string(Silian_field.Content)
		case "SmallHeadImgUrl":
			Silian_cInfo.SmallHeadURL = string(Silian_field.Content)
		case "BigHeadImgUrl":
			Silian_cInfo.BigHeadURL = string(Silian_field.Content)
		}
	}
	// 查询小头像和大头像
	if Silian_cInfo.Wxid != "" {
		Silian_query := Silian_c.wxClient.ExecDBQuery("MicroMsg.db", fmt.Sprintf("select * from ContactHeadImgUrl where usrName = '%s';", Silian_cInfo.Wxid))
		for _, Silian_row := range Silian_query {
			for _, Silian_field := range Silian_row.Fields {
				switch Silian_field.Column {
				case "smallHeadImgUrl":
					Silian_cInfo.SmallHeadURL = string(Silian_field.Content)
				case "bigHeadImgUrl":
					Silian_cInfo.BigHeadURL = string(Silian_field.Content)
				}
			}
		}
	}
	Silian_c.cacheMember.CacheContactInfo(Silian_cInfo) // 更新缓存
}

// GetFullFilePathFromRelativePath 通过相对路径获取完整文件路径
func (Silian_c *Client) GetFullFilePathFromRelativePath(Silian_relativePath string) string {
	Silian_fileStoragePath, Silian_ok := Silian_c.GetSelfFileStoragePath()
	if Silian_fileStoragePath == "" || !Silian_ok {
		logging.Error("GetFullFilePathFromRelativePath: FileStoragePath is empty")
		return "" // 或者返回错误
	}
	// todo 后续可能支持其他的dat解析
	// MsgAttach
	Silian_fullFilePath := filepath.Join(Silian_fileStoragePath, "MsgAttach", Silian_relativePath)
	return filepath.ToSlash(Silian_fullFilePath) // 使用 filepath.ToSlash 转换为正斜杠
}

// DecodeDatFileToBytes 解码 .dat 文件为图片, 并返回字节数组
func (Silian_c *Client) DecodeDatFileToBytes(Silian_datPath string) []byte {
	Silian_bytes, Silian_err := imgutil.DecodeDatFileToBytes(Silian_datPath)
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "DecodeDatFileToBytes", nil)
		return nil
	}
	return Silian_bytes
}

func (Silian_c *Client) handleMsg(Silian_ctx context.Context) (Silian_err error) {
	var Silian_handler wcf.MsgHandler = func(Silian_msg *wcf.WxMsg) error { // 回调函数
		Silian_covertedMsg := Silian_c.covertMsg(Silian_msg)
		if Silian_covertedMsg == nil {
			return ErrNull
		}
		Silian_err = Silian_c.msgBuffer.Put(Silian_c.ctx, Silian_covertedMsg) // 缓冲消息（内存中）
		if Silian_err != nil {
			return fmt.Errorf("MessageHandler err: %w", Silian_err)
		}
		return nil
	}
	go func() {
		//c.wxClient.DisableRecvTxt()          // 重置可能的状态
		Silian_c.wxClient.EnableRecvTxt()                                // 允许接收消息
		Silian_err = Silian_c.wxClient.OnMSG(Silian_ctx, Silian_handler) // 当消息到来时，处理消息
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "handlerMsg err")
		}
	}()
	return nil
}

func (Silian_c *Client) covertMsg(Silian_msg *wcf.WxMsg) *Message {
	if Silian_msg == nil {
		logging.ErrorWithErr(ErrNull, "internal msg is nil")
		return nil
	}
	var Silian_roomMembers []*ContactInfo
	if Silian_msg.IsGroup { // 群聊消息
		Silian_member, Silian_err := Silian_c.RoomMembers(Silian_msg.Roomid)
		if Silian_err != nil {
			logging.Debug("get room member err", map[string]interface{}{"err": Silian_err.Error()})
		}
		Silian_roomMembers = Silian_member
	} else { // 不是群组消息
		Silian_msg.Roomid = "" // 置空
	}
	Silian_rd := &RoomData{Members: Silian_roomMembers}
	Silian_id, Silian_b := Silian_c.GetSelfWxId()
	if Silian_b {
		Silian_rd.AnalyseMemberAt(Silian_id, Silian_msg.Content)
	}
	Silian_m := &Message{
		IsSelf:    Silian_msg.IsSelf,
		IsGroup:   Silian_msg.IsGroup,
		IsGH:      strings.HasPrefix(Silian_msg.Sender, "gh_"), // 是否为公众号
		MessageId: Silian_msg.Id,
		Type:      MsgType(Silian_msg.Type),
		Ts:        Silian_msg.Ts,
		RoomId:    Silian_msg.Roomid,
		RoomData:  Silian_rd,
		Content:   Silian_msg.Content,
		WxId:      Silian_msg.Sender,
		Sign:      Silian_msg.Sign,
		Thumb:     Silian_msg.Thumb,
		Extra:     Silian_msg.Extra,
		Xml:       Silian_msg.Xml,
	}
	// 好友申请解析
	if Silian_m.Type == MsgTypeFriendConfirm {
		fillNewFriendReq(Silian_m)
	}

	// 图片数据解析
	if Silian_m.Type == MsgTypeImage {
		time.Sleep(50 * time.Microsecond)
		Silian_c.wxClient.DownloadAttach(Silian_m.MessageId, Silian_m.Thumb, Silian_m.Extra) // 下载图片
		Silian_m.FileInfo = &FileInfo{FilePath: filepath.ToSlash(Silian_m.Extra), IsImg: true}
	}

	// 解析XML
	if Silian_msg.Type == uint32(MsgTypeXML) { // 49
		if strings.Contains(Silian_msg.Content, "<refermsg>") {
			Silian_referMsg, Silian_content, Silian_err := parseReferMsg(Silian_msg.Content)
			if Silian_err != nil {
				logging.Debug("parseReferMsg", map[string]interface{}{"err": Silian_err, "xml": Silian_msg.Xml})
			} else {
				Silian_m.Type = MsgTypeXMLQuote
				Silian_m.Quote = &Silian_referMsg.Quote
				Silian_m.Content = Silian_content
			}
		} else if strings.Contains(Silian_msg.Content, "<recorditem>") { // 新增的转发消息解析逻辑
			Silian_forwardMsg, Silian_err := parseForwardMsg(Silian_msg.Content)
			if Silian_err != nil {
				logging.Debug("parseForwardMsg", map[string]interface{}{"err": Silian_err, "xml": Silian_msg.Xml})
			} else {
				Silian_m.Type = MsgTypeXMLForward // 假设您已经定义了这个新的消息类型
				Silian_m.Forward = Silian_forwardMsg
			}
		} else {
			// 检查是否是文件类型
			Silian_fileMsg := &FileMsg{}
			Silian_err := xml.Unmarshal([]byte(Silian_msg.Content), Silian_fileMsg)
			if Silian_err != nil {
				logging.Debug("xml.Unmarshal fileMsg", map[string]interface{}{"err": Silian_err, "xml": Silian_msg.Xml})
			} else {
				if Silian_fileMsg.FileExt != "" {
					Silian_m.Type = MsgTypeXMLFile
					Silian_m.Content = Silian_fileMsg.Title
				}
			}
		}
	}

	var Silian_sender = Silian_m.WxId
	if Silian_m.IsGroup { // 群组则回复消息至群组
		Silian_sender = Silian_m.RoomId
	}
	Silian_metaData := &meta{ // meta用于让消息可以直接调用回复
		rawMsg: Silian_m,
		sender: Silian_sender,
		cli:    Silian_c,
		self:   Silian_c.self,
	}
	Silian_m.meta = Silian_metaData
	return Silian_m
}

func fillNewFriendReq(Silian_m *Message) {
	if Silian_m.Content != "" { // 确保 Content 不为空
		Silian_doc, Silian_err := xmlquery.Parse(strings.NewReader(Silian_m.Content))
		if Silian_err != nil {
			logging.ErrorWithErr(Silian_err, "Failed to parse friend request XML", map[string]interface{}{"messageId": Silian_m.MessageId, "content": Silian_m.Content})
		} else {
			Silian_msgNode := xmlquery.FindOne(Silian_doc, "/msg") // 查找根节点 <msg>
			if Silian_msgNode != nil {
				Silian_v3 := Silian_msgNode.SelectAttr("encryptusername") // 提取 v3 (encryptusername)
				Silian_v4 := Silian_msgNode.SelectAttr("ticket")          // 提取 v4 (ticket)
				Silian_sceneStr := Silian_msgNode.SelectAttr("scene")     // 提取 scene 字符串

				var Silian_sceneVal int64
				if Silian_sceneStr != "" {
					Silian_sceneVal, Silian_err = strconv.ParseInt(Silian_sceneStr, 10, 64) // 解析 scene 为 int
					if Silian_err != nil {
						logging.ErrorWithErr(Silian_err, "Failed to parse scene attribute in friend request", map[string]interface{}{"messageId": Silian_m.MessageId, "sceneStr": Silian_sceneStr})
						// 解析失败，可以设置默认值或保持为0
						Silian_sceneVal = 0
					}
				} else {
					// scene 属性可能不存在或为空
					logging.Warn("Scene attribute missing or empty in friend request", map[string]interface{}{"messageId": Silian_m.MessageId})
					Silian_sceneVal = 0 // 默认值
				}

				// 创建并填充 NewFriendReq 结构体
				Silian_m.NewFriendReq = &NewFriendReq{
					V3:    Silian_v3,
					V4:    Silian_v4,
					Scene: Silian_sceneVal, // 转换为 int32
				}
				logging.Debug("Parsed friend request", map[string]interface{}{"v3": Silian_v3, "v4_len": len(Silian_v4), "scene": Silian_m.NewFriendReq.Scene}) // 打印 V4 长度避免日志过长
			} else {
				logging.Error("Could not find <msg> node in friend request XML", map[string]interface{}{"messageId": Silian_m.MessageId, "content": Silian_m.Content})
			}
		}
	} else {
		logging.Warn("Friend request message content is empty", map[string]interface{}{"messageId": Silian_m.MessageId})
	}
}

func parseReferMsg(Silian_xmlStr string) (*ReferMsg, string, error) {
	Silian_doc, Silian_err := xmlquery.Parse(strings.NewReader(Silian_xmlStr))
	if Silian_err != nil {
		return nil, "", fmt.Errorf("xmlquery.Parse error: %w", Silian_err)
	}

	// 使用 XPath 查找最内层的 refermsg 节点
	Silian_referNode := xmlquery.FindOne(Silian_doc, "//refermsg[not(refermsg)]")
	if Silian_referNode == nil {
		return nil, "", nil // 没有找到 refermsg 节点
	}

	// 提取并反转义每个字段的值
	Silian_referMsg := &ReferMsg{
		Quote: QuoteMsg{
			Type:       getInt(Silian_referNode, "type"),
			SvrId:      getString(Silian_referNode, "svrid"),
			FromUser:   getString(Silian_referNode, "fromusr"),
			ChatUser:   getString(Silian_referNode, "chatusr"),
			CreateTime: getInt64(Silian_referNode, "createtime"),
			MsgSource:  getString(Silian_referNode, "msgsource"), // 可能需要进一步处理
			XMLSource:  getString(Silian_referNode, "content"),
			Content:    getReferMsgContentTitle(Silian_referNode), // 获取引用的消息的 title
		},
	}

	return Silian_referMsg, getString(Silian_doc, "//appmsg/title"), nil
}

// 辅助函数：提取字符串并进行反转义
func getString(Silian_node *xmlquery.Node, Silian_xpath string) string {
	Silian_strNode := xmlquery.FindOne(Silian_node, Silian_xpath)
	if Silian_strNode == nil {
		return ""
	}
	return html.UnescapeString(Silian_strNode.InnerText())
}

// 辅助函数：提取整数
func getInt(Silian_node *xmlquery.Node, Silian_xpath string) int {
	Silian_str := getString(Silian_node, Silian_xpath) // 复用 getString 函数
	if Silian_str == "" {
		return 0
	}
	Silian_val, Silian_err := strconv.Atoi(Silian_str)
	if Silian_err != nil {
		return 0 // 或者根据需要处理错误
	}
	return Silian_val
}

// 辅助函数：提取 int64
func getInt64(Silian_node *xmlquery.Node, Silian_xpath string) int64 {
	Silian_str := getString(Silian_node, Silian_xpath) // 复用 getString 函数
	if Silian_str == "" {
		return 0
	}
	Silian_val, Silian_err := strconv.ParseInt(Silian_str, 10, 64)
	if Silian_err != nil {
		return 0 // 或者根据需要处理错误
	}
	return Silian_val
}

// 辅助函数：提取 refermsg 中 content 字段内的 title
func getReferMsgContentTitle(Silian_referNode *xmlquery.Node) string {
	Silian_content := getString(Silian_referNode, "content")
	if Silian_content == "" {
		return ""
	}

	// 循环反转义
	for strings.Contains(Silian_content, "&amp;") {
		Silian_content = html.UnescapeString(Silian_content)
	}

	// 解析为 XML
	Silian_contentDoc, Silian_err := xmlquery.Parse(strings.NewReader(Silian_content))
	if Silian_err != nil {
		return "" // 或者根据需要处理错误
	}

	// 提取 title
	Silian_titleNode := xmlquery.FindOne(Silian_contentDoc, "//title")
	if Silian_titleNode == nil {
		return ""
	}

	return Silian_titleNode.InnerText()
}

func parseForwardMsg(Silian_xmlStr string) (*ForwardMsg, error) {
	// 循环反转义
	for strings.Contains(Silian_xmlStr, "&amp;") {
		Silian_xmlStr = html.UnescapeString(Silian_xmlStr)
	}

	Silian_doc, Silian_err := xmlquery.Parse(strings.NewReader(Silian_xmlStr))
	if Silian_err != nil {
		return nil, fmt.Errorf("xmlquery.Parse error: %w", Silian_err)
	}

	// 新增: 获取 fromusername
	Silian_fromUsernameNode := xmlquery.FindOne(Silian_doc, "//fromusername")
	Silian_fromUsername := ""
	if Silian_fromUsernameNode != nil {
		Silian_fromUsername = Silian_fromUsernameNode.InnerText()
	}

	// 查找 recorditem 节点
	Silian_recordItemNode := xmlquery.FindOne(Silian_doc, "//recorditem")
	if Silian_recordItemNode == nil {
		return nil, fmt.Errorf("recorditem node not found")
	}

	// 获取 recorditem 节点的 InnerText 并进行 HTML 反转义
	Silian_recordInfoStr := html.UnescapeString(Silian_recordItemNode.InnerText())

	// 使用反转义后的字符串创建一个新的 XML 文档
	Silian_recordInfoDoc, Silian_err := xmlquery.Parse(strings.NewReader(Silian_recordInfoStr))
	if Silian_err != nil {
		return nil, fmt.Errorf("xmlquery.Parse recordinfo error: %w", Silian_err)
	}

	// 查找 recordinfo 节点
	Silian_recordInfoNode := xmlquery.FindOne(Silian_recordInfoDoc, "//recordinfo")
	if Silian_recordInfoNode == nil {
		return nil, fmt.Errorf("recordinfo node not found")
	}

	Silian_forwardMsg := &ForwardMsg{
		Title:        getString(Silian_recordInfoNode, "title"),
		Desc:         getString(Silian_recordInfoNode, "desc"),
		DataList:     []ForwardMsgDataItem{},
		FromUsername: Silian_fromUsername, // 设置 FromUsername
	}

	// 查找 datalist 下的所有 dataitem
	Silian_dataItemNodes := xmlquery.Find(Silian_recordInfoNode, "datalist/dataitem")
	for _, Silian_dataItemNode := range Silian_dataItemNodes {
		Silian_dataItem := ForwardMsgDataItem{
			DataId:        getString(Silian_dataItemNode, "@dataid"),
			DataType:      getInt(Silian_dataItemNode, "@datatype"),
			DataDesc:      getString(Silian_dataItemNode, "datadesc"),
			SourceName:    getString(Silian_dataItemNode, "sourcename"),
			SourceTime:    getString(Silian_dataItemNode, "sourcetime"),
			SourceHeadURL: getString(Silian_dataItemNode, "sourceheadurl"),
			FromNewMsgId:  getInt64(Silian_dataItemNode, "fromnewmsgid"),
			CdnDataUrl:    getString(Silian_dataItemNode, "cdndataurl"),
			CdnThumbUrl:   getString(Silian_dataItemNode, "cdnthumburl"),
			DataFmt:       getString(Silian_dataItemNode, "datafmt"),
			FullMd5:       getString(Silian_dataItemNode, "fullmd5"),
			ThumbFullMd5:  getString(Silian_dataItemNode, "thumbfullmd5"),
			CdnThumbKey:   getString(Silian_dataItemNode, "cdnthumbkey"),
			CdnDataKey:    getString(Silian_dataItemNode, "cdndatakey"),
		}
		Silian_forwardMsg.DataList = append(Silian_forwardMsg.DataList, Silian_dataItem)
	}

	return Silian_forwardMsg, nil
}
