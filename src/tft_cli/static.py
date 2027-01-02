from __future__ import annotations

import json
import re
from typing import Any, Callable

from . import config
from .cache import Cache, cached
from .formatting import strip_tags
from .http import request_json

UNICODE_ESCAPE = re.compile(r"\\u[0-9a-fA-F]{4}")


def _decode(value: Any) -> str:
    if not isinstance(value, str):
        return "" if value is None else str(value)
    text = value
    if UNICODE_ESCAPE.search(text):
        try:
            text = json.loads('"' + text + '"')
        except json.JSONDecodeError:
            text = value
    return text


def _clean(value: Any) -> str:
    return re.sub(r"\s+", " ", strip_tags(_decode(value))).strip()


def _int(value: Any) -> int | None:
    if value is None or value == "":
        return None
    try:
        return int(float(value))
    except (TypeError, ValueError):
        return None


def _split_names(value: Any) -> list[str]:
    if value is None:
        return []
    if isinstance(value, str):
        items = value.split(",")
    elif isinstance(value, (list, tuple)):
        items = [str(item) for item in value]
    else:
        items = [str(value)]
    names = []
    for item in items:
        text = _clean(item)
        if text:
            names.append(text)
    return names


def fetch_versionconfig(cache: Cache | None = None) -> Any:
    return cached(cache, "static:versionconfig", lambda: request_json(config.VERSIONCONFIG_URL), ttl=config.STATIC_TTL)


def fetch_chess(cache: Cache | None = None) -> Any:
    return cached(cache, "static:chess", lambda: request_json(config.CHESS_URL), ttl=config.STATIC_TTL)


def fetch_equips(cache: Cache | None = None) -> Any:
    return cached(cache, "static:equips", lambda: request_json(config.EQUIP_URL), ttl=config.STATIC_TTL)


def fetch_hexes(cache: Cache | None = None) -> Any:
    return cached(cache, "static:hexes", lambda: request_json(config.HEX_URL), ttl=config.STATIC_TTL)


def fetch_jobs(cache: Cache | None = None) -> Any:
    return cached(cache, "static:jobs", lambda: request_json(config.JOB_URL), ttl=config.STATIC_TTL)


def fetch_races(cache: Cache | None = None) -> Any:
    return cached(cache, "static:races", lambda: request_json(config.RACE_URL), ttl=config.STATIC_TTL)


def _fetchers() -> dict[str, Callable[[Cache | None], Any]]:
    return {
        "chess": fetch_chess,
        "equips": fetch_equips,
        "hexes": fetch_hexes,
        "jobs": fetch_jobs,
        "races": fetch_races,
        "versionconfig": fetch_versionconfig,
    }


