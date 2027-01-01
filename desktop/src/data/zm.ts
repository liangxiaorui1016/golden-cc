/** 个人账号：微信扫码登录会话、本机凭据存取与个人对局接口。凭据只保存在本机 Storage。 */
import { Storage } from "nsh";
import { createHash, randomBytes } from "crypto";

const ORIGIN = "https://mlol.qt.qq.com";
const UA = "lolapp/12.8.1 (Android)";
export const WX_APP_ID = "wx5a4a8ac0fd48303a";
const ANON_COOKIE = "clientType=9; openid=null; access_token=null";
const QR_CONNECT = "https://open.weixin.qq.com/connect/sdk/qrconnect";
const QR_POLL = "https://long.open.weixin.qq.com/connect/l/qrconnect";
const SESSION_KEY = "golden-cc.session.v1";
const BINDING_KEY = "golden-cc.binding.v1";

export type ZmErrorCode = "network" | "expired" | "limited" | "restricted" | "unknown";

export class ZmError extends Error {
  code: ZmErrorCode;
  constructor(code: ZmErrorCode, message: string) {
    super(message);
    this.code = code;
    this.name = "ZmError";
  }
}

export interface ZmSession {
  channel: "wx";
  appid: string;
  acctype: "wx";
  account_type: number;
  openid: string;
  access_token: string;
  ct: string;
  wt: string;
  uin: string;
  user_id: string;
  refresh_ct_span: number;
  refresh_wt_span: number;
  refresh_at_span: number;
  logged_in_at: string;
  ct_at: number;
  wt_at: number;
  at_at: number;
}

export interface ZmCard {
  gameNickName?: string;
  areaName?: string;
  areaId?: number;
  level?: number;
  intent?: string;
  fullRankTitle?: string;
  rankUrl?: string;
  gameId?: string;
  gameName?: string;
  gameIconUrl?: string;
  [key: string]: unknown;
}

export interface ZmBinding {
  userId: string;
  appId?: string;
  scene: string;
  gameNickName: string;
  areaName: string;
  areaId?: number;
  gameId?: string;
}

export interface ZmUser {
  userId: string;
  userName?: string;
  userAppNum?: string;
  userDesc?: string;
  userIcon?: string;
}

export interface ZmAchievement {
  icon?: string;
  name?: string;
  quality_icon?: string;
  id?: string | number;
}

export interface ZmBasic {
  nickname?: string;
  area_name?: string;
  area_id?: number;
  icon_url?: string;
  level?: number;
  tier?: string;
  achievements?: ZmAchievement[];
}

export interface ZmGameRank {
  full_rank_title?: string;
  rank_url?: string;
  tier_rank_text?: string;
}

export interface ZmBadge {
  badge_id?: number;
  count?: number;
  desc?: string;
  has_acquired?: boolean;
  name?: string;
}

export interface ZmStatEntry {
  stat_list?: {
    top1?: number;
    top4?: number;
    top_four_rate?: number;
    total?: number;
    win_rate?: number;
  };
  game_rank?: ZmGameRank;
  badge_list?: ZmBadge[];
}

export interface ZmPiece {
  hero_name?: string;
  star_num?: number;
  full_picture?: string;
  picture?: string;
}

export interface ZmRawBattle {
  battle_id?: string | number;
  set_name?: string;
  game_match_type_name?: string;
  end_time?: number;
  specific_user_battle?: {
    ranking?: number | string;
    lp_delta?: string | number | null;
    piece_list?: ZmPiece[];
  };
}

export interface ZmBattlePage {
  battle_list?: ZmRawBattle[];
  next_baton?: string;
  is_hide_battle?: number | boolean;
}

interface Envelope<T> {
  result?: number;
  data?: T;
  msg?: string;
  err_msg?: string;
  errMsg?: string;
}

function parseJsonLoose(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    const split = text.indexOf("}{");
    if (split > 0) {
      try {
        return JSON.parse(text.slice(0, split + 1));
      } catch {
        return null;
      }
    }
    return null;
  }
}

async function send(url: string, init: RequestInit, networkMessage = "请检查网络连接后重试。"): Promise<{ ok: boolean; status: number; text: string }> {
  let response: Response;
  try {
    response = await fetch(url, init);
  } catch {
    throw new ZmError("network", networkMessage);
  }
  const text = await response.text().catch(() => "");
  return { ok: response.ok, status: response.status, text };
}

function failFrom(env: Envelope<unknown> | null): never {
  const result = env?.result;
  if (result === 1001) throw new ZmError("expired", "登录已失效，请重新扫码登录。");
  if (result === 100) throw new ZmError("restricted", "该账号的近期战绩未公开。");
  const message = String(env?.err_msg ?? env?.errMsg ?? env?.msg ?? "");
  if (/search limit/i.test(message)) throw new ZmError("limited", "搜索太频繁，请稍后再试。");
  throw new ZmError("unknown", "请求失败，请稍后重试。");
}

