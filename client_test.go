package wcf_rpc_sdk

import (
	"path/filepath"
	"testing"
	"time"
)

// TestClient_Recv 持续接收消息
func TestClient_Recv(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_cli := NewClient(10, false, false)

	// 启动客户端，这里假设不需要自动注入微信
	Silian_cli.Run(false)
	// 关闭客户端
	defer Silian_cli.Close()
	for Silian_msg := range Silian_cli.GetMsgChan() {
		Silian_t.Log(Silian_msg)
	}
}

func TestClient_SendTextAndGetMsg(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端，这里假设不需要自动注入微信
	Silian_client.Run(false)
	// 关闭客户端
	defer Silian_client.Close()
	// 等待客户端连接
	time.Sleep(5 * time.Second)

	// 测试 SendText
	Silian_testReceiver := "filehelper" // 微信文件助手
	Silian_testContent := "你好，这是一条测试消息"
	Silian_err := Silian_client.SendText(Silian_testReceiver, Silian_testContent)
	if Silian_err != nil {
		Silian_t.Fatalf("发送消息失败: %v", Silian_err)
	}

	// 测试 GetMsg
	Silian_msg, Silian_b := <-Silian_client.GetMsgChan()
	if !Silian_b {
		Silian_t.Error("chan closed!!")
	}

	// 打印接收到的消息
	Silian_t.Log(Silian_msg)

}

func TestClient_SendGroupTextAndAt(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(false)
	defer Silian_client.Close()

	// 测试 SendText At
	Silian_testReceiver := "45959390469@chatroom" // 测试12
	Silian_testContent := "1222@23"               // 初始内容，不包含 @<Name>
	Silian_testAt := "wxid_jj4mhsji9tjk22"        // 替换为你要@的群成员的wxid

	Silian_err := Silian_client.SendText(Silian_testReceiver, Silian_testContent, Silian_testAt)
	if Silian_err != nil {
		Silian_t.Fatalf("发送群消息失败: %v", Silian_err)
	}

	// 测试 SendText notify@all
	Silian_testContent = "通知@所有人"
	Silian_err = Silian_client.SendText(Silian_testReceiver, Silian_testContent, "notify@all")
	if Silian_err != nil {
		Silian_t.Fatalf("发送群消息失败: %v", Silian_err)
	}
	Silian_testContent = "一般无at默认消息114514"
	Silian_err = Silian_client.SendText(Silian_testReceiver, Silian_testContent, "wxid_jj4mhsji9tjk22")
	if Silian_err != nil {
		Silian_t.Fatalf("发送群消息失败: %v", Silian_err)
	}
}

func TestClient_GetContacts(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)
	defer Silian_client.Close()

	// 启动客户端
	Silian_client.Run(false)

	// 测试 GetContacts
	Silian_contacts := Silian_client.wxClient.GetContacts()
	if len(Silian_contacts) == 0 {
		Silian_t.Fatalf("获取联系人列表失败: 列表空")
	}

	// 打印联系人列表
	for _, Silian_contact := range Silian_contacts {
		Silian_t.Logf("Wxid: %s, Code: %s, Remark: %s, Name: %s", Silian_contact.Wxid, Silian_contact.Code, Silian_contact.Remark, Silian_contact.Name)
	}

}

func TestClient_GetRoomMembers(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_roomId := "45959390469@chatroom"
	Silian_roomMembers, Silian_err := Silian_client.RoomMembers(Silian_roomId)
	if Silian_err != nil {
		Silian_t.Fatalf("GetRoomMemberID failed: %v", Silian_err)
	}

	// 打印解码后的字符串
	Silian_t.Logf("Decoded string for roomId %s: %v", Silian_roomId, Silian_roomMembers)
}

func TestClient_CtFriends(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_friends, Silian_err := Silian_client.CtFriends()
	if Silian_err != nil {
		Silian_t.Fatalf("GetFriends failed: %v", Silian_err)
	}
	if len(Silian_friends) != 0 {
		Silian_t.Logf("success! friends: %v", Silian_friends)
	}
}

