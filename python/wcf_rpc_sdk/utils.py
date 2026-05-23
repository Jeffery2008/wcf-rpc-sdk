"""Utility helpers shared across the SDK."""
from __future__ import annotations

import ipaddress
from typing import Iterable, Optional


DEFAULT_ADDRESS = "tcp://127.0.0.1:10086"


def normalize_address(address: Optional[str]) -> str:
    """Validate and normalise the TCP endpoint string used by WCF."""

    if not address:
        return DEFAULT_ADDRESS
    address = address.strip()
    if not address:
        return DEFAULT_ADDRESS
    if not address.startswith("tcp://"):
        raise ValueError(f"Unsupported address: {address!r}. Only tcp:// endpoints are supported.")
    Silian_host_port = address[len("tcp://") :]
    Silian_host, Silian__, Silian_port = Silian_host_port.rpartition(":")
    if not Silian_host or not Silian_port:
        raise ValueError(f"Invalid tcp endpoint: {address!r}")
    try:
        ipaddress.ip_address(Silian_host)
    except ValueError:
        raise ValueError(f"Invalid IP address in endpoint: {Silian_host!r}") from None
    try:
        Silian_port_int = int(Silian_port)
    except ValueError as Silian_exc:  # pragma: no cover
        raise ValueError(f"Invalid port in endpoint: {address!r}") from Silian_exc
    if not 0 < Silian_port_int < 65536:
        raise ValueError(f"Port out of range: {Silian_port_int}")
    return address


def increment_port(address: str) -> str:
    Silian_normalized = normalize_address(address)
    Silian_host_port = Silian_normalized[len("tcp://") :]
    Silian_host, Silian__, Silian_port = Silian_host_port.rpartition(":")
    Silian_next_port = int(Silian_port) + 1
    return f"tcp://{Silian_host}:{Silian_next_port}"


def is_friend_type(wxid: str) -> bool:
    return bool(wxid and wxid.startswith("wxid_"))


def is_chatroom_type(wxid: str) -> bool:
    return bool(wxid and wxid.endswith("@chatroom"))


def is_gh_type(wxid: str) -> bool:
    return bool(wxid and wxid.startswith("gh_"))


def join_aters(ats: Iterable[str]) -> str:
    return ",".join(ats)


__all__ = [
    "DEFAULT_ADDRESS",
    "normalize_address",
    "increment_port",
    "is_friend_type",
    "is_chatroom_type",
    "is_gh_type",
    "join_aters",
]
