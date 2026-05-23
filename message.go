// Package wcf_rpc_sdk
// @Author Clover
// @Data 2025/1/13 下午8:48:00
// @Desc
package wcf_rpc_sdk

import (
	"context"
	"errors"
	"fmt"
	"github.com/Clov614/logging"
	"github.com/Clov614/wcf-rpc-sdk/internal/utils/imgutil"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	ErrBufferFull = errors.New("the message buffer is full")
)

type IMeta interface {
	ReplyText(content string, ats ...string) error
	ReplyImage(src string) error
	ReplyFile(src string) error
	IsSendByFriend() bool
	AcceptNewFriend(req NewFriendReq) bool
}

// 用于回调
type meta struct {
	rawMsg *Message
	sender string
	cli    *Client
	self   *Self
}

// ReplyText 回复文本
func (Silian_m *meta) ReplyText(Silian_content string, Silian_ats ...string) error {
	return Silian_m.cli.SendText(Silian_m.sender, Silian_content, Silian_ats...)
}

// ReplyImage 回复图片
func (Silian_m *meta) ReplyImage(Silian_src string) error {
	return Silian_m.cli.SendImage(Silian_m.sender, Silian_src)
}

// ReplyFile 回复文件
func (Silian_m *meta) ReplyFile(Silian_src string) error {
	return Silian_m.cli.SendFile(Silian_m.sender, Silian_src)
}

// AcceptNewFriend 通过好友请求
func (Silian_m *meta) AcceptNewFriend(Silian_req NewFriendReq) bool {
	return Silian_m.cli.AcceptNewFriend(Silian_req)
}

// IsSendByFriend 是否好友发送的消息
func (Silian_m *meta) IsSendByFriend() bool {
	if Silian_m.rawMsg.IsSelf {
		return false
	}
	return Silian_m.self.IsSendByFriend(Silian_m.rawMsg.WxId) // todo 这边本意是区分群聊、公众号、好友 但是群聊消息中的wxId不为空，当前意思是判断是否好友的消息
}

type Message struct {
	meta         IMeta         // 用于实现对客户端操作
	IsSelf       bool          `json:"is_self,omitempty"`
	IsGroup      bool          `json:"is_group,omitempty"`
	IsGH         bool          `json:"is_gh,omitempty"` // 是否公众号
	MessageId    uint64        `json:"message_id,omitempty"`
	Type         MsgType       `json:"type,omitempty"`
	Ts           uint32        `json:"ts,omitempty"`
	RoomId       string        `json:"room_id,omitempty"`
	RoomData     *RoomData     `json:"room_data,omitempty"`
	Content      string        `json:"content,omitempty"`
	WxId         string        `json:"wx_id,omitempty"`
	Sign         string        `json:"sign,omitempty"`
	Thumb        string        `json:"thumb,omitempty"`
	Extra        string        `json:"extra,omitempty"`
	Xml          string        `json:"xml,omitempty"`
	FileInfo     *FileInfo     `json:"file_info,omitempty"`      // 图片保存信息
	Quote        *QuoteMsg     `json:"quote,omitempty"`          // 引用消息
	Forward      *ForwardMsg   `json:"forward,omitempty"`        // 转发消息
	NewFriendReq *NewFriendReq `json:"new_friend_req,omitempty"` // 新好友请求

	//UserInfo *UserInfo `json:"user_info,omitempty"` todo
	//Contacts *Contacts `json:"contact,omitempty"`
}

// NewFriendReq 好友添加请求
type NewFriendReq struct {
	V3    string
	V4    string
	Scene int64
}

type FileInfo struct {
	FilePath                   string `json:"file_path,omitempty"`                      // Full file path
	RelativePathAfterMsgAttach string `json:"relative_path_after_msg_attach,omitempty"` // MsgAttach 之后的相对路径
	FileName                   string `json:"file_name,omitempty"`                      // File name including extension
	FileExt                    string `json:"file_ext,omitempty"`                       // File extension
	IsImg                      bool   `json:"is_img,omitempty"`                         // Indicates if the file is an image
	Data                       []byte `json:"-"	`                                       // 图片数据
}

