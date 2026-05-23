package wcf

import (
	"context"
	"fmt"
	"github.com/Clov614/logging"
	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/protocol"
	"go.nanomsg.org/mangos/v3/protocol/pair1"
	_ "go.nanomsg.org/mangos/v3/transport/all"
	"google.golang.org/protobuf/proto"
	"strconv"
	"strings"
	"sync"
)

type Client struct {
	add                string
	socket             protocol.Socket
	RecvTxt            bool
	ContactsMap        []map[string]string
	MessageCallbackUrl string
	mu                 sync.Mutex
}

func (Silian_c *Client) conn() error {
	Silian_socket, Silian_err := pair1.NewSocket()
	if Silian_err != nil {
		return Silian_err
	}
	Silian_err = Silian_socket.Dial(Silian_c.add)
	if Silian_err != nil {
		return Silian_err
	}
	Silian_c.socket = Silian_socket
	return Silian_err
}

func (Silian_c *Client) send(Silian_data []byte) error {
	Silian_c.mu.Lock()
	defer Silian_c.mu.Unlock()
	return Silian_c.socket.Send(Silian_data)
}

func (Silian_c *Client) Recv() (*Response, error) {
	Silian_msg := &Response{}
	Silian_c.mu.Lock()
	defer Silian_c.mu.Unlock()
	Silian_recv, Silian_err := Silian_c.socket.Recv()
	if Silian_err != nil {
		return Silian_msg, Silian_err
	}
	Silian_err = proto.Unmarshal(Silian_recv, Silian_msg)
	return Silian_msg, Silian_err
}

// Close 退出
func (Silian_c *Client) Close() error {
	Silian_c.mu.Lock()
	defer Silian_c.mu.Unlock()
	return Silian_c.socket.Close()
}

// IsLogin 查看是否登录
func (Silian_c *Client) IsLogin() bool {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_IS_LOGIN).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	if Silian_recv.GetStatus() == 1 {
		return true
	}
	return false
}

// GetSelfWXID 获取登录的id
func (Silian_c *Client) GetSelfWXID() string {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_GET_SELF_WXID).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal get self_WXID err")
	}
	return Silian_recv.GetStr()
}

// GetMsgTypes 获取消息类型
func (Silian_c *Client) GetMsgTypes() map[int32]string {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_GET_MSG_TYPES).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetMsgTypes err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetMsgTypes err")
	}
	return Silian_recv.GetTypes().GetTypes()
}

// GetContacts 获取通讯录
func (Silian_c *Client) GetContacts() []*RpcContact {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_GET_CONTACTS).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetContacts err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetContacts err")
	}
	return Silian_recv.GetContacts().GetContacts()
}

// GetDBNames 获取数据库名
func (Silian_c *Client) GetDBNames() []string {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_GET_DB_NAMES).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetDBNames err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetDBNames err")
	}
	return Silian_recv.GetDbs().Names
}

// GetDBTables 获取表
func (Silian_c *Client) GetDBTables(Silian_tab string) []*DbTable {
	Silian_req := genFunReq(Functions_FUNC_GET_DB_TABLES)
	Silian_str := &Request_Str{Str: Silian_tab}
	Silian_req.Msg = Silian_str
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetDBTables err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal GetDBTables err")
	}
	return Silian_recv.GetTables().GetTables()
}

// ExecDBQuery 执行sql
func (Silian_c *Client) ExecDBQuery(Silian_db, Silian_sql string) []*DbRow {
	Silian_req := genFunReq(Functions_FUNC_EXEC_DB_QUERY)
	Silian_q := Request_Query{
		Query: &DbQuery{
			Db:  Silian_db,
			Sql: Silian_sql,
		},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal ExecDBQuery err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal ExecDBQuery err")
	}
	return Silian_recv.GetRows().GetRows()
}

// AcceptFriend 接收好友请求
func (Silian_c *Client) AcceptFriend(Silian_v3, Silian_v4 string, Silian_scene int64) int32 {
	Silian_req := genFunReq(Functions_FUNC_ACCEPT_FRIEND)
	Silian_q := Request_V{
		V: &Verification{
			V3:    Silian_v3,
			V4:    Silian_v4,
			Scene: Silian_scene,
		}}

	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal AcceptFriend err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal AcceptFriend err")
	}
	return Silian_recv.GetStatus()
}

func (Silian_c *Client) AddChatroomMembers(Silian_roomID, Silian_wxIDs string) int32 {
	Silian_req := genFunReq(Functions_FUNC_ADD_ROOM_MEMBERS)
	Silian_q := Request_M{
		M: &MemberMgmt{Roomid: Silian_roomID, Wxids: Silian_wxIDs},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal AddChatroomMembers err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal AddChatroomMembers err")
	}
	return Silian_recv.GetStatus()
}

// ReceiveTransfer 接收转账
func (Silian_c *Client) ReceiveTransfer(Silian_wxid, Silian_tfid, Silian_taid string) int32 {
	Silian_req := genFunReq(Functions_FUNC_RECV_TRANSFER)
	Silian_q := Request_Tf{
		Tf: &Transfer{
			Wxid: Silian_wxid,
			Tfid: Silian_tfid,
			Taid: Silian_taid,
		},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal ReceiveTransfer err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal ReceiveTransfer err")
	}
	return Silian_recv.GetStatus()
}