function requireData<T>(env: Envelope<T> | null): T {
  if (env && env.result === 0 && env.data) return env.data;
  failFrom(env);
}

async function post<T>(route: string, body: unknown, cookie = ""): Promise<Envelope<T>> {
  const result = await send(ORIGIN + route, {
    method: "POST",
    headers: {
      "content-type": "application/json",
      "user-agent": UA,
      ...(cookie ? { cookie } : {}),
    },
    body: JSON.stringify(body),
  });
  if (!result.ok) {
    throw new ZmError(result.status >= 500 ? "network" : "unknown", result.status >= 500 ? "服务暂时不可用，请稍后重试。" : "请求失败，请稍后重试。");
  }
  const parsed = parseJsonLoose(result.text);
  if (!parsed || typeof parsed !== "object") throw new ZmError("unknown", "响应格式异常，请稍后重试。");
  return parsed as Envelope<T>;
}

export function sessionCookie(session: ZmSession): string {
  const pairs: [string, string][] = [
    ["clientType", "9"],
    ["appid", session.appid || WX_APP_ID],
    ["acctype", "wx"],
    ["openid", session.openid],
    ["access_token", session.access_token || session.wt || ""],
    ["userId", session.user_id],
    ["accountType", String(session.account_type || 5)],
    ["tid", session.wt],
  ];
  return pairs.map(([key, value]) => `${key}=${value}`).join("; ") + ";";
}

function wxQrSignature(appid: string, noncestr: string, ticket: string, timestamp: string): string {
  return createHash("sha1")
    .update(`appid=${appid}&noncestr=${noncestr}&sdk_ticket=${ticket}&timestamp=${timestamp}`)
    .digest("hex");
}

export async function requestWxQr(): Promise<{ uuid: string; image: string; appName: string }> {
  const env = await post<{ ticket?: string }>(
    "/go/auth/get_sdk_ticket",
    { clienttype: 9, config_params: { client_dev_name: "Mac", lang_type: 0 } },
    ANON_COOKIE,
  );
  const ticket = requireData(env).ticket;
  if (!ticket) throw new ZmError("unknown", "获取二维码失败，请稍后重试。");
  const noncestr = randomBytes(8).toString("hex");
  const timestamp = String(Math.floor(Date.now() / 1000));
  const signature = wxQrSignature(WX_APP_ID, noncestr, ticket, timestamp);
  const url = new URL(QR_CONNECT);
  url.searchParams.set("appid", WX_APP_ID);
  url.searchParams.set("noncestr", noncestr);
  url.searchParams.set("timestamp", timestamp);
  url.searchParams.set("scope", "snsapi_userinfo");
  url.searchParams.set("signature", signature);
  const result = await send(url.toString(), { headers: { "user-agent": UA } });
  if (!result.ok) throw new ZmError("unknown", "获取二维码失败，请稍后重试。");
  const json = parseJsonLoose(result.text) as { errcode?: number; uuid?: string; appname?: string; qrcode?: { qrcodebase64?: string } } | null;
  const base64 = json?.qrcode?.qrcodebase64;
  if (json?.errcode !== 0 || !json.uuid || !base64) {
    throw new ZmError("unknown", "获取二维码失败，请稍后重试。");
  }
  return {
    uuid: String(json.uuid),
    image: `data:image/jpeg;base64,${base64}`,
    appName: String(json.appname ?? ""),
  };
}

export async function pollWxQr(uuid: string, last: number | null): Promise<{ errcode: number | null; code: string }> {
  const url = new URL(QR_POLL);
  url.searchParams.set("f", "json");
  url.searchParams.set("uuid", uuid);
  if (last !== null) url.searchParams.set("last", String(last));
  url.searchParams.set("_", String(Date.now()));
  try {
    const response = await fetch(url.toString(), { headers: { "user-agent": UA } });
    if (!response.ok) return { errcode: null, code: "" };
    const raw = await response.text();
    const errMatch = /"wx_errcode"\s*:\s*(\d+)/.exec(raw) || /wx_errcode=(\d+)/.exec(raw);
    const codeMatch = /"wx_code"\s*:\s*"([^"]*)"/.exec(raw) || /wx_code=['"]([^'"]*)['"]/.exec(raw);
    return { errcode: errMatch ? Number(errMatch[1]) : null, code: codeMatch ? codeMatch[1] : "" };
  } catch {
    return { errcode: null, code: "" };
  }
}