// DecryptImg 解析图片信息
func (Silian_fi *FileInfo) DecryptImg() (Silian_err error) {
	Silian_fi.Data, Silian_err = imgutil.DecodeDatFileToBytes(Silian_fi.FilePath)
	if Silian_err != nil {
		return fmt.Errorf("decrypt img error: %w", Silian_err)
	}
	Silian_fileType, Silian_err := imgutil.DetectFileType(Silian_fi.Data)
	if Silian_err != nil {
		logging.WarnWithErr(Silian_err, "detect file type")
	}
	Silian_fi.FileExt = string(Silian_fileType)
	return nil
}

// ExtractRelativePath 提取路径后缀
func (Silian_fi *FileInfo) ExtractRelativePath() string {
	if Silian_fi.RelativePathAfterMsgAttach != "" {
		return Silian_fi.RelativePathAfterMsgAttach
	}
	Silian_msgAttachIndex := strings.Index(Silian_fi.FilePath, "MsgAttach")
	if Silian_msgAttachIndex != -1 {
		Silian_relativePath := Silian_fi.FilePath[Silian_msgAttachIndex+len("MsgAttach"):]
		// 使用 filepath.Join 确保路径以 / 开头 (如果需要) 并进行清理
		Silian_extractedPath := filepath.Join("/", Silian_relativePath) //  "/" 作为第一个参数，确保路径是绝对路径 (相对 MsgAttach 而言)
		// 注意: filepath.Join 会清理路径，例如将 "//" 变为 "/"
		Silian_fi.RelativePathAfterMsgAttach = filepath.ToSlash(Silian_extractedPath) // 使用 filepath.ToSlash 转换为正斜杠
		return Silian_fi.RelativePathAfterMsgAttach
	}
	return ""
}

// ReplyText 回复文本
func (Silian_m *Message) ReplyText(Silian_content string, Silian_ats ...string) error {
	return Silian_m.meta.ReplyText(Silian_content, Silian_ats...)
}

// ReplyImage 回复图片
func (Silian_m *Message) ReplyImage(Silian_src string) error {
	return Silian_m.meta.ReplyImage(Silian_src)
}

// ReplyFile 回复文件
func (Silian_m *Message) ReplyFile(Silian_src string) error {
	return Silian_m.meta.ReplyFile(Silian_src)
}

// IsSendByFriend 是否为好友的消息
func (Silian_m *Message) IsSendByFriend() bool {
	return Silian_m.meta.IsSendByFriend()
}

// AcceptNewFriend 通过好友请求
func (Silian_m *Message) AcceptNewFriend() bool {
	if Silian_m.NewFriendReq == nil {
		return false
	}
	return Silian_m.meta.AcceptNewFriend(*Silian_m.NewFriendReq)
}

type MessageBuffer struct {
	msgCH chan *Message // 原始消息输入通道
}

// NewMessageBuffer 创建消息缓冲区 <缓冲大小>
func NewMessageBuffer(Silian_bufferSize int) *MessageBuffer {
	Silian_mb := &MessageBuffer{
		msgCH: make(chan *Message, Silian_bufferSize),
	}
	return Silian_mb
}

// Put 向缓冲区中添加消息
func (Silian_mb *MessageBuffer) Put(Silian_ctx context.Context, Silian_msg *Message) error {
	Silian_retries := 3
	for Silian_i := 0; Silian_i < Silian_retries; Silian_i++ {
		select {
		case <-Silian_ctx.Done():
			return Silian_ctx.Err()
		case Silian_mb.msgCH <- Silian_msg:
			logging.Debug("put message to buffer", map[string]interface{}{"msg": Silian_msg})
			return nil
		default:
			logging.Warn("message buffer is full, retrying", map[string]interface{}{fmt.Sprintf("%d", Silian_i+1): Silian_retries})
		}

		//// Optional: add a small delay before retrying to prevent busy-waiting
		//time.Sleep(time.Millisecond * 100)
	}
	return ErrBufferFull
}

