/** 个人数据：微信扫码登录、角色绑定、个人资料与近期对局状态。 */
import { signal } from "nsh";
import {
  ZmError,
  apiBasicInfo,
  apiBattleList,
  apiBattleStat,
  apiGetCard,
  apiSearchUsers,
  bindingFromCard,
  clearStoredBinding,
  clearStoredSession,
  exchangeWxCode,
  loadStoredBinding,
  loadStoredSession,
  pollWxQr,
  refreshSession,
  requestWxQr,
  saveStoredBinding,
  saveStoredSession,
  sessionCookie,
  type ZmBattlePage,
  type ZmBasic,
  type ZmBinding,
  type ZmRawBattle,
  type ZmSession,
  type ZmStatEntry,
  type ZmUser,
} from "./data/zm";

export type ProfileStage = "logged-out" | "need-bind" | "loading" | "ready" | "error";
export type QrState = "idle" | "requesting" | "waiting" | "scanned" | "exchanging" | "expired" | "cancelled";

export interface ZmBattleRow {
  key: string;
  season: string;
  mode: string;
  ranking: number;
  lpDelta: number | null;
  startTime: number | null;
  units: { name: string; star: number }[];
}

export interface ZmProfile {
  basic: ZmBasic;
  stat: ZmStatEntry;
  battles: ZmBattleRow[];
  updatedAt: number;
}

export const session = signal<ZmSession | null>(null);
export const binding = signal<ZmBinding | null>(null);
export const profileStage = signal<ProfileStage>("logged-out");
export const qrState = signal<QrState>("idle");
export const qrImage = signal<string | null>(null);
export const loginError = signal<string>("");
export const profile = signal<ZmProfile | null>(null);
export const profileError = signal<string>("");
export const bindCandidates = signal<ZmUser[]>([]);
export const bindKeyword = signal("");
export const bindLoading = signal(false);
export const bindError = signal<string>("");

let loginGeneration = 0;
let rowSeq = 0;

function messageOf(error: unknown): string {
  if (error instanceof ZmError) return error.message;
  return "请检查网络连接后重试。";
}