class StaticIndex:
    def __init__(
        self,
        cache: Cache | None = None,
        *,
        chess: Any = None,
        equips: Any = None,
        hexes: Any = None,
        jobs: Any = None,
        races: Any = None,
        versionconfig: Any = None,
    ) -> None:
        self.cache = cache
        self._payload: dict[str, Any] = {
            "chess": chess,
            "equips": equips,
            "hexes": hexes,
            "jobs": jobs,
            "races": races,
            "versionconfig": versionconfig,
        }
        self._maps: dict[str, Any] = {}

    def _records(self, kind: str) -> list[dict[str, Any]]:
        payload = self._payload.get(kind)
        if payload is None:
            payload = _fetchers()[kind](self.cache)
            self._payload[kind] = payload
        if isinstance(payload, dict) and "data" in payload:
            payload = payload["data"]
        if isinstance(payload, dict):
            payload = list(payload.values())
        if not isinstance(payload, list):
            return []
        return [row for row in payload if isinstance(row, dict)]

    def version_config(self) -> list[dict[str, Any]]:
        rows = self._records("versionconfig")
        return [
            {
                "season": row.get("idSeason"),
                "name": _clean(row.get("stringName")),
                "versions": row.get("arrVersionLimit") or [],
                "preVersion": bool(row.get("booleanPreVersion")),
            }
            for row in rows
        ]

    def _hero_map(self) -> dict[str, dict[str, Any]]:
        if "hero" not in self._maps:
            table: dict[str, dict[str, Any]] = {}
            for row in self._records("chess"):
                en = str(row.get("hero_EN_name") or "")
                if en:
                    table.setdefault(en.upper(), row)
                name = str(row.get("name") or "")
                if name.lower().endswith(".png"):
                    table.setdefault(name[:-4].upper(), row)
                for key in ("chessId", "TFTID", "id"):
                    value = str(row.get(key) or "")
                    if key == "chessId" and value:
                        table.setdefault(value, row)
                display = _clean(row.get("displayName"))
                if display:
                    table.setdefault(display, row)
            self._maps["hero"] = table
        return self._maps["hero"]

    def hero(self, hero_id: Any) -> dict[str, Any]:
        raw = str(hero_id or "").strip()
        table = self._hero_map()
        row = None
        for candidate in (raw, raw.upper(), re.sub(r"\.png$", "", raw, flags=re.IGNORECASE).upper()):
            if candidate and candidate in table:
                row = table[candidate]
                break
        if row is None:
            return {"id": raw, "name": None, "cost": None, "traits": [], "contentId": None}
        traits = _split_names(row.get("races")) + _split_names(row.get("jobs"))
        return {
            "id": raw,
            "name": _clean(row.get("displayName")) or None,
            "cost": _int(row.get("price")),
            "traits": traits,
            "contentId": str(row.get("chessId") or ""),
            "skillName": _clean(row.get("skillName")),
        }

    def _equip_map(self) -> dict[str, dict[str, Any]]:
        if "equip" not in self._maps:
            table: dict[str, dict[str, Any]] = {}
            for row in self._records("equips"):
                en = str(row.get("englishName") or "")
                if en:
                    table.setdefault(en.upper(), row)
                eid = str(row.get("equipId") or "")
                if eid:
                    table.setdefault(eid, row)
                name = _clean(row.get("name"))
                if name:
                    table.setdefault(name, row)
            self._maps["equip"] = table
        return self._maps["equip"]

    def equip(self, equip_id: Any) -> dict[str, Any]:
        raw = str(equip_id or "").strip()
        table = self._equip_map()
        row = table.get(raw) or table.get(raw.upper())
        if row is None:
            return {"id": raw, "name": None, "type": None}
        return {
            "id": raw,
            "name": _clean(row.get("name")) or None,
            "type": _int(row.get("type")),
            "equipId": str(row.get("equipId") or ""),
            "englishName": str(row.get("englishName") or ""),
        }

    def _trait_map(self) -> dict[str, dict[str, Any]]:
        if "trait" not in self._maps:
            table: dict[str, dict[str, Any]] = {}
            for kind, key in (("jobs", "job"), ("races", "race")):
                for row in self._records(kind):
                    entry = {
                        "id": str(row.get("characterid") or ""),
                        "traitId": str(row.get("traitId") or ""),
                        "name": _clean(row.get("name")),
                        "kind": key,
                        "introduce": _clean(row.get("introduce")),
                        "levels": [str(k) for k in (row.get("level") or {}).keys()],
                        "alias": str(row.get("alias") or ""),
                    }
                    if entry["id"]:
                        table[entry["id"].upper()] = entry
                    if entry["traitId"]:
                        table.setdefault(entry["traitId"], entry)
            self._maps["trait"] = table
        return self._maps["trait"]

    def trait(self, trait_id: Any) -> dict[str, Any] | None:
        raw = str(trait_id or "").strip()
        if not raw:
            return None
        core = raw.split(",")[0].strip()
        table = self._trait_map()
        entry = table.get(core) or table.get(core.upper())
        if entry is None:
            return None
        return dict(entry)

    def _augment_map(self) -> dict[str, dict[str, Any]]:
        if "augment" not in self._maps:
            table: dict[str, dict[str, Any]] = {}
            for row in self._records("hexes"):
                augment = str(row.get("augments") or "")
                if augment:
                    table.setdefault(augment.upper(), row)
                for key in ("hexId", "id"):
                    value = str(row.get(key) or "")
                    if value:
                        table.setdefault(value, row)
                name = _clean(row.get("name"))
                if name:
                    table.setdefault(name, row)
            self._maps["augment"] = table
        return self._maps["augment"]

    def augment(self, augment_id: Any) -> dict[str, Any]:
        raw = str(augment_id or "").strip()
        table = self._augment_map()
        row = table.get(raw) or table.get(raw.upper())
        if row is None:
            return {"id": raw, "name": None, "tier": None}
        return {
            "id": raw,
            "name": _clean(row.get("name")) or None,
            "tier": _int(row.get("type")),
            "hexId": str(row.get("hexId") or ""),
        }

    def champions(self) -> list[dict[str, Any]]:
        rows = []
        for row in self._records("chess"):
            rows.append(
                {
                    "id": str(row.get("chessId") or ""),
                    "name": _clean(row.get("displayName")),
                    "cost": _int(row.get("price")),
                    "traits": _split_names(row.get("races")) + _split_names(row.get("jobs")),
                    "raceIds": row.get("raceIds") or "",
                    "jobIds": row.get("jobIds") or "",
                    "key": str(row.get("hero_EN_name") or ""),
                    "skillName": _clean(row.get("skillName")),
                    "skillType": _clean(row.get("skillType")),
                }
            )
        return rows

    def equips(self) -> list[dict[str, Any]]:
        rows = []
        for row in self._records("equips"):
            rows.append(
                {
                    "id": str(row.get("equipId") or ""),
                    "name": _clean(row.get("name")),
                    "type": _int(row.get("type")),
                    "key": str(row.get("englishName") or ""),
                    "effect": _clean(row.get("effect")),
                    "keywords": _clean(row.get("keywords")),
                    "show": str(row.get("isShow") or "") == "1",
                }
            )
        return rows

    def hexes(self) -> list[dict[str, Any]]:
        rows = []
        for row in self._records("hexes"):
            rows.append(
                {
                    "id": str(row.get("hexId") or row.get("id") or ""),
                    "name": _clean(row.get("name")),
                    "type": _int(row.get("type")),
                    "key": str(row.get("augments") or ""),
                    "description": _clean(row.get("description")),
                    "show": str(row.get("isShow") or "") == "1",
                }
            )
        return rows

    def augments(self) -> list[dict[str, Any]]:
        rows = []
        for row in self._records("hexes"):
            key = str(row.get("augments") or "")
            if not key:
                continue
            rows.append(
                {
                    "id": str(row.get("hexId") or row.get("id") or ""),
                    "key": key,
                    "name": _clean(row.get("name")),
                    "rarity": _int(row.get("type")),
                    "icon": str(row.get("imgUrl") or ""),
                    "description": _clean(row.get("description")),
                }
            )
        return rows

    def traits(self) -> list[dict[str, Any]]:
        rows = []
        for kind, key in (("jobs", "job"), ("races", "race")):
            for row in self._records(kind):
                rows.append(
                    {
                        "id": str(row.get("traitId") or ""),
                        "name": _clean(row.get("name")),
                        "kind": key,
                        "key": str(row.get("characterid") or ""),
                        "levels": [str(k) for k in (row.get("level") or {}).keys()],
                        "introduce": _clean(row.get("introduce")),
                    }
                )
        return rows