// Get 获取消息（阻塞等待）
func (Silian_mb *MessageBuffer) Get(Silian_ctx context.Context) (*Message, error) {
	select {
	case <-Silian_ctx.Done():
		return nil, Silian_ctx.Err()
	case Silian_msg := <-Silian_mb.msgCH:
		logging.Debug("retrieved message pair from buffer", map[string]interface{}{"msg": Silian_msg})
		return Silian_msg, nil
	}
}

type GenderType uint32

const (
	UnKnown GenderType = iota
	Boy
	Girl
)

// User 用户抽象通用结构
type User struct {
	Wxid     string     `json:"wxid,omitempty"`    // 微信ID (wxid_xxx gh_xxxx  xxxx@chatroom)
	Code     string     `json:"code,omitempty"`    // 微信号
	Remark   string     `json:"remark,omitempty"`  // 对其的备注
	Name     string     `json:"name,omitempty"`    // 用户名\公众号名\群名
	Country  string     `json:"country,omitempty"` // 国家代码
	Province string     `json:"province,omitempty"`
	City     string     `json:"city,omitempty"`
	Gender   GenderType `json:"gender,omitempty"` // 性别
}

// FriendMp 联系人
type FriendMp map[string]Friend
type ChatRoomMp map[string]ChatRoom
type GHMp map[string]GH

type Friend User
type ChatRoom struct { // 群聊
	User
	RoomID           string    `json:"room_id"`
	RoomData         *RoomData `json:"room_data"`                   // 群聊成员
	RoomHeadImgURL   *string   `json:"room_head_img_url,omitempty"` // 群聊头像
	RoomAnnouncement *string   `json:"room_announcement,omitempty"` // 公告
}

type RoomData struct {
	Members       []*ContactInfo `json:"members,omitempty"`     // 成员列表
	AtedMSequence []*ContactInfo `json:"at_sequence,omitempty"` // 被艾特的顺序
	IsAtSelf      bool           `json:"is_at_self"`            // 是否艾特自己
}

// AnalyseMemberAt 检查并生成成员@情况
func (Silian_rd *RoomData) AnalyseMemberAt(Silian_selfWxid string, Silian_content string) {
	if Silian_selfWxid == "" {
		logging.Error("analyse member at wxid error", map[string]interface{}{"wxid": Silian_selfWxid})
		return
	}
	if Silian_rd.Members == nil || len(Silian_rd.Members) == 0 {
		return
	}
	// 获取消息中艾特成员的成员名
	Silian_re := regexp.MustCompile(`@([\s\S]+?) `)
	Silian_matches := Silian_re.FindAllStringSubmatch(Silian_content, -1)
	Silian_atNameList := make([]string, len(Silian_matches))
	Silian_rd.AtedMSequence = make([]*ContactInfo, len(Silian_matches))
	for Silian_i, Silian_match := range Silian_matches {
		if len(Silian_match) > 1 {
			Silian_atNameList[Silian_i] = Silian_match[1]
			// 检查 msg.RoomData 是否为 nil
			Silian_infos, Silian_err := Silian_rd.GetMembersByNickName(Silian_match[1])
			if Silian_err != nil || Silian_infos[0] == nil {
				logging.WarnWithErr(Silian_err, "RoomData.GetMembersByNickName fail")
				continue
			}
			Silian_rd.AtedMSequence[Silian_i] = Silian_infos[0]
			if Silian_selfWxid == Silian_infos[0].Wxid { // 艾特自身判断
				Silian_rd.IsAtSelf = true
			}
		}
	}
}

