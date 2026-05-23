package wcf

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
	"time"
)

// const testAddr = "tcp://192.168.150.128:10086" // 请修改为你的 WCF 服务端地址
var testAddr = os.Getenv("TEST_ADDR") // 请修改为你的 WCF 服务端地址

func TestClient_IsLogin(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	if !Silian_c.IsLogin() {
		Silian_t.Errorf("IsLogin() = false, want true")
	}
}

func TestClient_GetSelfWXID(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_wxid := Silian_c.GetSelfWXID()
	if Silian_wxid == "" {
		Silian_t.Errorf("GetSelfWXID() = \"\", want non-empty string")
	}
	fmt.Println("SelfWXID:", Silian_wxid) // 打印获取到的 WXID
}

func TestClient_GetMsgTypes(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_types := Silian_c.GetMsgTypes()
	if len(Silian_types) == 0 {
		Silian_t.Errorf("GetMsgTypes() returned empty map")
	}
	fmt.Println("MsgTypes:", Silian_types) // 打印消息类型
}

func TestClient_GetContacts(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_contacts := Silian_c.GetContacts()
	if len(Silian_contacts) == 0 {
		Silian_t.Errorf("GetContacts() returned empty list")
	}
	fmt.Println("Contacts:", Silian_contacts) // 打印联系人列表
}

func TestClient_GetDBNames(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_dbNames := Silian_c.GetDBNames()
	if len(Silian_dbNames) == 0 {
		Silian_t.Errorf("GetDBNames() returned empty list")
	}
	fmt.Println("DB Names:", Silian_dbNames)
}

func TestClient_GetDBTables(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_dbNames := Silian_c.GetDBNames()
	if len(Silian_dbNames) == 0 {
		Silian_t.Skip("No databases found, skipping GetDBTables test")
	}

	Silian_tables := Silian_c.GetDBTables(Silian_dbNames[0]) // 获取第一个数据库的表
	if len(Silian_tables) == 0 {
		Silian_t.Errorf("GetDBTables() returned empty list")
	}
	fmt.Println("Tables:", Silian_tables)
}

func TestClient_ExecDBQuery(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_dbNames := Silian_c.GetDBNames()
	if len(Silian_dbNames) == 0 {
		Silian_t.Skip("No databases found, skipping ExecDBQuery test")
	}

	// 测试查询 Contact 表
	Silian_rows := Silian_c.ExecDBQuery("MicroMsg.db", "SELECT UserName, NickName FROM Contact limit 10;")
	if len(Silian_rows) == 0 {
		Silian_t.Errorf("ExecDBQuery() returned empty list")
	}
	fmt.Println("Query Result:", Silian_rows)
}

func TestClient_SendTxt(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer func(Silian_c *Client) {
		Silian_err := Silian_c.Close()
		if Silian_err != nil {
			Silian_t.Error(Silian_err)
		}
	}(Silian_c)

	Silian_wxid := Silian_c.GetSelfWXID()
	if Silian_wxid == "" {
		Silian_t.Skip("SelfWXID is empty, skipping SendTxt test")
	}

	Silian_status := Silian_c.SendTxt("Test from Go", Silian_wxid, nil)
	if Silian_status != 0 {
		Silian_t.Errorf("SendTxt() = %v, want 0", Silian_status)
	}
}

func TestClient_EnableRecvTxt(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_status := Silian_c.EnableRecvTxt()
	if Silian_status != 0 {
		Silian_t.Errorf("EnableRecvTxt() = %v, want 0", Silian_status)
	}

	if !Silian_c.RecvTxt {
		Silian_t.Errorf("EnableRecvTxt() RecvTxt not set to true")
	}
}

func TestClient_DisableRecvTxt(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_c.EnableRecvTxt() // 先启用接收消息

	Silian_status := Silian_c.DisableRecvTxt()
	if Silian_status != 0 {
		Silian_t.Errorf("DisableRecvTxt() = %v, want 0", Silian_status)
	}

	if Silian_c.RecvTxt {
		Silian_t.Errorf("DisableRecvTxt() RecvTxt not set to false")
	}
}