function wait(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function toBattleRow(raw: ZmRawBattle): ZmBattleRow | null {
  const self = raw?.specific_user_battle;
  const ranking = Number(self?.ranking);
  if (!Number.isFinite(ranking) || ranking < 1 || ranking > 8) return null;
  const lpRaw = self?.lp_delta;
  const lp = lpRaw === undefined || lpRaw === null || lpRaw === "" ? null : Number(lpRaw);
  const start = Number(raw.end_time);
  return {
    key: raw.battle_id ? String(raw.battle_id) : `row-${rowSeq++}`,
    season: raw.set_name || "",
    mode: raw.game_match_type_name || "",
    ranking,
    lpDelta: lp !== null && Number.isFinite(lp) ? lp : null,
    startTime: Number.isFinite(start) ? start : null,
    units: (self?.piece_list ?? [])
      .filter((unit) => unit?.hero_name)
      .map((unit) => ({ name: String(unit.hero_name), star: Number(unit.star_num) || 1 })),
  };
}

async function expireSession(): Promise<void> {
  loginGeneration += 1;
  session.set(null);
  binding.set(null);
  profile.set(null);
  profileStage.set("logged-out");
  qrState.set("idle");
  qrImage.set(null);
  loginError.set("登录已失效，请重新扫码登录。");
  await clearStoredSession();
  await clearStoredBinding();
}

async function freshSession(): Promise<ZmSession> {
  const current = session();
  if (!current) throw new ZmError("expired", "登录已失效，请重新扫码登录。");
  const next = await refreshSession(current);
  if (next !== current) {
    session.set(next);
    await saveStoredSession(next);
  }
  return next;
}

export async function initProfile(): Promise<void> {
  const storedSession = await loadStoredSession();
  if (!storedSession) {
    profileStage.set("logged-out");
    return;
  }
  session.set(storedSession);
  const storedBinding = await loadStoredBinding();
  if (storedBinding) {
    binding.set(storedBinding);
    profileStage.set("ready");
  } else {
    profileStage.set("need-bind");
  }
}

export async function loadProfile(): Promise<void> {
  const currentBinding = binding();
  if (!currentBinding) return;
  profileStage.set("loading");
  profileError.set("");
  loginError.set("");
  try {
    const current = await freshSession();
    const cookie = sessionCookie(current);
    const [basic, stat, firstPage] = await Promise.all([
      apiBasicInfo(cookie, currentBinding.scene),
      apiBattleStat(cookie, currentBinding.scene),
      apiBattleList(cookie, currentBinding.scene),
    ]);
    const raw = [...(firstPage.battle_list ?? [])];
    let baton = firstPage.next_baton;
    for (let page = 1; baton && page < 2; page++) {
      const nextPage: ZmBattlePage = await apiBattleList(cookie, currentBinding.scene, baton);
      raw.push(...(nextPage.battle_list ?? []));
      if (!nextPage.next_baton || nextPage.next_baton === baton) break;
      baton = nextPage.next_baton;
    }
    const battles = raw
      .map(toBattleRow)
      .filter((row): row is ZmBattleRow => row !== null)
      .slice(0, 35);
    profile.set({ basic, stat, battles, updatedAt: Date.now() });
    profileStage.set("ready");
  } catch (error) {
    if (error instanceof ZmError && error.code === "expired") {
      await expireSession();
      return;
    }
    profileError.set(messageOf(error));
    profileStage.set("error");
  }
}

async function afterLogin(zmSession: ZmSession): Promise<void> {
  session.set(zmSession);
  await saveStoredSession(zmSession);
  profileStage.set("loading");
  profileError.set("");
  try {
    const card = await apiGetCard(sessionCookie(zmSession), zmSession.user_id);
    const bound = bindingFromCard(card, zmSession.user_id);
    if (bound) {
      binding.set(bound);
      await saveStoredBinding(bound);
      await loadProfile();
    } else {
      qrState.set("idle");
      qrImage.set(null);
      profileStage.set("need-bind");
    }
  } catch (error) {
    qrState.set("idle");
    qrImage.set(null);
    if (error instanceof ZmError && error.code === "expired") {
      await expireSession();
    } else {
      profileError.set(messageOf(error));
      profileStage.set("need-bind");
    }
  }
}

export async function startQrLogin(): Promise<void> {
  const generation = ++loginGeneration;
  loginError.set("");
  profileError.set("");
  profileStage.set("logged-out");
  qrState.set("requesting");
  qrImage.set(null);
  try {
    let qr = await requestWxQr();
    if (generation !== loginGeneration) return;
    qrImage.set(qr.image);
    qrState.set("waiting");
    let last: number | null = null;
    let failures = 0;
    const deadline = Date.now() + 5 * 60 * 1000;
    while (generation === loginGeneration && Date.now() < deadline) {
      const result = await pollWxQr(qr.uuid, last);
      if (generation !== loginGeneration) return;
      if (result.errcode === null) {
        failures += 1;
        if (failures >= 8) throw new Error("login network");
      } else {
        failures = 0;
      }
      if (result.errcode === 405 && result.code) {
        qrState.set("exchanging");
        const account = await exchangeWxCode(result.code);
        if (generation !== loginGeneration) return;
        await afterLogin(account);
        return;
      }
      if (result.errcode === 403) {
        qrState.set("cancelled");
        return;
      }
      if (result.errcode === 500) {
        qrState.set("idle");
        loginError.set("登录服务暂时不可用，请稍后重试。");
        return;
      }
      if (result.errcode === 402) {
        qr = await requestWxQr();
        if (generation !== loginGeneration) return;
        qrImage.set(qr.image);
        qrState.set("waiting");
        last = null;
        continue;
      }
      if (result.errcode === 404) {
        if (last !== 404) qrState.set("scanned");
        last = 404;
      } else if (result.errcode === 408) {
        last = null;
      }
      await wait(500);
    }
    if (loginGeneration === generation) qrState.set("expired");
  } catch (error) {
    if (generation !== loginGeneration) return;
    qrState.set("idle");
    qrImage.set(null);
    loginError.set(error instanceof ZmError ? error.message : "请检查网络连接后重试。");
  }
}

export function cancelLogin(): void {
  loginGeneration += 1;
  qrState.set("idle");
  qrImage.set(null);
  loginError.set("");
}

export async function searchBind(keyword: string): Promise<void> {
  const query = keyword.trim();
  if (!query) return;
  bindLoading.set(true);
  bindError.set("");
  try {
    const current = await freshSession();
    let users = await apiSearchUsers(sessionCookie(current), query);
    if (users.length === 0) {
      users = await apiSearchUsers(sessionCookie(current), query, "jgame");
    }
    bindCandidates.set(users);
    if (users.length === 0) bindError.set("没有找到匹配的账号。");
  } catch (error) {
    if (error instanceof ZmError && error.code === "expired") {
      await expireSession();
      return;
    }
    bindError.set(messageOf(error));
  } finally {
    bindLoading.set(false);
  }
}

export async function chooseBind(user: ZmUser): Promise<void> {
  bindLoading.set(true);
  bindError.set("");
  try {
    const current = await freshSession();
    const card = await apiGetCard(sessionCookie(current), user.userId);
    if (!card) {
      bindError.set("这个账号没有金铲铲角色。");
      return;
    }
    const bound = bindingFromCard(card, user.userId, user.userAppNum);
    if (!bound) {
      bindError.set("没有读取到角色资料，请换一个账号。");
      return;
    }
    binding.set(bound);
    await saveStoredBinding(bound);
    bindCandidates.set([]);
    bindKeyword.set("");
    await loadProfile();
  } catch (error) {
    if (error instanceof ZmError && error.code === "expired") {
      await expireSession();
      return;
    }
    bindError.set(messageOf(error));
  } finally {
    bindLoading.set(false);
  }
}

export async function changeBinding(): Promise<void> {
  bindError.set("");
  bindCandidates.set([]);
  bindKeyword.set("");
  binding.set(null);
  profile.set(null);
  await clearStoredBinding();
  profileStage.set("need-bind");
}

export async function logout(): Promise<void> {
  loginGeneration += 1;
  session.set(null);
  binding.set(null);
  profile.set(null);
  profileStage.set("logged-out");
  qrState.set("idle");
  qrImage.set(null);
  loginError.set("");
  profileError.set("");
  bindCandidates.set([]);
  bindError.set("");
  bindKeyword.set("");
  await clearStoredSession();
  await clearStoredBinding();
}