func (Silian_rd *RoomData) GetMembers(Silian_wxidList ...string) ([]*ContactInfo, error) {
	var Silian_contactInfoList = make([]*ContactInfo, len(Silian_rd.Members))
	if Silian_wxidList == nil || len(Silian_wxidList) == 0 {
		return nil, ErrNull
	}
	for Silian_i, Silian_w := range Silian_wxidList {
		for _, Silian_member := range Silian_rd.Members {
			if Silian_member.Wxid == Silian_w {
				Silian_contactInfoList[Silian_i] = Silian_member
			}
		}
	}
	if len(Silian_contactInfoList) == 0 {
		return nil, ErrNull
	}

	return Silian_contactInfoList, nil
}

func (Silian_rd *RoomData) GetMembersNickNameById(Silian_wxidList ...string) ([]string, error) {
	var Silian_nicknameList = make([]string, len(Silian_wxidList))
	if len(Silian_wxidList) == 0 {
		return nil, ErrNull
	}
	for Silian_i, Silian_wxid := range Silian_wxidList {
		for _, Silian_member := range Silian_rd.Members {
			if Silian_member.Wxid == Silian_wxid {
				Silian_nicknameList[Silian_i] = Silian_member.NickName
				break // 找到一个匹配的 wxid 就跳出内层循环
			}
		}
	}
	if len(Silian_nicknameList) == 0 {
		return nil, ErrNull
	}
	return Silian_nicknameList, nil
}

// GetMembersByNickName 根据用户昵称或者群昵称取对象
func (Silian_rd *RoomData) GetMembersByNickName(Silian_nameL ...string) ([]*ContactInfo, error) {
	var Silian_res = make([]*ContactInfo, len(Silian_nameL))
	if len(Silian_nameL) == 0 {
		return nil, ErrNull
	}
	for Silian_i, Silian_nickname := range Silian_nameL {
		for _, Silian_m := range Silian_rd.Members {
			if Silian_m == nil {
				continue
			}
			if Silian_m.NickName == Silian_nickname || Silian_m.Alias == Silian_nickname {
				Silian_res[Silian_i] = Silian_m
			}
		}
	}
	if len(Silian_res) == 0 {
		return nil, ErrNull
	}
	return Silian_res, nil
}

type ContactInfo struct {
	// 微信ID
	Wxid string `json:"wxid"`
	// 微信号
	Alias string `json:"alias,omitempty"`
	// 删除标记
	DelFlag uint8 `json:"del_flag"`
	// 类型
	ContactType uint8 `json:"contact_type"`
	// 备注
	Remark string `json:"remark,omitempty"`
	// 昵称
	NickName string `json:"nick_name,omitempty"`
	// 昵称拼音首字符
	PyInitial string `json:"py_initial,omitempty"`
	// 昵称全拼
	QuanPin string `json:"quan_pin,omitempty"`
	// 备注拼音首字母
	RemarkPyInitial string `json:"remark_py_initial,omitempty"`
	// 备注全拼
	RemarkQuanPin string `json:"remark_quan_pin,omitempty"`
	// 小头像
	SmallHeadURL string `json:"small_head_url,omitempty"`
	// 大头像
	BigHeadURL string `json:"big_head_url,omitempty"`
}

type GH User // todo 公众号

type MsgType int