function pick(sources: Record<string, unknown>[], keys: string[]): string {
  for (const source of sources) {
    for (const key of keys) {
      const value = source?.[key];
      if (value !== undefined && value !== null && String(value) !== "" && String(value) !== "*") return String(value);
    }
  }
  return "";
}

export async function exchangeWxCode(code: string): Promise<ZmSession> {
  const env = await post<Record<string, unknown>>(
    "/go/auth/login_by_wechat",
    {
      clienttype: 9,
      mappid: 10011,
      config_params: { client_dev_name: "Mac", lang_type: 0 },
      login_info: { appid: WX_APP_ID, check_third_type: 1, code: String(code), wx_info_type: 1 },
    },
    ANON_COOKIE,
  );
  const data = (env.data ?? {}) as Record<string, unknown>;
  const info = (data.login_info ?? data) as Record<string, unknown>;
  if (env.result !== 0 || !info.ct || !info.user_id) {
    throw new ZmError("unknown", "登录失败，请重新扫码。");
  }
  const openid = pick([info, data], ["third_openid", "openid", "open_id", "third_userid"]);
  const tokens = [
    ...new Set(
      [
        pick([info, data], ["access_token", "accessToken", "token"]),
        pick([info, data], ["wt", "wtoken"]),
        pick([info, data], ["sk"]),
      ].filter(Boolean),
    ),
  ];
  const now = Date.now();
  const base: ZmSession = {
    channel: "wx",
    appid: WX_APP_ID,
    acctype: "wx",
    account_type: 5,
    openid,
    access_token: tokens[0] || "",
    ct: String(info.ct),
    wt: String(info.wt || ""),
    uin: info.uin ? String(info.uin) : "",
    user_id: String(info.user_id),
    refresh_ct_span: Number(info.refresh_ct_span) || 0,
    refresh_wt_span: Number(info.refresh_wt_span) || 0,
    refresh_at_span: 3600,
    logged_in_at: new Date(now).toISOString(),
    ct_at: now,
    wt_at: now,
    at_at: now,
  };
  const candidates = tokens.length ? tokens : [""];
  for (const account_type of [5, 2]) {
    for (const access_token of candidates) {
      const candidate: ZmSession = { ...base, account_type, access_token };
      try {
        const check = await post<{ wt?: string; refresh_wt_span?: number }>(
          "/go/auth/get_web_ticket",
          { config_params: { lang_type: 0 }, ct: candidate.ct, user_id: candidate.user_id },
          sessionCookie(candidate),
        );
        if (check.result === 0 && check.data?.wt) {
          candidate.wt = String(check.data.wt);
          candidate.refresh_wt_span = Number(check.data.refresh_wt_span) || candidate.refresh_wt_span;
          return candidate;
        }
      } catch {
        // 尝试下一组账号类型与 token。
      }
    }
  }
  throw new ZmError("unknown", "登录校验失败，请重新扫码。");
}

export async function refreshSession(session: ZmSession): Promise<ZmSession> {
  const next: ZmSession = { ...session };
  const base = Date.parse(next.logged_in_at) || 0;
  const now = Date.now();
  const due = (at: number | undefined, span: number) => span > 0 && now >= (at ?? base) + span * 800;
  let changed = false;
  if (due(next.ct_at, next.refresh_ct_span)) {
    const env = await post<Record<string, unknown>>(
      "/go/auth/refresh_client_ticket",
      { config_params: { lang_type: 0 }, ct: next.ct, user_id: next.user_id, local_is_new_user: 0 },
      sessionCookie(next),
    );
    const info = ((env.data?.ct_info ?? env.data) ?? {}) as Record<string, unknown>;
    if (env.result !== 0 || !info.ct) throw new ZmError("expired", "登录已失效，请重新扫码登录。");
    next.ct = String(info.ct);
    next.ct_at = now;
    next.refresh_ct_span = Number(info.refresh_ct_span) || next.refresh_ct_span;
    if (info.wt) {
      next.wt = String(info.wt);
      next.wt_at = now;
    }
    changed = true;
  }
  if (due(next.wt_at, next.refresh_wt_span)) {
    const env = await post<Record<string, unknown>>(
      "/go/auth/get_web_ticket",
      { config_params: { lang_type: 0 }, ct: next.ct, user_id: next.user_id },
      sessionCookie(next),
    );
    const info = ((env.data?.ct_info ?? env.data) ?? {}) as Record<string, unknown>;
    if (env.result !== 0 || !info.wt) throw new ZmError("expired", "登录已失效，请重新扫码登录。");
    next.wt = String(info.wt);
    next.wt_at = now;
    next.refresh_wt_span = Number(info.refresh_wt_span) || next.refresh_wt_span;
    changed = true;
  }
  if (next.openid && due(next.at_at, next.refresh_at_span || 3600)) {
    try {
      const env = await post<{ access_token?: string; time_interval?: number }>(
        "/go/auth/refresh_third_token",
        { type: "wx", uuid: next.user_id, openid: next.openid },
        sessionCookie(next),
      );
      if (env.result === 0 && env.data?.access_token) {
        next.access_token = env.data.access_token;
        next.at_at = now;
        next.refresh_at_span = Number(env.data.time_interval) || next.refresh_at_span || 3600;
        changed = true;
      }
    } catch {
      // access_token 续期失败先使用现有会话；查询报 1001 时再要求重新扫码。
    }
  }
  return changed ? next : session;
}