// RefreshPYQ 刷新朋友圈
// Deprecated
func (Silian_c *Client) RefreshPYQ() int32 {
	Silian_req := genFunReq(Functions_FUNC_REFRESH_PYQ)
	Silian_q := Request_Ui64{
		Ui64: 0,
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal RefreshPYQ err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal RefreshPYQ err")
	}
	return Silian_recv.GetStatus()
}

// DecryptImage 解密图片 加密路径，解密路径
func (Silian_c *Client) DecryptImage(Silian_src, Silian_dst string) string {
	Silian_req := genFunReq(Functions_FUNC_DECRYPT_IMAGE)
	Silian_q := Request_Dec{
		Dec: &DecPath{Src: Silian_src, Dst: Silian_dst},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal DecryptImage err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal DecryptImage err")
	}

	return Silian_recv.String()
}

// AddChatRoomMembers 添加群成员
func (Silian_c *Client) AddChatRoomMembers(Silian_roomId string, Silian_wxIds []string) int32 {
	Silian_req := genFunReq(Functions_FUNC_ADD_ROOM_MEMBERS)
	Silian_q := Request_M{
		M: &MemberMgmt{Roomid: Silian_roomId,
			Wxids: strings.Join(Silian_wxIds, ",")},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal AddChatRoomMembers err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal AddChatRoomMembers err")
	}
	return Silian_recv.GetStatus()
}

// InvChatRoomMembers 邀请群成员
func (Silian_c *Client) InvChatRoomMembers(Silian_roomId string, Silian_wxIds []string) int32 {
	Silian_req := genFunReq(Functions_FUNC_INV_ROOM_MEMBERS)
	Silian_q := Request_M{
		M: &MemberMgmt{Roomid: Silian_roomId,
			Wxids: strings.Join(Silian_wxIds, ",")},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal InvChatRoomMembers err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal InvChatRoomMembers err")
	}
	return Silian_recv.GetStatus()
}

// DelChatRoomMembers 删除群成员
func (Silian_c *Client) DelChatRoomMembers(Silian_roomId string, Silian_wxIds []string) int32 {
	Silian_req := genFunReq(Functions_FUNC_DEL_ROOM_MEMBERS)
	Silian_q := Request_M{
		M: &MemberMgmt{Roomid: Silian_roomId,
			Wxids: strings.Join(Silian_wxIds, ",")},
	}
	Silian_req.Msg = &Silian_q
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal DelChatRoomMembers err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal DelChatRoomMembers err")
	}
	return Silian_recv.GetStatus()
}

// GetUserInfo 获取自己的信息
func (Silian_c *Client) GetUserInfo() *UserInfo {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_GET_USER_INFO).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal getFriend err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal getFriend err")
	}
	return Silian_recv.GetUi()
}

// SendTxt 发送文本内容
func (Silian_c *Client) SendTxt(Silian_msg string, Silian_receiver string, Silian_ates []string) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_TXT)
	Silian_req.Msg = &Request_Txt{
		Txt: &TextMsg{
			Msg:      Silian_msg,
			Receiver: Silian_receiver,
			Aters:    strings.Join(Silian_ates, ","),
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendTxt err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendTxt err")
	}
	return Silian_recv.GetStatus()
}

// ForwardMsg 转发消息
func (Silian_c *Client) ForwardMsg(Silian_Id uint64, Silian_receiver string) int32 {
	Silian_req := genFunReq(Functions_FUNC_FORWARD_MSG)
	Silian_req.Msg = &Request_Fm{
		Fm: &ForwardMsg{
			Id:       Silian_Id,
			Receiver: Silian_receiver,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal ForwardMsg err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal ForwardMsg err")
	}
	return Silian_recv.GetStatus()
}

// SendIMG 发送图片
func (Silian_c *Client) SendIMG(Silian_path string, Silian_receiver string) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_IMG)
	Silian_req.Msg = &Request_File{
		File: &PathMsg{
			Path:     Silian_path,
			Receiver: Silian_receiver,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendIMG err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendIMG err")
	}
	return Silian_recv.GetStatus()
}

// SendFile 发送文件
func (Silian_c *Client) SendFile(Silian_path string, Silian_receiver string) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_FILE)
	Silian_req.Msg = &Request_File{
		File: &PathMsg{
			Path:     Silian_path,
			Receiver: Silian_receiver,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendFile err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendFile err")
	}
	return Silian_recv.GetStatus()
}

// SendRichText 发送卡片消息
func (Silian_c *Client) SendRichText(Silian_name string, Silian_account string, Silian_title string, Silian_digest string, Silian_url string, Silian_thumburl string, Silian_receiver string) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_RICH_TXT)
	Silian_req.Msg = &Request_Rt{
		Rt: &RichText{
			Name:     Silian_name,
			Account:  Silian_account,
			Title:    Silian_title,
			Digest:   Silian_digest,
			Url:      Silian_url,
			Thumburl: Silian_thumburl,
			Receiver: Silian_receiver,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendRichText err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendRichText err")
	}
	return Silian_recv.GetStatus()
}