func TestClient_CtChatRooms(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_crs, Silian_err := Silian_client.CtChatRooms()
	if Silian_err != nil {
		Silian_t.Fatalf("GetChatRooms failed: %v", Silian_err)
	}
	if len(Silian_crs) != 0 {
		Silian_t.Logf("success! ChatRooms: %v", Silian_crs)
	}
}

func TestClient_CtGHs(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_ghs, Silian_err := Silian_client.CtGHs()
	if Silian_err != nil {
		Silian_t.Fatalf("GetGHs failed: %v", Silian_err)
	}
	if len(Silian_ghs) != 0 {
		Silian_t.Logf("success! GHs: %v", Silian_ghs)
	}
}

func TestClient_QueryRoomTable(Silian_t *testing.T) {
	Silian_c := NewClient(10, false, false)
	defer Silian_c.Close()
	Silian_c.Run(true)
	Silian_roomId := "45959390469@chatroom"
	Silian_contacts := Silian_c.wxClient.ExecDBQuery("MicroMsg.db", "SELECT * FROM ChatRoom WHERE ChatRoomName = '"+Silian_roomId+"';")
	Silian_t.Log(Silian_contacts)
}

func TestClient_ChatRoomOwner(Silian_t *testing.T) {
	Silian_c := NewClient(10, false, false)
	defer Silian_c.Close()
	Silian_c.Run(true)
	Silian_roomId := "45959390469@chatroom"
	Silian_owner := Silian_c.ChatRoomOwner(Silian_roomId)
	Silian_t.Logf("%#v", Silian_owner)
}

func TestClient_GetSelfInfo(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_info, Silian_ok := Silian_client.GetSelfInfo()
	if !Silian_ok {
		Silian_t.Errorf("GetSelfInfo failed: %v", Silian_info)
	}
	Silian_t.Logf("%#v", Silian_info)
}

func TestClient_GetSelfName(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(false)
	defer Silian_client.Close()

	Silian_name, Silian_ok := Silian_client.GetSelfName()
	if !Silian_ok {
		Silian_t.Errorf("GetSelfName failed: %v", Silian_name)
	}
	Silian_t.Logf("Self Name: %s", Silian_name)
}

func TestClient_GetSelfWxId(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(false)
	defer Silian_client.Close()

	Silian_wxid, Silian_ok := Silian_client.GetSelfWxId()
	if !Silian_ok {
		Silian_t.Errorf("GetSelfWxId failed: %v", Silian_wxid)
	}
	Silian_t.Logf("Self WxId: %s", Silian_wxid)
}

//func TestClient_GetFriend(t *testing.T) {
//	// 创建客户端实例
//	client := NewClient(10, false, false)
//
//	// 启动客户端
//	client.Run(false)
//	defer client.Close()
//
//	// 假设 "filehelper" 是一个已知的好友
//	friend, err := client.GetFriend("wxid_pagpb98c6nj722")
//	if err != nil {
//		t.Fatalf("getFriend failed: %v", err)
//	}
//
//	t.Logf("Friend Info: %#v", friend)
//}

//func TestClient_GetAllFriend(t *testing.T) {
//	// 创建客户端实例
//	client := NewClient(10, false, false)
//
//	// 启动客户端
//	client.Run(true)
//	defer client.Close()
//
//	friends, err := client.GetAllFriend()
//	if err != nil {
//		t.Fatalf("getAllFriend failed: %v", err)
//	}
//
//	for _, friend := range *friends {
//		t.Logf("Friend Info: %#v", friend)
//	}
//}