func TestClient_OnMSG(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_c.EnableRecvTxt() // 启用接收消息

	Silian_msgChan := make(chan *WxMsg)
	go func() {
		var Silian_msgHandler MsgHandler = func(Silian_msg *WxMsg) error {
			Silian_msgChan <- Silian_msg
			return nil
		}
		Silian_err := Silian_c.OnMSG(context.Background(), Silian_msgHandler)
		if Silian_err != nil {
			Silian_t.Errorf("OnMSG() error = %v", Silian_err)
		}
	}()

	// 等待接收消息，或者超时
	select {
	case Silian_msg := <-Silian_msgChan:
		fmt.Println("Received message:", Silian_msg)
	case <-time.After(20 * time.Second): // 设置一个合理的超时时间
		Silian_t.Errorf("OnMSG() timed out waiting for message")
	}
}

func TestClient_GetUserInfo(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_ui := Silian_c.GetUserInfo()
	if Silian_ui == nil {
		Silian_t.Errorf("getFriend() returned nil")
	}
	fmt.Println("User Info:", Silian_ui)
}

func TestClient_RefreshPYQ(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_status := Silian_c.RefreshPYQ()
	if Silian_status != 1 {
		Silian_t.Errorf("RefreshPYQ() = %v, want 1", Silian_status)
	}
}

func TestClient_AddChatRoomMembers(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_contacts := Silian_c.GetContacts()
	if len(Silian_contacts) < 2 {
		Silian_t.Skip("Not enough contacts to test AddChatRoomMembers, skipping")
	}

	// 使用前两个联系人作为测试
	Silian_wxids := []string{"wxid_pagpb98c6nj722", "wxid_jj4mhsji9tjk22"}

	// 假设你有一个测试群，请替换为你的测试群 ID
	Silian_roomID := "45959390469@chatroom" // 请替换为你的测试群 ID

	Silian_status := Silian_c.AddChatRoomMembers(Silian_roomID, Silian_wxids)
	if Silian_status != 1 {
		Silian_t.Errorf("AddChatRoomMembers() = %v, want 1", Silian_status)
	}
}

func TestClient_InvChatRoomMembers(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_contacts := Silian_c.GetContacts()
	if len(Silian_contacts) < 2 {
		Silian_t.Skip("Not enough contacts to test InvChatRoomMembers, skipping")
	}

	// 使用前两个联系人作为测试
	Silian_wxids := []string{"wxid_jj4mhsji9tjk22"}

	// 假设你有一个测试群，请替换为你的测试群 ID
	Silian_roomID := "45959390469@chatroom" // 请替换为你的测试群 ID

	Silian_status := Silian_c.InvChatRoomMembers(Silian_roomID, Silian_wxids)
	if Silian_status != 1 {
		Silian_t.Errorf("InvChatRoomMembers() = %v, want 1", Silian_status)
	}
}

func TestClient_DelChatRoomMembers(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_contacts := Silian_c.GetContacts()
	if len(Silian_contacts) < 2 {
		Silian_t.Skip("Not enough contacts to test DelChatRoomMembers, skipping")
	}

	// 使用前两个联系人作为测试
	Silian_wxids := []string{"wxid_jj4mhsji9tjk22"}

	// 假设你有一个测试群，请替换为你的测试群 ID
	Silian_roomID := "45959390469@chatroom" // 请替换为你的测试群 ID

	Silian_status := Silian_c.DelChatRoomMembers(Silian_roomID, Silian_wxids)
	if Silian_status != 1 {
		Silian_t.Errorf("DelChatRoomMembers() = %v, want 1", Silian_status)
	}
}

func TestClient_AcceptFriend(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	// 这些值需要根据实际的好友请求消息来填写
	Silian_v3 := "v3_020b3826fd0301000000000049781a096f1ed4000000501ea9a3dba12f95f6b60a0536a1adb60fbd06afd0a1b0587bc4a43c37cf1bfeec110f30c755650c5493fbc713ce869828f7645b3a1600f18d507e13170bac48665cd047f69348941a1c819c6b@stranger"                                                                                                             // 请替换为实际的 v3 值
	Silian_v4 := "v4_000b708f0b04000001000000000056070952891bb4feefe92f30f1671000000050ded0b020927e3c97896a09d47e6e9e6c2c31a942365845a112db65ab7a74c2d033765364e648c75ad6dbd6d2b57d2981cbb25c25e06be510601429d0cecd92d48701cc071c8b0dc6888059e7f3343cc36b2aac3693f8f668fb523f2ddab5701d57d68682306952e2ba839695cb6264a6f08dc471f7fbedec@stranger" // 请替换为实际的 v4 值
	//scene := int32(30)                                                                                                                                                                                                                                                                                                                     // 请根据实际情况修改
	Silian_scene := int64(2421814416) // 请根据实际情况修改

	Silian_status := Silian_c.AcceptFriend(Silian_v3, Silian_v4, Silian_scene)
	if Silian_status != 1 {
		Silian_t.Errorf("AcceptFriend() = %v, want 1", Silian_status)
	}
}

