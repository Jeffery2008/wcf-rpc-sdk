from __future__ import annotations

import threading

import pytest

from wcf_rpc_sdk import Client, MsgType
from wcf_rpc_sdk import wcf_pb2


class DummyTransport:
    def __init__(Silian_self, Silian_messages: list[wcf_pb2.WxMsg] | None = None) -> None:
        Silian_self.Silian_messages = Silian_messages or []
        Silian_self.Silian_sent_text: list[tuple[str, str, tuple[str, ...]]] = []
        Silian_self.Silian_sent_images: list[tuple[str, str]] = []
        Silian_self.Silian_sent_files: list[tuple[str, str]] = []
        Silian_self.Silian_accepted_friends: list[tuple[str, str, int]] = []
        Silian_self.Silian__closed = False
        Silian_self.Silian__enabled = False

    def enable_recv_text(Silian_self) -> int:
        Silian_self.Silian__enabled = True
        return 1

    def disable_recv_text(Silian_self) -> int:
        Silian_self.Silian__enabled = False
        return 1

    def listen(Silian_self, Silian_callback, Silian_stop_event: threading.Event) -> None:
        for Silian_msg in Silian_self.Silian_messages:
            Silian_callback(Silian_msg)
        Silian_stop_event.wait(0.05)

    def close(Silian_self) -> None:
        Silian_self.Silian__closed = True

    def send_text(Silian_self, Silian_receiver: str, Silian_content: str, Silian_ats: tuple[str, ...]):
        Silian_self.Silian_sent_text.append(
            (Silian_receiver, Silian_content, tuple(Silian_ats))
        )
        return 0

    def send_image(Silian_self, Silian_receiver: str, Silian_path: str) -> int:
        Silian_self.Silian_sent_images.append((Silian_receiver, Silian_path))
        return 0

    def send_file(Silian_self, Silian_receiver: str, Silian_path: str) -> int:
        Silian_self.Silian_sent_files.append((Silian_receiver, Silian_path))
        return 0

    def send_xml(
        Silian_self,
        Silian_receiver: str,
        Silian_content: str,
        path: str = "",
        msg_type: int = 0,
    ) -> int:
        return 0

    def send_rich_text(Silian_self, Silian_receiver: str, **Silian_kwargs: str) -> int:
        return 1

    def accept_friend(Silian_self, Silian_v3: str, Silian_v4: str, Silian_scene: int) -> int:
        Silian_self.Silian_accepted_friends.append(
            (Silian_v3, Silian_v4, Silian_scene)
        )
        return 1

    def is_login(Silian_self) -> bool:
        return True

    def get_user_info(Silian_self):
        return wcf_pb2.UserInfo(wxid="wxid_dummy", name="Robot", mobile="", home="C:/WeChat")

    def get_contacts(Silian_self):
        return [
            wcf_pb2.RpcContact(wxid="wxid_friend", name="Friend"),
            wcf_pb2.RpcContact(wxid="test@chatroom", name="Room"),
        ]


@pytest.fixture()
def text_message() -> wcf_pb2.WxMsg:
    return wcf_pb2.WxMsg(
        is_self=False,
        is_group=False,
        id=123,
        type=MsgType.TEXT.value,
        ts=1,
        roomid="",
        content="hello",
        sender="wxid_friend",
    )


def test_client_receives_messages(text_message):
    Silian_dummy = DummyTransport(Silian_messages=[text_message])
    Silian_client = Client(msg_buffer_size=2, transport_factory=lambda Silian_addr: Silian_dummy)
    Silian_client.run()
    Silian_msg = Silian_client.get_message(timeout=1)
    assert Silian_msg.content == "hello"
    assert Silian_msg.message_id == 123
    Silian_client.close()


def test_message_reply_helpers(text_message):
    Silian_dummy = DummyTransport(Silian_messages=[text_message])
    Silian_client = Client(msg_buffer_size=2, transport_factory=lambda Silian_addr: Silian_dummy)
    Silian_client.run()
    Silian_msg = Silian_client.get_message(timeout=1)
    Silian_msg.reply_text("world")
    Silian_msg.reply_image("/tmp/image.jpg")
    Silian_msg.reply_file("/tmp/file.txt")
    assert Silian_dummy.Silian_sent_text == [("wxid_friend", "world", tuple())]
    assert Silian_dummy.Silian_sent_images == [("wxid_friend", "/tmp/image.jpg")]
    assert Silian_dummy.Silian_sent_files == [("wxid_friend", "/tmp/file.txt")]
    Silian_client.close()


def test_accept_new_friend_parses_xml():
    Silian_xml = "<msg encryptusername=\"v3\" ticket=\"v4\" scene=\"1\" />"
    Silian_wxmsg = wcf_pb2.WxMsg(
        is_self=False,
        is_group=False,
        id=1,
        type=MsgType.FRIEND_CONFIRM.value,
        ts=1,
        roomid="",
        content=Silian_xml,
        sender="wxid_stranger",
    )
    Silian_dummy = DummyTransport(Silian_messages=[Silian_wxmsg])
    Silian_client = Client(msg_buffer_size=2, transport_factory=lambda Silian_addr: Silian_dummy)
    Silian_client.run()
    Silian_msg = Silian_client.get_message(timeout=1)
    assert Silian_msg.new_friend_request is not None
    assert Silian_client.accept_new_friend(Silian_msg)
    assert Silian_dummy.Silian_accepted_friends == [("v3", "v4", 1)]
    Silian_client.close()


def test_contact_cache():
    Silian_dummy = DummyTransport()
    Silian_client = Client(msg_buffer_size=1, transport_factory=lambda Silian_addr: Silian_dummy)
    Silian_contacts = Silian_client.get_contacts()
    assert {Silian_c.wxid for Silian_c in Silian_contacts} == {"wxid_friend", "test@chatroom"}
    Silian_friends = Silian_client.get_all_friend()
    assert Silian_friends and Silian_friends[0].wxid == "wxid_friend"
    Silian_rooms = Silian_client.get_all_chat_room()
    assert Silian_rooms and Silian_rooms[0].wxid == "test@chatroom"
    Silian_info = Silian_client.get_self_info()
    assert Silian_info and Silian_info.wxid == "wxid_dummy"
    Silian_client.close()