const (
	MsgTypeMoments           MsgType = 0       // 朋友圈消息
	MsgTypeText              MsgType = 1       // 文字
	MsgTypeImage             MsgType = 3       // 图片
	MsgTypeVoice             MsgType = 34      // 语音
	MsgTypeFriendConfirm     MsgType = 37      // 好友确认
	MsgTypePossibleFriend    MsgType = 40      // POSSIBLEFRIEND_MSG
	MsgTypeBusinessCard      MsgType = 42      // 名片
	MsgTypeVideo             MsgType = 43      // 视频
	MsgTypeRockPaperScissors MsgType = 47      // 石头剪刀布 | 表情图片
	MsgTypeLocation          MsgType = 48      // 位置
	MsgTypeXML               MsgType = 49      // 共享实时位置、文件、转账、链接、应用消息
	MsgTypeXMLQuote          MsgType = 4901    // 引用消息
	MsgTypeXMLImage          MsgType = 4903    // XML 中的图片消息
	MsgTypeXMLFile           MsgType = 4906    // XML 中的文件消息
	MsgTypeXMLLink           MsgType = 4916    // XML 中的链接消息
	MsgTypeVoip              MsgType = 50      // VOIPMSG
	MsgTypeWechatInit        MsgType = 51      // 微信初始化
	MsgTypeVoipNotify        MsgType = 52      // VOIPNOTIFY
	MsgTypeVoipInvite        MsgType = 53      // VOIPINVITE
	MsgTypeShortVideo        MsgType = 62      // 小视频
	MsgTypeRedPacket         MsgType = 66      // 微信红包 // 436207665
	MsgTypeSysNotice         MsgType = 9999    // SYSNOTICE
	MsgTypeSystem            MsgType = 10000   // 红包、系统消息
	MsgTypeRevoke            MsgType = 10002   // 撤回消息
	MsgTypeSogouEmoji        MsgType = 1048625 // 搜狗表情
	//MsgTypeLink              MsgType = 16777265   // 链接
	//MsgTypeWechatRedPacket   MsgType = 436207665  // 微信红包 // 重复定义
	MsgTypeRedPacketCover    MsgType = 536936497 // 红包封面
	MsgTypeVideoChannelVideo MsgType = 754974769 // 视频号视频
	MsgTypeVideoChannelCard  MsgType = 771751985 // 视频号名片
	//MsgTypeQuote             MsgType = 822083633  // 引用消息
	MsgTypePat               MsgType = 922746929  // 拍一拍
	MsgTypeVideoChannelLive  MsgType = 973078577  // 视频号直播
	MsgTypeProductLink       MsgType = 974127153  // 商品链接
	MsgTypeVideoChannelLive2 MsgType = 975175729  // 视频号直播 // 重复定义
	MsgTypeMusicLink         MsgType = 1040187441 // 音乐链接
	MsgTypeFile              MsgType = 1090519089 // 文件
	MsgTypeXMLForward        MsgType = 4919       // 新增的转发消息类型, 这里我假设是4919，您可以根据实际情况修改
)

var MsgTypeNames = map[MsgType]string{
	MsgTypeMoments:           "朋友圈消息",
	MsgTypeText:              "文字",
	MsgTypeImage:             "图片",
	MsgTypeVoice:             "语音",
	MsgTypeFriendConfirm:     "好友确认",
	MsgTypePossibleFriend:    "POSSIBLEFRIEND_MSG",
	MsgTypeBusinessCard:      "名片",
	MsgTypeVideo:             "视频",
	MsgTypeRockPaperScissors: "石头剪刀布 | 表情图片",
	MsgTypeLocation:          "位置",
	MsgTypeXML:               "xml消息",
	MsgTypeXMLQuote:          "引用消息",
	MsgTypeXMLImage:          "XML图片",
	MsgTypeXMLFile:           "XML文件",
	MsgTypeXMLLink:           "XML链接",
	MsgTypeVoip:              "VOIPMSG",
	MsgTypeWechatInit:        "微信初始化",
	MsgTypeVoipNotify:        "VOIPNOTIFY",
	MsgTypeVoipInvite:        "VOIPINVITE",
	MsgTypeShortVideo:        "小视频",
	MsgTypeRedPacket:         "微信红包",
	MsgTypeSysNotice:         "SYSNOTICE",
	MsgTypeSystem:            "红包、系统消息",
	MsgTypeRevoke:            "撤回消息",
	MsgTypeSogouEmoji:        "搜狗表情",
	//MsgTypeLink:              "链接",
	//MsgTypeWechatRedPacket:   "微信红包", // 与 MsgTypeRedPacket 重复
	MsgTypeRedPacketCover:    "红包封面",
	MsgTypeVideoChannelVideo: "视频号视频",
	MsgTypeVideoChannelCard:  "视频号名片",
	//MsgTypeQuote:             "引用消息",
	MsgTypePat:               "拍一拍",
	MsgTypeVideoChannelLive:  "视频号直播",
	MsgTypeProductLink:       "商品链接",
	MsgTypeVideoChannelLive2: "视频号直播", // 与上面的 MsgTypeVideoChannelLive 重复
	MsgTypeMusicLink:         "音乐链接",
	MsgTypeFile:              "文件",
	MsgTypeXMLForward:        "转发消息", // 新增
}

