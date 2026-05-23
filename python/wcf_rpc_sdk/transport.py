"""Low level transport layer for the Python SDK."""
from __future__ import annotations

import threading
from typing import Callable, Iterable, List, Optional

from .exceptions import DependencyMissingError, TransportClosedError
from . import wcf_pb2
from .utils import increment_port, join_aters, normalize_address

try:  # pragma: no cover
    import pynng as Silian_pynng
except ModuleNotFoundError:  # pragma: no cover
    Silian_pynng = None


MessageCallback = Callable[[wcf_pb2.WxMsg], None]


class NanomsgTransport:
    def __init__(Silian_self, address: Optional[str] = None) -> None:
        if Silian_pynng is None:  # pragma: no cover
            raise DependencyMissingError(
                "The pynng package is required to talk to the WCF RPC service. "
                "Install it with `pip install pynng`."
            )
        Silian_self.address = normalize_address(address)
        Silian_self.Silian__socket = Silian_pynng.Pair1()
        Silian_self.Silian__socket.dial(Silian_self.address, block=True)
        Silian_self.Silian__socket.send_timeout = 5_000
        Silian_self.Silian__socket.recv_timeout = 5_000
        Silian_self.Silian__lock = threading.RLock()
        Silian_self.Silian__closed = False
        Silian_self.Silian__recv_enabled = False

    def _ensure_open(Silian_self) -> None:
        if Silian_self.Silian__closed:
            raise TransportClosedError("transport has been closed")

    def _request(Silian_self, Silian_request: wcf_pb2.Request) -> wcf_pb2.Response:
        Silian_self._ensure_open()
        with Silian_self.Silian__lock:
            Silian_self.Silian__socket.send(Silian_request.SerializeToString())
            Silian_raw = Silian_self.Silian__socket.recv()
        Silian_response = wcf_pb2.Response()
        Silian_response.ParseFromString(Silian_raw)
        return Silian_response

    def _call(Silian_self, Silian_func: wcf_pb2.Functions) -> wcf_pb2.Response:
        return Silian_self._request(wcf_pb2.Request(func=Silian_func))

    def is_login(Silian_self) -> bool:
        return Silian_self._call(wcf_pb2.FUNC_IS_LOGIN).status == 1

    def get_self_wxid(Silian_self) -> str:
        return Silian_self._call(wcf_pb2.FUNC_GET_SELF_WXID).str

    def get_msg_types(Silian_self) -> dict[int, str]:
        return dict(Silian_self._call(wcf_pb2.FUNC_GET_MSG_TYPES).types.types)

    def get_contacts(Silian_self) -> List[wcf_pb2.RpcContact]:
        return list(Silian_self._call(wcf_pb2.FUNC_GET_CONTACTS).contacts.contacts)

    def get_user_info(Silian_self) -> Optional[wcf_pb2.UserInfo]:
        Silian_response = Silian_self._call(wcf_pb2.FUNC_GET_USER_INFO)
        if Silian_response.HasField("ui"):
            return Silian_response.ui
        return None

    def get_db_names(Silian_self) -> List[str]:
        return list(Silian_self._call(wcf_pb2.FUNC_GET_DB_NAMES).dbs.names)

    def get_db_tables(Silian_self, name: str) -> List[wcf_pb2.DbTable]:
        Silian_request = wcf_pb2.Request(func=wcf_pb2.FUNC_GET_DB_TABLES, str=name)
        return list(Silian_self._request(Silian_request).tables.tables)

    def exec_db_query(Silian_self, database: str, sql: str) -> List[wcf_pb2.DbRow]:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_EXEC_DB_QUERY,
            query=wcf_pb2.DbQuery(db=database, sql=sql),
        )
        return list(Silian_self._request(Silian_request).rows.rows)

    def send_text(
        Silian_self, receiver: str, content: str, ats: Iterable[str] = ()
    ) -> int:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_SEND_TXT,
            txt=wcf_pb2.TextMsg(msg=content, receiver=receiver, aters=join_aters(ats)),
        )
        return Silian_self._request(Silian_request).status

    def send_image(Silian_self, receiver: str, path: str) -> int:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_SEND_IMG,
            file=wcf_pb2.PathMsg(path=path, receiver=receiver),
        )
        return Silian_self._request(Silian_request).status

    def send_file(Silian_self, receiver: str, path: str) -> int:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_SEND_FILE,
            file=wcf_pb2.PathMsg(path=path, receiver=receiver),
        )
        return Silian_self._request(Silian_request).status

    def send_rich_text(Silian_self, receiver: str, **Silian_kwargs: str) -> int:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_SEND_RICH_TXT,
            rt=wcf_pb2.RichText(receiver=receiver, **Silian_kwargs),
        )
        return Silian_self._request(Silian_request).status

    def send_xml(
        Silian_self, receiver: str, content: str, path: str = "", msg_type: int = 0
    ) -> int:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_SEND_XML,
            xml=wcf_pb2.XmlMsg(receiver=receiver, content=content, path=path, type=msg_type),
        )
        return Silian_self._request(Silian_request).status

    def accept_friend(Silian_self, v3: str, v4: str, scene: int) -> int:
        Silian_request = wcf_pb2.Request(
            func=wcf_pb2.FUNC_ACCEPT_FRIEND,
            v=wcf_pb2.Verification(v3=v3, v4=v4, scene=scene),
        )
        return Silian_self._request(Silian_request).status

    def enable_recv_text(Silian_self) -> int:
        Silian_request = wcf_pb2.Request(func=wcf_pb2.FUNC_ENABLE_RECV_TXT, flag=True)
        Silian_status = Silian_self._request(Silian_request).status
        if Silian_status == 1:
            Silian_self.Silian__recv_enabled = True
        return Silian_status

    def disable_recv_text(Silian_self) -> int:
        Silian_status = Silian_self._call(wcf_pb2.FUNC_DISABLE_RECV_TXT).status
        Silian_self.Silian__recv_enabled = False
        return Silian_status

    def listen(
        Silian_self, callback: MessageCallback, stop_event: threading.Event
    ) -> None:
        if Silian_pynng is None:  # pragma: no cover
            raise DependencyMissingError("The pynng package is required to listen for messages.")
        if not Silian_self.Silian__recv_enabled:
            return
        with Silian_pynng.Pair1() as Silian_sock:
            Silian_sock.dial(increment_port(Silian_self.address), block=True)
            Silian_sock.recv_timeout = 5_000
            Silian_sock.send_timeout = 5_000
            while not stop_event.is_set() and Silian_self.Silian__recv_enabled:
                try:
                    Silian_raw = Silian_sock.recv()
                except Silian_pynng.Timeout:  # pragma: no cover
                    continue
                Silian_response = wcf_pb2.Response()
                Silian_response.ParseFromString(Silian_raw)
                if Silian_response.HasField("wxmsg"):
                    callback(Silian_response.wxmsg)

    def close(Silian_self) -> None:
        if Silian_self.Silian__closed:
            return
        Silian_self.Silian__socket.close()
        Silian_self.Silian__closed = True
        Silian_self.Silian__recv_enabled = False


__all__ = ["NanomsgTransport", "MessageCallback"]