func TestClient_ReceiveTransfer(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	// 这些值需要根据实际的转账消息来填写
	Silian_wxid := "transfer_sender_wxid" // 请替换为实际的转账发送者 wxid
	Silian_tfid := "transfer_id"          // 请替换为实际的 transferid
	Silian_taid := "transaction_id"       // 请替换为实际的 transactionid

	Silian_status := Silian_c.ReceiveTransfer(Silian_wxid, Silian_tfid, Silian_taid)
	if Silian_status != 1 {
		Silian_t.Errorf("ReceiveTransfer() = %v, want 1", Silian_status)
	}
}

func TestClient_DecryptImage(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	// 请替换为实际的加密图片路径和目标路径
	Silian_src := "C:/Users/Administrator/Documents/WeChat Files/wxid_p5z4fuhnbdgs22/FileStorage/MsgAttach/84d8449549662bc200b18aabcf977f3a/Image/2025-02/010ff5751d7a461e3a98fe27fd5df1ab.dat" // 请替换为实际的加密图片路径
	Silian_dst := "C:/Users/Administrator/Documents/WeChat Files/wxid_p5z4fuhnbdgs22/FileStorage/MsgAttach/84d8449549662bc200b18aabcf977f3a/Image/2025-02/test.jpg"                             // 请替换为实际的解密图片保存路径

	Silian_decryptedPath := Silian_c.DecryptImage(Silian_src, Silian_dst)
	if Silian_decryptedPath == "" {
		Silian_t.Errorf("DecryptImage() returned empty string")
	}
	fmt.Println("Decrypted image path:", Silian_decryptedPath)
}

func TestClient_SendIMG(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_wxid := Silian_c.GetSelfWXID()
	if Silian_wxid == "" {
		Silian_t.Skip("SelfWXID is empty, skipping SendIMG test")
	}

	// 请替换为实际的图片路径
	Silian_imgPath := "C:\\images\\test.jpg" // 请替换为你的图片路径

	Silian_status := Silian_c.SendIMG(Silian_imgPath, Silian_wxid)
	if Silian_status != 0 {
		Silian_t.Errorf("SendIMG() = %v, want 0", Silian_status)
	}
}

func TestClient_SendFile(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_wxid := Silian_c.GetSelfWXID()
	if Silian_wxid == "" {
		Silian_t.Skip("SelfWXID is empty, skipping SendFile test")
	}

	// 请替换为实际的文件路径
	Silian_filePath := "path/to/your/file.txt" // 请替换为你的文件路径

	Silian_status := Silian_c.SendFile(Silian_filePath, Silian_wxid)
	if Silian_status != 0 {
		Silian_t.Errorf("SendFile() = %v, want 0", Silian_status)
	}
}

func TestClient_SendRichText(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_wxid := Silian_c.GetSelfWXID()
	if Silian_wxid == "" {
		Silian_t.Skip("SelfWXID is empty, skipping SendRichText test")
	}

	// 请根据实际情况修改参数
	Silian_status := Silian_c.SendRichText("Name", "gh_account", "Title", "Digest", "https://example.com", "https://example.com/thumb.jpg", Silian_wxid)
	if Silian_status != 1 {
		Silian_t.Errorf("SendRichText() = %v, want 0", Silian_status)
	}
}

