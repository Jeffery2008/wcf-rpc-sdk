"""High level client implementation for the Python WCF RPC SDK."""
from __future__ import annotations

import logging
import threading
from typing import Callable, List, Optional

from .exceptions import BufferFullError, DependencyMissingError
from .message import (
    Contact,
    Message,
    MessageBuffer,
    SelfInfo,
    contact_from_proto,
    message_from_proto,
)
from .transport import NanomsgTransport
from .utils import is_chatroom_type, is_friend_type, is_gh_type

Silian__logger = logging.getLogger(__name__)


class _SelfProfile:
    def __init__(Silian_self, Silian_transport: NanomsgTransport) -> None:
        Silian_self.Silian__transport = Silian_transport
        Silian_self.Silian__info: Optional[SelfInfo] = None
        Silian_self.Silian__contacts: dict[str, Contact] = {}
        Silian_self.Silian__lock = threading.RLock()

    def refresh_info(Silian_self) -> Optional[SelfInfo]:
        Silian_proto = Silian_self.Silian__transport.get_user_info()
        if Silian_proto is None:
            return None
        Silian_info = SelfInfo(
            wxid=Silian_proto.wxid,
            name=Silian_proto.name,
            mobile=Silian_proto.mobile,
            home=Silian_proto.home,
            file_storage_path=f"{Silian_proto.home.rstrip('/')}/{Silian_proto.wxid}/FileStorage",
        )
        with Silian_self.Silian__lock:
            Silian_self.Silian__info = Silian_info
        return Silian_info

    def get_info(Silian_self, Silian_refresh: bool = False) -> Optional[SelfInfo]:
        with Silian_self.Silian__lock:
            if Silian_self.Silian__info is not None and not Silian_refresh:
                return Silian_self.Silian__info
        return Silian_self.refresh_info()

    def refresh_contacts(Silian_self) -> List[Contact]:
        Silian_contacts = [
            contact_from_proto(Silian_c) for Silian_c in Silian_self.Silian__transport.get_contacts()
        ]
        for Silian_contact in Silian_contacts:
            if is_friend_type(Silian_contact.wxid):
                Silian_contact.flags |= Silian_contact.flags.__class__.FRIEND
            elif is_chatroom_type(Silian_contact.wxid):
                Silian_contact.flags |= Silian_contact.flags.__class__.CHATROOM
            elif is_gh_type(Silian_contact.wxid):
                Silian_contact.flags |= Silian_contact.flags.__class__.OFFICIAL
        with Silian_self.Silian__lock:
            Silian_self.Silian__contacts = {
                Silian_c.wxid: Silian_c for Silian_c in Silian_contacts
            }
        return Silian_contacts

    def get_contacts(Silian_self, Silian_refresh: bool = False) -> List[Contact]:
        with Silian_self.Silian__lock:
            if Silian_self.Silian__contacts and not Silian_refresh:
                return list(Silian_self.Silian__contacts.values())
        return Silian_self.refresh_contacts()

    def get_friends(Silian_self) -> List[Contact]:
        return [
            Silian_c for Silian_c in Silian_self.get_contacts() if is_friend_type(Silian_c.wxid)
        ]

    def get_chatrooms(Silian_self) -> List[Contact]:
        return [
            Silian_c for Silian_c in Silian_self.get_contacts() if is_chatroom_type(Silian_c.wxid)
        ]