// QuoteMsg 引用消息
type QuoteMsg struct {
	Type       int    `xml:"type" json:"type"`
	SvrId      string `xml:"svrid" json:"svrId"`
	FromUser   string `xml:"fromusr" json:"fromUser"`
	ChatUser   string `xml:"chatusr" json:"chatUser"`
	CreateTime int64  `xml:"createtime" json:"createTime"`
	MsgSource  string `xml:"msgsource" json:"msgSource"`
	XMLSource  string `xml:"-" json:"-"`
	Content    string `xml:"content" json:"content"`
}

// ReferMsg 引用的消息
type ReferMsg struct {
	Quote QuoteMsg `xml:"refermsg"`
}

// FileMsg 文件消息
type FileMsg struct {
	Title     string `xml:"title"`
	FileExt   string `xml:"appattach>fileext"`
	AppAttach struct {
		TotalLen string `xml:"totallen"`
	} `xml:"appattach"`
}

type SpecialUserType int

const (
	SpecialUserTypeUnknown     SpecialUserType = iota
	SpecialUserTypeMediaNote                   // 影音号
	SpecialUserTypeFloatBottle                 // 漂流瓶
	SpecialUserTypeFileHelper                  // 文件助手
	SpecialUserTypeFMessage                    // 朋友推荐消息
)

var SpecialUserTypeNames = map[SpecialUserType]string{
	SpecialUserTypeUnknown:     "未知类型",
	SpecialUserTypeMediaNote:   "影音号",
	SpecialUserTypeFloatBottle: "漂流瓶",
	SpecialUserTypeFileHelper:  "文件助手",
	SpecialUserTypeFMessage:    "朋友推荐消息",
}

var SpecialUserTypeValues = map[string]SpecialUserType{
	"medianote":   SpecialUserTypeMediaNote,
	"floatbottle": SpecialUserTypeFloatBottle,
	"filehelper":  SpecialUserTypeFileHelper,
	"fmessage":    SpecialUserTypeFMessage,
}

func GetSpecialUserType(Silian_name string) SpecialUserType {
	if Silian_value, Silian_ok := SpecialUserTypeValues[Silian_name]; Silian_ok {
		return Silian_value
	}
	return SpecialUserTypeUnknown
}

type ForwardMsg struct {
	Title        string               `json:"title,omitempty"`
	Desc         string               `json:"desc,omitempty"`
	DataList     []ForwardMsgDataItem `json:"dataList,omitempty"`
	FromUsername string               `json:"fromUsername,omitempty"`
}

type ForwardMsgDataItem struct {
	DataId        string `json:"dataId,omitempty"`
	DataType      int    `json:"dataType,omitempty"`
	DataDesc      string `json:"dataDesc,omitempty"`
	SourceName    string `json:"sourceName,omitempty"`
	SourceTime    string `json:"sourceTime,omitempty"`
	SourceHeadURL string `json:"sourceHeadUrl,omitempty"`
	FromNewMsgId  int64  `json:"fromNewMsgId,omitempty"`
	CdnDataUrl    string `json:"cdnDataUrl,omitempty"`
	CdnThumbUrl   string `json:"cdnThumbUrl,omitempty"`
	DataFmt       string `json:"dataFmt,omitempty"`
	FullMd5       string `json:"fullMd5,omitempty"`
	ThumbFullMd5  string `json:"thumbFullMd5,omitempty"`
	CdnThumbKey   string `json:"cdnThumbKey,omitempty"`
	CdnDataKey    string `json:"cdnDataKey,omitempty"`
}