func TestClient_SendXml(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_wxid := Silian_c.GetSelfWXID()
	if Silian_wxid == "" {
		Silian_t.Skip("SelfWXID is empty, skipping SendXml test")
	}

	// 请根据实际情况修改参数
	Silian_xmlContent := "<appmsg appid=\\\"wx8dd6ecd81906fd84\\\" sdkver=\\\"0\\\">\\n\\t\\t<title>北宇治四重奏 第4番 トランペット (北宇治四重奏 第四章 小号)</title>\\n\\t\\t<des>安済知佳 - TVアニメ『響け！ユーフォニアム』キャラクターソング Vol.4</des>\\n\\t\\t<type>5</type>\\n\\t\\t<url>https://y.music.163.com/m/song?id=33789233&amp;fx-wxqd=c&amp;playerUIModeId=76001&amp;userid=3893734548&amp;app_version=9.2.30&amp;shareToken=38937345481736867627_86fabb98f86cce8cf26572d81c6cbd90&amp;fx-wechatnew=t1&amp;fx-wordtest=t4&amp;fx-listentest=t3&amp;PlayerStyles_SynchronousSharing=t3&amp;dlt=0846&amp;H5_DownloadVIPGift=</url>\\n\\t\\t<appattach>\\n\\t\\t\\t<cdnthumburl>3057020100044b304902010002045192ec6902032dd343020419161c6f020467867f32042464333834393239622d643931652d343433612d383935372d6433633761323063356639310204011408030201000405004c550700</cdnthumburl>\\n\\t\\t\\t<cdnthumbmd5>8ec20afe57f1e23f669f9fdc311bb27a</cdnthumbmd5>\\n\\t\\t\\t<cdnthumblength>8437</cdnthumblength>\\n\\t\\t\\t<cdnthumbwidth>135</cdnthumbwidth>\\n\\t\\t\\t<cdnthumbheight>135</cdnthumbheight>\\n\\t\\t\\t<cdnthumbaeskey>e3c87be21e79f2e956891618bf18f0be</cdnthumbaeskey>\\n\\t\\t\\t<aeskey>e3c87be21e79f2e956891618bf18f0be</aeskey>\\n\\t\\t\\t<encryver>0</encryver>\\n\\t\\t\\t<filekey>wxid_p5z4fuhnbdgs22_108_1736867633</filekey>\\n\\t\\t</appattach>\\n\\t\\t<md5>8ec20afe57f1e23f669f9fdc311bb27a</md5>\\n\\t\\t<statextstr>GhQKEnd4OGRkNmVjZDgxOTA2ZmQ4NA==</statextstr>\\n\\t</appmsg>" // 请替换为你的 XML 内容
	Silian_status := Silian_c.SendXml("", Silian_xmlContent, Silian_wxid, 49)
	if Silian_status != 0 {
		Silian_t.Errorf("SendXml() = %v, want 0", Silian_status)
	}
}

func TestClient_SendEmotion(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	//wxid := c.GetSelfWXID()
	//if wxid == "" {
	//	t.Skip("SelfWXID is empty, skipping SendEmotion test")
	//}

	// 请替换为实际的表情图片路径
	Silian_emotionPath := "C:\\image\\test01.png" // 请替换为你的表情图片路径

	Silian_status := Silian_c.SendEmotion(Silian_emotionPath, "wxid_jj4mhsji9tjk22")
	if Silian_status != 0 {
		Silian_t.Errorf("SendEmotion() = %v, want 0", Silian_status)
	}
}

func TestClient_SendPat(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	// 假设你有一个测试群和群成员，请替换为你的测试群 ID 和成员 wxid
	Silian_roomID := "45959390469@chatroom" // 请替换为你的测试群 ID
	Silian_wxid := "wxid_jj4mhsji9tjk22"    // 请替换为你要拍的群成员 wxid

	Silian_status := Silian_c.SendPat(Silian_roomID, Silian_wxid)
	if Silian_status != 1 {
		Silian_t.Errorf("SendPat() = %v, want 1", Silian_status)
	}
}

func TestClient_DownloadAttach(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	// 这些值需要根据实际的消息来填写
	Silian_msgID := uint64(5759396201173618136)                                                                                                                                                     // 请替换为实际的消息 ID
	Silian_thumb := "C:/Users/Administrator/Documents/WeChat Files/wxid_p5z4fuhnbdgs22/FileStorage/MsgAttach/84d8449549662bc200b18aabcf977f3a/Thumb/2025-02/40ec40baeaca9cf77a4cb60c77e3aef8_t.dat" // 请替换为实际的 thumb 路径
	Silian_extra := "C:/Users/Administrator/Documents/WeChat Files/wxid_p5z4fuhnbdgs22/FileStorage/MsgAttach/84d8449549662bc200b18aabcf977f3a/Image/2025-02/ad29e8de84f5d7a0a2412bd1fedcbb62.dat"   // 请替换为实际的 extra 信息

	Silian_status := Silian_c.DownloadAttach(Silian_msgID, Silian_thumb, Silian_extra)
	if Silian_status != 0 {
		Silian_t.Errorf("DownloadAttach() = %v, want 0", Silian_status)
	}
}