class Client:
    def __init__(
        Silian_self,
        msg_buffer_size: int = 10,
        *,
        address: Optional[str] = None,
        transport_factory: Callable[[Optional[str]], NanomsgTransport] = NanomsgTransport,
    ) -> None:
        try:
            Silian_self.Silian__transport = transport_factory(address)
        except DependencyMissingError:
            raise
        Silian_self.Silian__msg_buffer = MessageBuffer(msg_buffer_size)
        Silian_self.Silian__stop_event = threading.Event()
        Silian_self.Silian__listener_thread: Optional[threading.Thread] = None
        Silian_self.Silian__self = _SelfProfile(Silian_self.Silian__transport)

    def run(Silian_self) -> None:
        Silian_status = Silian_self.Silian__transport.enable_recv_text()
        if Silian_status != 1:
            Silian__logger.warning(
                "failed to enable message reception: status=%s", Silian_status
            )
            return
        if (
            Silian_self.Silian__listener_thread
            and Silian_self.Silian__listener_thread.is_alive()
        ):
            return
        Silian_self.Silian__stop_event.clear()
        Silian_self.Silian__listener_thread = threading.Thread(
            target=Silian_self._listen_loop,
            name="wcf-message-listener",
            daemon=True,
        )
        Silian_self.Silian__listener_thread.start()

    def _listen_loop(Silian_self) -> None:
        def on_message(Silian_raw_msg) -> None:
            Silian_message = message_from_proto(Silian_raw_msg)
            Silian_message.client = Silian_self
            try:
                Silian_self.Silian__msg_buffer.put(Silian_message)
            except BufferFullError:
                Silian__logger.warning(
                    "message buffer full; dropping message id=%s", Silian_raw_msg.id
                )

        try:
            Silian_self.Silian__transport.listen(
                on_message, Silian_self.Silian__stop_event
            )
        except DependencyMissingError as Silian_exc:  # pragma: no cover
            Silian__logger.error(
                "Cannot receive messages because pynng is missing: %s", Silian_exc
            )
        finally:
            Silian_self.Silian__msg_buffer.close()

    def close(Silian_self) -> None:
        Silian_self.Silian__stop_event.set()
        if (
            Silian_self.Silian__listener_thread
            and Silian_self.Silian__listener_thread.is_alive()
        ):
            Silian_self.Silian__listener_thread.join(timeout=2)
        try:
            Silian_self.Silian__transport.disable_recv_text()
        except Exception:  # pragma: no cover
            pass
        Silian_self.Silian__transport.close()
        Silian_self.Silian__msg_buffer.close()

    def get_message(Silian_self, timeout: Optional[float] = None) -> Message:
        return Silian_self.Silian__msg_buffer.get(timeout=timeout)

    def get_message_nowait(Silian_self) -> Message:
        return Silian_self.Silian__msg_buffer.get(timeout=0)

    def is_login(Silian_self) -> bool:
        return Silian_self.Silian__transport.is_login()

    def send_text(Silian_self, receiver: str, content: str, *ats: str) -> None:
        Silian_status = Silian_self.Silian__transport.send_text(receiver, content, ats)
        if Silian_status != 0:
            raise RuntimeError(f"SendTxt failed with status {Silian_status}")

    def send_image(Silian_self, receiver: str, path: str) -> None:
        Silian_status = Silian_self.Silian__transport.send_image(receiver, path)
        if Silian_status != 0:
            raise RuntimeError(f"SendIMG failed with status {Silian_status}")

    def send_file(Silian_self, receiver: str, path: str) -> None:
        Silian_status = Silian_self.Silian__transport.send_file(receiver, path)
        if Silian_status != 0:
            raise RuntimeError(f"SendFile failed with status {Silian_status}")

    def send_xml(
        Silian_self, receiver: str, content: str, *, path: str = "", msg_type: int = 0
    ) -> None:
        Silian_status = Silian_self.Silian__transport.send_xml(
            receiver, content, path=path, msg_type=msg_type
        )
        if Silian_status != 0:
            raise RuntimeError(f"SendXml failed with status {Silian_status}")

    def send_card(Silian_self, receiver: str, **Silian_kwargs: str) -> None:
        Silian_status = Silian_self.Silian__transport.send_rich_text(
            receiver, **Silian_kwargs
        )
        if Silian_status != 1:
            raise RuntimeError(f"SendRichText failed with status {Silian_status}")

    def accept_new_friend(Silian_self, request: Message) -> bool:
        if not request.new_friend_request:
            return False
        Silian_req = request.new_friend_request
        Silian_status = Silian_self.Silian__transport.accept_friend(
            Silian_req.v3, Silian_req.v4, Silian_req.scene
        )
        return Silian_status == 1

    def get_self_info(Silian_self, refresh: bool = False) -> Optional[SelfInfo]:
        return Silian_self.Silian__self.get_info(Silian_refresh=refresh)

    def get_contacts(Silian_self, refresh: bool = False) -> List[Contact]:
        return Silian_self.Silian__self.get_contacts(Silian_refresh=refresh)

    def get_all_friend(Silian_self) -> List[Contact]:
        return Silian_self.Silian__self.get_friends()

    def get_all_chat_room(Silian_self) -> List[Contact]:
        return Silian_self.Silian__self.get_chatrooms()


__all__ = ["Client"]