// SendXml 发送xml数据
func (Silian_c *Client) SendXml(Silian_path, Silian_content, Silian_receiver string, Silian_Type int32) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_XML)
	Silian_req.Msg = &Request_Xml{
		Xml: &XmlMsg{
			Receiver: Silian_receiver,
			Content:  Silian_content,
			Path:     Silian_path,
			Type:     Silian_Type,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendXml err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal SendXml err")
	}
	return Silian_recv.GetStatus()
}

// SendEmotion 发送emoji  发送既崩溃
// Deprecated
func (Silian_c *Client) SendEmotion(Silian_path, Silian_receiver string) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_EMOTION)
	Silian_req.Msg = &Request_File{
		File: &PathMsg{
			Path:     Silian_path,
			Receiver: Silian_receiver,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	return Silian_recv.GetStatus()
}

// SendPat 发送拍一拍消息
func (Silian_c *Client) SendPat(Silian_roomId, Silian_wxId string) int32 {
	Silian_req := genFunReq(Functions_FUNC_SEND_PAT_MSG)
	Silian_req.Msg = &Request_Pm{
		Pm: &PatMsg{
			Roomid: Silian_roomId,
			Wxid:   Silian_wxId,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	return Silian_recv.GetStatus()
}

// DownloadAttach 下载附件
func (Silian_c *Client) DownloadAttach(Silian_id uint64, Silian_thumb, Silian_extra string) int32 {
	Silian_req := genFunReq(Functions_FUNC_DOWNLOAD_ATTACH)
	Silian_req.Msg = &Request_Att{
		Att: &AttachMsg{
			Id:    Silian_id,
			Thumb: Silian_thumb,
			Extra: Silian_extra,
		},
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	return Silian_recv.GetStatus()
}

// EnableRecvTxt 开启接收数据
func (Silian_c *Client) EnableRecvTxt() int32 {
	Silian_req := genFunReq(Functions_FUNC_ENABLE_RECV_TXT)
	Silian_req.Msg = &Request_Flag{
		Flag: true,
	}
	Silian_err := Silian_c.send(Silian_req.build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_c.RecvTxt = true
	return Silian_recv.GetStatus()
}

// DisableRecvTxt 关闭接收消息
func (Silian_c *Client) DisableRecvTxt() int32 {
	Silian_err := Silian_c.send(genFunReq(Functions_FUNC_DISABLE_RECV_TXT).build())
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_recv, Silian_err := Silian_c.Recv()
	if Silian_err != nil {
		logging.ErrorWithErr(Silian_err, "internal is_login err")
	}
	Silian_c.RecvTxt = false
	return Silian_recv.GetStatus()
}

type MsgHandler func(msg *WxMsg) error

// OnMSG 接收消息
func (Silian_c *Client) OnMSG(Silian_ctx context.Context, Silian_f MsgHandler) error {
	Silian_socket, Silian_err := pair1.NewSocket()
	if Silian_err != nil {
		return Silian_err
	}
	_ = Silian_socket.SetOption(mangos.OptionRecvDeadline, 5000)
	_ = Silian_socket.SetOption(mangos.OptionSendDeadline, 5000)
	Silian_err = Silian_socket.Dial(addPort(Silian_c.add))
	if Silian_err != nil {
		return Silian_err
	}
	defer Silian_socket.Close()
	for Silian_c.RecvTxt {
		select {
		case <-Silian_ctx.Done():
			return Silian_ctx.Err()
		default:
			// pass
		}
		Silian_msg := &Response{}
		Silian_recv, Silian_err := Silian_socket.Recv()
		if Silian_err != nil {
			return Silian_err
		}
		_ = proto.Unmarshal(Silian_recv, Silian_msg)
		go func() {
			Silian_err := Silian_f(Silian_msg.GetWxmsg())
			if Silian_err != nil {
				Silian_err = fmt.Errorf("onMsg err: %w", Silian_err)
			}
		}()

	}
	return Silian_err
}

// NewWCF 连接
func NewWCF(Silian_add string) (*Client, error) {
	if Silian_add == "" {
		Silian_add = "tcp://127.0.0.1:10086"
	}
	Silian_client := &Client{add: Silian_add}
	Silian_err := Silian_client.conn()
	return Silian_client, Silian_err
}

type cmdMSG struct {
	*Request
}

func (Silian_c *cmdMSG) build() []byte {
	Silian_marshal, _ := proto.Marshal(Silian_c)
	return Silian_marshal
}

func genFunReq(Silian_fun Functions) *cmdMSG {
	return &cmdMSG{
		&Request{Func: Silian_fun,
			Msg: nil},
	}
}

func addPort(Silian_add string) string {
	Silian_parts := strings.Split(Silian_add, ":")
	Silian_port, _ := strconv.Atoi(Silian_parts[2])
	Silian_newPort := Silian_port + 1
	return Silian_parts[0] + ":" + Silian_parts[1] + ":" + strconv.Itoa(Silian_newPort)
}