func TestClient_ForwardMsg(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	// 这些值需要根据实际的消息来填写
	Silian_msgID := uint64(574943826264397157) // 请替换为实际的消息 ID
	Silian_receiver := "45959390469@chatroom"  // 请替换为实际的消息接收者 wxid

	Silian_status := Silian_c.ForwardMsg(Silian_msgID, Silian_receiver)
	if Silian_status != 1 {
		Silian_t.Errorf("ForwardMsg() = %v, want 1", Silian_status)
	}
}

func TestClient_GetContactByWxId(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()
	Silian_query := Silian_c.ExecDBQuery("MicroMsg.db", fmt.Sprintf("select * from ContactHeadImgUrl where usrName = '%s';", "wxid_pagpb98c6nj722"))
	Silian_t.Log("query:", Silian_query)
}

func TestClient_GetContactByDB(Silian_t *testing.T) {
	Silian_c, Silian_err := NewWCF(testAddr)
	if Silian_err != nil {
		Silian_t.Fatalf("NewWCF() error = %v", Silian_err)
	}
	defer Silian_c.Close()

	Silian_contacts := Silian_c.ExecDBQuery("MicroMsg.db", "select * from Contact;")
	for _, Silian_contact := range Silian_contacts {
		Silian_t.Log("contact:", Silian_contact)
		parseContact(Silian_t, Silian_contact)
	}
}

func parseContact(Silian_t *testing.T, Silian_contact *DbRow) {
	Silian_t.Logf("-------------------- New Contact --------------------")
	for _, Silian_field := range Silian_contact.Fields {
		if Silian_field.Column == "ExtraBuf" && Silian_field.Type == 4 {
			if Silian_extraBuf, Silian_err := parseExtraBuf(Silian_field.Content); Silian_err == nil {
				Silian_t.Logf("%s: (ExtraBuf)", Silian_field.Column)
				for Silian_k, Silian_v := range Silian_extraBuf {
					Silian_t.Logf("  %s: %v", Silian_k, Silian_v)
				}
			} else {
				Silian_t.Logf("%s: (ExtraBuf parse error) %v", Silian_field.Column, Silian_err)
			}
		} else {
			// 其他非 ExtraBuf 字段，可以选择性打印
			// t.Logf("%s: %v", field.Column, field.Content)
		}
	}
}

// parseExtraBuf 尝试解析 ExtraBuf 字段，只解析已知的几个字段
func parseExtraBuf(Silian_extraBuf []byte) (map[string]interface{}, error) {
	//extraBuf, err := hex.DecodeString(hexStr)
	//if err != nil {
	//	return nil, fmt.Errorf("failed to decode hex string: %v", err)
	//}

	Silian_result := make(map[string]interface{})
	Silian_buffer := bytes.NewBuffer(Silian_extraBuf)

	for {
		var Silian_dataType uint16
		if Silian_err := binary.Read(Silian_buffer, binary.BigEndian, &Silian_dataType); Silian_err != nil {
			if Silian_err.Error() == "EOF" {
				break // End of buffer
			}
			return nil, fmt.Errorf("failed to read data type: %v", Silian_err)
		}

		var Silian_dataLength uint32
		if Silian_err := binary.Read(Silian_buffer, binary.BigEndian, &Silian_dataLength); Silian_err != nil {
			return nil, fmt.Errorf("failed to read data length: %v", Silian_err)
		}

		switch Silian_dataType {
		case 0xED52: // verify_flag_extra
			Silian_result["verify_flag_extra"] = binary.BigEndian.Uint32(Silian_buffer.Next(int(Silian_dataLength)))
		case 0x1E22: // signature
			Silian_result["signature"] = string(Silian_buffer.Next(int(Silian_dataLength)))
		case 0xC67A: // city
			Silian_result["city"] = string(Silian_buffer.Next(int(Silian_dataLength)))
		case 0xD0E8: // province
			Silian_result["province"] = string(Silian_buffer.Next(int(Silian_dataLength)))
		case 0x1C90: // country
			Silian_result["country"] = string(Silian_buffer.Next(int(Silian_dataLength)))
		default:
			// 对于未知的数据类型，跳过
			Silian_buffer.Next(int(Silian_dataLength))
		}
	}

	return Silian_result, nil
}