export async function loadStoredSession(): Promise<ZmSession | null> {
  try {
    const raw = await Storage.getItem(SESSION_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<ZmSession>;
    if (!parsed || !parsed.ct || !parsed.user_id) return null;
    return parsed as ZmSession;
  } catch {
    return null;
  }
}

export async function saveStoredSession(session: ZmSession): Promise<void> {
  await Storage.setItem(SESSION_KEY, JSON.stringify(session));
}

export async function clearStoredSession(): Promise<void> {
  await Storage.removeItem(SESSION_KEY);
}

export async function loadStoredBinding(): Promise<ZmBinding | null> {
  try {
    const raw = await Storage.getItem(BINDING_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<ZmBinding>;
    if (!parsed || !parsed.scene || !parsed.userId) return null;
    return parsed as ZmBinding;
  } catch {
    return null;
  }
}

export async function saveStoredBinding(binding: ZmBinding): Promise<void> {
  await Storage.setItem(BINDING_KEY, JSON.stringify(binding));
}

export async function clearStoredBinding(): Promise<void> {
  await Storage.removeItem(BINDING_KEY);
}

export function sceneFromIntent(intent?: string): string {
  if (!intent) return "";
  try {
    const scene = new URL(intent).searchParams.get("scene");
    if (scene) return scene;
  } catch {
    // 非标准 URL 时走正则。
  }
  const match = /[?&]scene=([^&#]+)/.exec(intent);
  return match ? decodeURIComponent(match[1]) : "";
}

export function bindingFromCard(card: ZmCard | undefined, userId: string, appId?: string): ZmBinding | null {
  if (!card) return null;
  const scene = sceneFromIntent(card.intent);
  if (!scene) return null;
  return {
    userId,
    appId,
    scene,
    gameNickName: card.gameNickName || "",
    areaName: card.areaName || "",
    areaId: card.areaId,
    gameId: card.gameId,
  };
}

export async function apiSearchUsers(cookie: string, keyword: string, gameId?: string): Promise<ZmUser[]> {
  const url = new URL(ORIGIN + "/go/customize_search/search_type_keyword");
  url.searchParams.set("keyWord", keyword);
  url.searchParams.set("searchType", "1");
  url.searchParams.set("page", "0");
  url.searchParams.set("pageSize", "10");
  if (gameId) url.searchParams.set("gameId", gameId);
  const result = await send(url.toString(), {
    headers: {
      cookie,
      "user-agent": UA,
      "if-modified-since": new Date().toUTCString(),
      accept: "application/json",
      "content-type": "application/text",
    },
  });
  if (!result.ok) throw new ZmError("unknown", "搜索失败，请稍后重试。");
  const parsed = parseJsonLoose(result.text) as Envelope<{ userList?: ZmUser[] }> | null;
  return requireData(parsed).userList ?? [];
}

export async function apiGetCard(cookie: string, userId: string): Promise<ZmCard | undefined> {
  const env = await post<{ jgCard?: ZmCard }>(
    "/go/mine/card/get_list",
    { gameToken: "$GAME_TOKEN$", scene: "", uuid: userId },
    cookie,
  );
  return requireData(env).jgCard;
}

export async function apiBasicInfo(cookie: string, scene: string): Promise<ZmBasic> {
  const env = await post<ZmBasic>("/go/jgame/get_basic_info", { scene }, cookie);
  return requireData(env);
}

export async function apiBattleStat(cookie: string, scene: string): Promise<ZmStatEntry> {
  const env = await post<ZmStatEntry>("/go/jgame/get_battle_stat_entry", { scene }, cookie);
  return requireData(env);
}

export async function apiBattleList(cookie: string, scene: string, baton?: string): Promise<ZmBattlePage> {
  const body: Record<string, unknown> = { scene, filter: "all" };
  if (baton) body.baton = baton;
  const env = await post<ZmBattlePage>("/go/jgame/get_battle_list", body, cookie);
  return requireData(env);
}