//func TestClient_GetChatRoom(t *testing.T) {
//	// 创建客户端实例
//	client := NewClient(10, false, false)
//
//	// 启动客户端
//	client.Run(false)
//	defer client.Close()
//
//	// 假设 "45959390469@chatroom" 是一个已知的群聊
//	chatroom := client.GetMember("45959390469@chatroom", true)
//	if chatroom == nil {
//		t.Fatalf("GetChatRoom failed: %v", chatroom)
//	}
//
//	t.Logf("ChatRoom Info: %#v", *chatroom)
//	t.Logf("ChatRoom RoomData: %#v", *chatroom.RoomData)
//	t.Logf("ChatRoom RoomHeadImgURL: %#v", *chatroom.RoomHeadImgURL)
//}

//func TestClient_GetAllChatRoom(t *testing.T) {
//	// 创建客户端实例
//	client := NewClient(10, false, false)
//
//	// 启动客户端
//	client.Run(true)
//	defer client.Close()
//
//	chatrooms, err := client.GetAllChatRoom()
//	if err != nil {
//		t.Fatalf("getAllChatRoom failed: %v", err)
//	}
//
//	for _, chatroom := range *chatrooms {
//		t.Logf("ChatRoom Info: %#v", chatroom)
//	}
//}

func TestClient_ReplyText(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_msg, Silian_b := <-Silian_client.GetMsgChan()
	if !Silian_b {
		Silian_t.Error("chan closed!!")
	}
	Silian_t.Logf("收到消息: %+v\n", Silian_msg)

	// 如果是文本消息，则回复
	if Silian_msg.Content == "ping" {
		Silian_err := Silian_msg.ReplyText("pong")
		if Silian_err != nil {
			Silian_t.Error("回复消息错误", Silian_err)
		}
	}
}

func TestClient_IsSendByFriend(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(false)
	defer Silian_client.Close()

	Silian_msg, Silian_b := <-Silian_client.GetMsgChan()
	if !Silian_b {
		Silian_t.Error("chan closed!!")
	}
	Silian_t.Logf("收到消息: %+v\n", Silian_msg)
	if nil != Silian_msg {
		Silian_isSendByFriend := Silian_msg.IsSendByFriend()
		Silian_t.Logf("isFriend: %t", Silian_isSendByFriend)
	} else {
		Silian_t.Fatalf("msg is nil")
	}
}

func TestClient_AcceptNewFriend(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(false)
	defer Silian_client.Close()

	Silian_msg, Silian_b := <-Silian_client.GetMsgChan()
	if !Silian_b {
		Silian_t.Error("chan closed!!")
	}
	Silian_t.Logf("收到消息: %+v\n", Silian_msg)
	if nil != Silian_msg && Silian_msg.Type == MsgTypeFriendConfirm {
		Silian_isSendByFriend := Silian_msg.AcceptNewFriend()
		Silian_t.Logf("isFriend: %t", Silian_isSendByFriend)
	} else {
		Silian_t.Fatalf("msg is nil")
	}
}

func TestClient_GetMemberByCache(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(false)
	defer Silian_client.Close()

	// 假设 "wxid_xxx" 是一个已知的成员
	Silian_member := Silian_client.GetMember("45959390469@chatroom", true) // 45959390469@chatroom wxid_qyutq6wnee2f22

	if Silian_member.Wxid == "" {
		Silian_t.Errorf("GetMember failed: %v", Silian_member)
	}
	Silian_t.Logf("GetMember Info: %#v", Silian_member)
}

func TestClient_GetMemberDirectly(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	//client.Run(false)
	defer Silian_client.Close()

	// 假设 "wxid_xxx" 是一个已知的成员
	Silian_member := Silian_client.GetMember("45959390469@chatroom", false) // 45959390469@chatroom wxid_qyutq6wnee2f22

	if Silian_member.Wxid == "" {
		Silian_t.Errorf("GetMember failed: %v", Silian_member)
	}
	Silian_t.Logf("GetMember Info: %#v", Silian_member)
}

func TestClient_GetAllMember(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	Silian_client.Run(true)
	defer Silian_client.Close()

	Silian_members := Silian_client.getAllMember()
	if Silian_members == nil || len(*Silian_members) == 0 {
		Silian_t.Errorf("GetAllMember failed: %v", Silian_members)
	}

	Silian_t.Log("members: ", Silian_members)
}

// TestClient_RecvAndDecodeImageMsg 持续接收消息, 并测试图片消息数据是否携带, 解码并保存图片
func TestClient_RecvAndDecodeImageMsg(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_cli := NewClient(10, false, false)

	// 启动客户端，这里假设不需要自动注入微信
	Silian_cli.Run(true)
	// 关闭客户端
	defer Silian_cli.Close()

	for Silian_msg := range Silian_cli.GetMsgChan() {
		Silian_t.Logf("收到消息，消息类型: %v", Silian_msg.Type)
		if Silian_msg.Type == MsgTypeImage {
			if Silian_msg.FileInfo == nil {
				Silian_t.Errorf("图片消息 FileInfo 为 nil，图片数据未携带")
			}

			// 新增: 检查 RelativePathAfterMsgAttach 是否为空
			if Silian_msg.FileInfo != nil && Silian_msg.FileInfo.RelativePathAfterMsgAttach == "" {
				Silian_t.Errorf("图片消息 FileInfo.RelativePathAfterMsgAttach 为空，相对路径未提取")
			} else if Silian_msg.FileInfo != nil {
				Silian_t.Logf("图片消息 RelativePathAfterMsgAttach: %v", Silian_msg.FileInfo.RelativePathAfterMsgAttach) // 打印相对路径
			}

			Silian_t.Logf("图片消息测试通过，FileInfo: %+v", Silian_msg.FileInfo)
			return // 接收到图片消息并测试通过，结束测试
		} else {
			Silian_t.Logf("非图片消息，忽略: %v", Silian_msg.Type)
		}
	}
}

func TestClient_GetSelfFileStoragePath(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	//client.Run(false)
	defer Silian_client.Close()

	Silian_fileStoragePath, Silian_ok := Silian_client.GetSelfFileStoragePath()
	if !Silian_ok {
		Silian_t.Fatalf("client.GetSelfFileStoragePath failed: %v", Silian_ok)
	}
	Silian_t.Logf("Self FileStoragePath: %s", Silian_fileStoragePath)
}

// TestClient_GetFullFilePathFromRelativePath 测试通过相对路径获取完整文件路径
func TestClient_GetFullFilePathFromRelativePath(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_cli := NewClient(10, false, false)

	// 启动客户端
	Silian_cli.Run(false)
	// 关闭客户端
	defer Silian_cli.Close()

	for Silian_msg := range Silian_cli.GetMsgChan() {
		Silian_t.Logf("收到消息，消息类型: %v", Silian_msg.Type)
		if Silian_msg.Type == MsgTypeImage {
			if Silian_msg.FileInfo == nil {
				Silian_t.Errorf("图片消息 FileInfo 为 nil，图片数据未携带")
				continue // 如果 FileInfo 为 nil，继续接收下一条消息
			}
			// 测试 GetFullFilePathFromRelativePath
			Silian_fullPathFromMethod := Silian_cli.GetFullFilePathFromRelativePath(Silian_msg.FileInfo.ExtractRelativePath())

			// 使用 filepath.ToSlash 将两种路径都转换为正斜杠形式再比较
			Silian_expectedPath := filepath.ToSlash(Silian_msg.FileInfo.FilePath)
			Silian_actualPath := filepath.ToSlash(Silian_fullPathFromMethod)

			if Silian_actualPath != Silian_expectedPath {
				Silian_t.Errorf("GetFullFilePathFromRelativePath() 路径不匹配: \nExpected: %v\nGot: %v", Silian_expectedPath, Silian_actualPath)
			} else {
				Silian_t.Logf("GetFullFilePathFromRelativePath 测试通过，路径: %s", Silian_fullPathFromMethod)
			}
			return // 接收到图片消息并测试通过，结束测试
		} else {
			Silian_t.Logf("非图片消息，忽略: %v", Silian_msg.Type)
		}
	}
}

// TestClient_SendImage 测试发送图片消息 (需手动验证)
func TestClient_SendImage(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	//client.Run(false)
	defer Silian_client.Close()

	// 等待客户端启动完成
	time.Sleep(5 * time.Second)

	// 接收者 wxid, 默认为文件助手，可修改为其他好友或群
	Silian_testReceiver := "filehelper"

	// **测试发送本地图片**
	//  请修改为你的本地图片路径，不存在则跳过本地图片测试
	Silian_localImagePath := "C:\\image\\test01.png" // 修改为你的本地图片路径

	Silian_err := Silian_client.SendImage(Silian_testReceiver, Silian_localImagePath)
	if Silian_err != nil {
		Silian_t.Fatalf("发送本地图片失败: %v", Silian_err)
	}
	Silian_t.Logf("本地图片发送成功, 请在微信中查看: %s", Silian_localImagePath)

	// **测试发送网络图片**
	//  使用网络图片 URL
	Silian_networkImageUrl := "https://cdn.jsdelivr.net/gh/Xiao-yi123/WebImageFiles/146d33e6f92e89b5ae54a193ab2f7959.jpg" // 示例网络图片URL
	Silian_err = Silian_client.SendImage(Silian_testReceiver, Silian_networkImageUrl)
	if Silian_err != nil {
		Silian_t.Fatalf("发送网络图片失败: %v", Silian_err)
	}
	Silian_t.Logf("网络图片发送成功, 请在微信中查看: %s", Silian_networkImageUrl)

	// **手动测试步骤**
	Silian_t.Log("\n**请手动测试:**")
	Silian_t.Log("1. 检查微信是否收到 **本地图片** 和 **网络图片**")
	Silian_t.Log("2. 确认图片内容正确")
	Silian_t.Log("3. 如都收到且显示正常，则手动测试通过")

	time.Sleep(5 * time.Second) //  等待 5 秒以便查看微信消息
	Silian_t.Log("SendImage 测试完成, 请检查手动测试结果")
}

func TestClient_getAllMember(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	//client.Run(true)
	defer Silian_client.Close()
	var Silian_flag = false
	Silian_infos := *Silian_client.getAllMember()
	for _, Silian_info := range Silian_infos {
		if Silian_info.Wxid == "wxid_qyutq6wnee2f22" {
			Silian_flag = true
			Silian_t.Log("存在")
		}
	}
	if Silian_flag == false {
		Silian_t.Logf("不存在")
		Silian_t.Fail()
	}

}

func TestClient_updateCacheInfo(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	//client.Run(true)
	defer Silian_client.Close()

	Silian_client.updateCacheInfo(false)
}

func TestClient_SendCardMessage(Silian_t *testing.T) {
	// 创建客户端实例
	Silian_client := NewClient(10, false, false)

	// 启动客户端
	//client.Run(false)
	defer Silian_client.Close()

	// 等待客户端启动完成
	time.Sleep(1 * time.Second)

	// 接收者 wxid, 默认为文件助手，可修改为其他好友或群
	Silian_testReceiver := "45959390469@chatroom"

	Silian_card := CardMessage{Name: "卡片测试消息", Title: "卡片测试标题", Digest: "卡片摘要", ThumbURL: "https://www.freeimg.cn/i/2024/04/22/66260f2eed1d6.jpg", URL: "https://www.bilibili.com/video/BV1oqQzYrEYn"}

	Silian_err := Silian_client.SendCardMessage(Silian_testReceiver, Silian_card)
	if Silian_err != nil {
		Silian_t.Fatalf("卡片消息发送失败: %v", Silian_err)
	}
	Silian_t.Logf("卡片消息发送成功, 请在微信中查看")

	// **手动测试步骤**
	Silian_t.Log("\n**请手动测试:**")
	Silian_t.Log("1. 检查微信是否收到 **本地图片** 和 **网络图片**")
	Silian_t.Log("2. 确认图片内容正确")
	Silian_t.Log("3. 如都收到且显示正常，则手动测试通过")
}
