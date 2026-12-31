/** 我的数据：微信扫码登录、绑定角色、个人资料与近期对局图表。 */
import { computed, effect, Image, resource, Scroll, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Icon,
  Input,
  Spinner,
  Tooltip,
} from "nsh-ui";
import { loadOfficialSeason } from "../data/official";
import type { OfficialSeason } from "../data/types";
import {
  bindCandidates,
  bindError,
  bindKeyword,
  bindLoading,
  binding,
  cancelLogin,
  changeBinding,
  chooseBind,
  loadProfile,
  loginError,
  logout,
  profile,
  profileError,
  profileStage,
  qrImage,
  qrState,
  searchBind,
  session,
  startQrLogin,
  type ZmBattleRow,
  type ZmProfile,
} from "../profile";
import { firstChar, formatDelta, formatInt, formatPercent } from "../format";
import { DistributionBars } from "../components/DistributionBars";
import { HeroPortrait } from "../components/HeroPortrait";
import { EmptyHint } from "../ui/EmptyHint";
import { StatStrip } from "../ui/StatStrip";
import { Panel, SectionHeader } from "../ui/Panel";
import { PageHeader } from "../ui/PageHeader";
import { PageEnter } from "../ui/PageEnter";

function rankBg(rank: number): string {
  switch (rank) {
    case 1: return "bg-rank-1";
    case 2: return "bg-rank-2";
    case 3: return "bg-rank-3";
    case 4: return "bg-rank-4";
    case 5: return "bg-rank-5";
    case 6: return "bg-rank-6";
    case 7: return "bg-rank-7";
    default: return "bg-rank-8";
  }
}

function battleDate(seconds: number | null): string {
  if (!seconds) return "—";
  const date = new Date(seconds * 1000);
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function heroMeta(season: OfficialSeason | null, name: string): { picture?: string; price?: number } {
  if (!season) return {};
  for (const entry of Object.values(season.heroes)) {
    if (entry.name !== name) continue;
    const price = Number(entry["price"] ?? 0);
    return {
      picture: entry.picture || entry.icon,
      price: price > 0 && price <= 5 ? price : undefined,
    };
  }
  return {};
}

function PersonalRateBars(props: { top4Rate?: number | null; firstRate?: number | null }) {
  const rows = () => [
    { key: "top4", label: "前四率", value: props.top4Rate, tone: "bg-chart-1" },
    { key: "first", label: "吃鸡率", value: props.firstRate, tone: "bg-chart-2" },
  ];
  const clamp = (value: number | null | undefined) =>
    value === null || value === undefined || Number.isNaN(value) ? 0 : Math.max(0, Math.min(100, value));
  return (
    <View class="gap-2">
      <Each of={rows()} key={(row) => row.key}>
        {(row) => (
          <View class="flex-row items-center gap-2">
            <Text class="w-14 flex-none text-xs text-muted-foreground">{row().label}</Text>
            <View class="h-3 min-w-0 flex-1 overflow-hidden rounded-full bg-muted">
              <View
                class={`h-full rounded-full ${row().tone}`}
                style={{ width: `${clamp(row().value).toFixed(1)}%` as `${number}%` }}
              />
            </View>
            <Text class="w-14 flex-none text-right text-xs tabular-nums text-foreground">
              {formatPercent(row().value)}
            </Text>
          </View>
        )}
      </Each>
    </View>
  );
}

function PlacementBars(props: { battles: ZmBattleRow[] }) {
  const recent = () => [...props.battles].slice(0, 24).reverse();
  return (
    <If when={recent().length > 0} else={<Text class="text-sm text-muted-foreground">暂无对局</Text>}>
      <View class="gap-2">
        <View class="h-28 flex-row items-end gap-1 border-b border-border pb-1">
          <Each of={recent()} key={(battle) => battle.key}>
            {(battle) => (
              <View class="min-w-0 flex-1 items-center justify-end gap-1">
                <View
                  class={`w-3/4 rounded-t-md ${rankBg(battle().ranking)}`}
                  style={{ height: Math.max(6, (9 - battle().ranking) * 9) }}
                />
                <Text class="text-xs tabular-nums text-muted-foreground">{battle().ranking}</Text>
              </View>
            )}
          </Each>
        </View>
        <Text class="text-xs text-muted-foreground">由早到晚 · 柱越高名次越好 · 数字为名次</Text>
      </View>
    </If>
  );
}

function HeroUsage(props: { battles: ZmBattleRow[]; season: OfficialSeason | null }) {
  const usage = () => {
    const map = new Map<string, { name: string; games: number; top4: number }>();
    for (const battle of props.battles) {
      for (const name of new Set(battle.units.map((unit) => unit.name))) {
        const item = map.get(name) ?? { name, games: 0, top4: 0 };
        item.games += 1;
        if (battle.ranking <= 4) item.top4 += 1;
        map.set(name, item);
      }
    }
    return [...map.values()].sort((a, b) => b.games - a.games || b.top4 - a.top4).slice(0, 10);
  };
  const max = () => Math.max(1, ...usage().map((item) => item.games));
  return (
    <If when={usage().length > 0} else={<Text class="text-sm text-muted-foreground">暂无英雄记录</Text>}>
      <View class="flex-row flex-wrap gap-3">
        <Each of={usage()} key={(item) => item.name}>
          {(hero) => (
            <View class="w-20 items-center gap-1">
              <HeroPortrait
                name={hero().name}
                picture={heroMeta(props.season, hero().name).picture}
                price={heroMeta(props.season, hero().name).price}
                size={46}
              />
              <Text class="w-full truncate text-center text-xs text-foreground">{hero().name}</Text>
              <View class="h-1 w-full overflow-hidden rounded-full bg-muted">
                <View
                  class="h-full rounded-full bg-chart-1"
                  style={{
                    width: `${Math.max(6, Math.min(100, (hero().games / max()) * 100)).toFixed(0)}%` as `${number}%`,
                  }}
                />
              </View>
              <Text class="text-xs tabular-nums text-muted-foreground">{hero().games} 次</Text>
            </View>
          )}
        </Each>
      </View>
    </If>
  );
}

function ProfileDashboard(props: { data: ZmProfile; gameNickName: string; areaName: string }) {
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));
  const season = () => seasonRes() ?? null;
  const basic = () => props.data.basic;
  const stat = () => props.data.stat;
  const battles = () => props.data.battles;
  const total = () => Number(stat().stat_list?.total ?? 0);
  const top1 = () => Number(stat().stat_list?.top1 ?? 0);
  const top4 = () => Number(stat().stat_list?.top4 ?? 0);
  const top4Rate = () => (total() > 0 ? (top4() / total()) * 100 : null);
  const firstRate = () => (total() > 0 ? (top1() / total()) * 100 : null);
  const distribution = computed(() => {
    const counts = new Map<number, number>();
    for (const battle of battles()) counts.set(battle.ranking, (counts.get(battle.ranking) ?? 0) + 1);
    return [1, 2, 3, 4, 5, 6, 7, 8].map((ranking) => ({ ranking, count: counts.get(ranking) ?? 0 }));
  });
  const nickname = () => basic().nickname || props.gameNickName || "我的角色";
  const subtitle = () =>
    [basic().area_name || props.areaName, basic().level ? `Lv${basic().level}` : "", basic().tier]
      .filter(Boolean)
      .join(" · ");
  const rankTitle = () => stat().game_rank?.full_rank_title || basic().tier || "";

  return (
    <View class="min-h-0 min-w-0 flex-1">
      <PageHeader
        title="我的数据"
        actions={
          <View class="flex-row items-center gap-2">
            <Button variant="ghost" size="sm" loading={profileStage() === "loading"} onPress={loadProfile}>
              刷新
            </Button>
            <Button variant="ghost" size="sm" onPress={changeBinding}>更换角色</Button>
            <Button variant="ghost" size="sm" onPress={logout}>退出登录</Button>
          </View>
        }
      />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <Panel class="gap-4 p-5">
          <View class="flex-row items-center gap-5">
            <View class="size-16 flex-none items-center justify-center overflow-hidden rounded-full border border-border bg-muted">
              <If
                when={basic().icon_url}
                else={<Text class="text-lg font-semibold text-muted-foreground">{firstChar(nickname())}</Text>}
              >
                {(src) => <Image src={src()} accessible={false} class="h-full w-full" />}
              </If>
            </View>
            <View class="min-w-0 flex-1 gap-1">
              <Text role="header" class="truncate text-xl font-semibold tracking-tight text-foreground">
                {nickname()}
              </Text>
              <Text class="truncate text-sm text-muted-foreground">{subtitle()}</Text>
              <If when={rankTitle()}>
                <Text class="truncate text-sm font-medium text-gold">{rankTitle()}</Text>
              </If>
            </View>
            <If when={stat().game_rank?.rank_url}>
              {(src) => (
                <View class="size-16 flex-none items-center justify-center overflow-hidden rounded-2xl bg-background">
                  <Image src={src()} accessible={false} class="size-14" />
                </View>
              )}
            </If>
          </View>
          <If when={(basic().achievements ?? []).length > 0}>
            <View class="flex-row flex-wrap items-center gap-2 border-t border-border pt-3">
              <Text class="pr-1 text-xs text-muted-foreground">成就</Text>
              <Each of={basic().achievements ?? []} key={(item, index) => `${item.id ?? item.name ?? "ach"}-${index}`}>
                {(achievement) => (
                  <View tooltip={<Tooltip>{achievement().name || "成就"}</Tooltip>}>
                    <View class="size-9 items-center justify-center overflow-hidden rounded-lg bg-background">
                      <If
                        when={achievement().icon}
                        else={
                          <Text class="text-xs font-semibold text-muted-foreground">
                            {firstChar(achievement().name ?? "成")}
                          </Text>
                        }
                      >
                        {(src) => <Image src={src()} accessible={false} class="h-full w-full" />}
                      </If>
                    </View>
                  </View>
                )}
              </Each>
            </View>
          </If>
        </Panel>

        <StatStrip
          items={[
            { label: "总场次", value: formatInt(total()) },
            { label: "吃鸡", value: formatInt(top1()) },
            { label: "前四", value: formatInt(top4()) },
            { label: "前四率", value: formatPercent(top4Rate()) },
            { label: "吃鸡率", value: formatPercent(firstRate()) },
          ]}
        />

        <If when={battles().length > 0} else={<EmptyHint text="最近没有可见的对局。" />}>
          <View class="flex-row flex-wrap gap-4">
            <Panel class="min-w-[340px] flex-1 gap-3 p-4">
              <SectionHeader title="名次分布" hint={`近 ${battles().length} 局`} />
              <DistributionBars entries={distribution()} sampleCount={battles().length} />
            </Panel>
            <Panel class="min-w-[340px] flex-1 gap-3 p-4">
              <SectionHeader title="最近对局" hint="由早到晚" />
              <PlacementBars battles={battles()} />
            </Panel>
          </View>
          <View class="flex-row flex-wrap items-start gap-4">
            <Panel class="min-w-[380px] flex-1 gap-3 p-4">
              <SectionHeader title="常用英雄" hint="按出场次数" />
              <HeroUsage battles={battles()} season={season()} />
            </Panel>
            <Panel class="min-w-[300px] flex-1 gap-3 p-4">
              <SectionHeader title="胜率" hint="按当前赛季场次" />
              <PersonalRateBars top4Rate={top4Rate()} firstRate={firstRate()} />
            </Panel>
          </View>
          <Panel class="gap-2 p-4">
            <SectionHeader title="近期对局" hint={`显示最近 ${Math.min(10, battles().length)} 局`} />
            <Each of={battles().slice(0, 10)} key={(battle) => battle.key}>
              {(battle) => (
                <View class="flex-row items-center gap-3 border-b border-border py-2">
                  <View class="size-7 flex-none items-center justify-center rounded-md border border-border bg-muted">
                    <Text class="text-xs font-semibold tabular-nums text-foreground">{battle().ranking}</Text>
                  </View>
                  <View class="w-28 flex-none gap-0.5">
                    <Text class="text-xs text-muted-foreground">{battleDate(battle().startTime)}</Text>
                    <Text class="truncate text-xs text-muted-foreground">{battle().mode || "—"}</Text>
                  </View>
                  <View class="min-w-0 flex-1 flex-row items-center gap-1 overflow-hidden">
                    <If
                      when={battle().units.length > 0}
                      else={<Text class="text-xs text-muted-foreground">无记录</Text>}
                    >
                      <Each of={battle().units.slice(0, 7)} key={(unit, index) => `${unit.name}-${index}`}>
                        {(unit) => (
                          <HeroPortrait
                            name={unit().name}
                            picture={heroMeta(season(), unit().name).picture}
                            price={heroMeta(season(), unit().name).price}
                            star={unit().star}
                            size={26}
                          />
                        )}
                      </Each>
                    </If>
                  </View>
                  <Text
                    class={`w-12 flex-none text-right text-xs tabular-nums ${
                      (battle().lpDelta ?? 0) > 0 ? "text-up" : (battle().lpDelta ?? 0) < 0 ? "text-down" : "text-muted-foreground"
                    }`}
                  >
                    {formatDelta(battle().lpDelta, 0)}
                  </Text>
                </View>
              )}
            </Each>
          </Panel>
        </If>
      </Scroll>
    </View>
  );
}

function LoginCard() {
  const showQr = () => qrState() === "waiting" || qrState() === "scanned" || qrState() === "exchanging";
  const hint = () =>
    qrState() === "scanned"
      ? "已扫码，请在手机上确认登录"
      : qrState() === "exchanging"
        ? "正在登录…"
        : "请使用微信扫描二维码";
  return (
    <Panel class="w-[420px] items-center gap-4 p-6">
      <View class="items-center gap-2">
        <View class="size-12 items-center justify-center rounded-2xl bg-background">
          <Icon name="user" size="md" class="text-foreground" />
        </View>
        <Text class="text-base font-semibold text-foreground">微信扫码登录</Text>
        <Text class="text-center text-sm text-muted-foreground">
          登录后查看个人段位、场次与近期对局图表。
        </Text>
      </View>
      <If when={showQr()}>
        <If when={qrImage()}>
          {(src) => (
            <View class="rounded-2xl border border-border bg-background p-2">
              <Image src={src()} accessible={false} class="size-52" />
            </View>
          )}
        </If>
        <Text class="text-sm text-muted-foreground">{hint()}</Text>
        <If when={qrState() !== "exchanging"}>
          <View class="flex-row items-center gap-2">
            <Button variant="outline" size="sm" onPress={startQrLogin}>刷新二维码</Button>
            <Button variant="ghost" size="sm" onPress={cancelLogin}>取消</Button>
          </View>
        </If>
      </If>
      <If when={qrState() === "requesting"}>
        <Spinner size="lg" />
        <Text class="text-sm text-muted-foreground">正在获取二维码…</Text>
      </If>
      <If when={qrState() === "idle" || qrState() === "expired" || qrState() === "cancelled"}>
        <Button onPress={startQrLogin}>{qrState() === "idle" ? "微信扫码登录" : "重新获取二维码"}</Button>
      </If>
      <If when={loginError()}>
        <Text class="text-sm text-down">{loginError()}</Text>
      </If>
    </Panel>
  );
}

function BindCard() {
  return (
    <View class="min-h-0 min-w-0 flex-1">
      <PageHeader
        title="绑定角色"
        eyebrow="我的数据"
        subtitle="输入账号 ID 或完整游戏昵称。"
        actions={
          <Button variant="ghost" size="sm" onPress={logout}>退出登录</Button>
        }
      />
      <View class="px-6 pb-6">
        <Panel class="max-w-2xl gap-3 p-4">
          <If when={profileError()}>
            <Text class="text-sm text-down">{profileError()}</Text>
          </If>
          <View class="flex-row items-center gap-2">
            <View class="min-w-48 flex-1">
              <Input
                size="sm"
                placeholder="账号 ID 或完整游戏昵称"
                accessibilityLabel="搜索账号"
                value={bindKeyword()}
                onChange={({ value }) => bindKeyword.set(value)}
              />
            </View>
            <Button variant="outline" size="sm" loading={bindLoading()} onPress={() => searchBind(bindKeyword())}>
              搜索
            </Button>
          </View>
          <If when={bindError()}>
            <Text class="text-sm text-down">{bindError()}</Text>
          </If>
          <If when={bindCandidates().length > 0}>
            <View class="gap-2">
              <Each of={bindCandidates()} key={(user) => user.userId}>
                {(user) => (
                  <Button
                    variant="ghost"
                    size="sm"
                    accessibilityLabel={`选择${user().userName || user().userId}`}
                    onPress={() => chooseBind(user())}
                    class="h-auto w-full flex-row items-center justify-start gap-3 rounded-lg bg-background px-3 py-2 text-left"
                  >
                    <View class="min-w-0 flex-1 gap-0.5">
                      <Text class="truncate text-sm font-medium text-foreground">
                        {user().userName || user().userId}
                      </Text>
                      <Text class="truncate text-xs text-muted-foreground">
                        {user().userDesc || (user().userAppNum ? `ID ${user().userAppNum}` : "")}
                      </Text>
                    </View>
                    <Icon name="chevron-right" size="xs" class="text-muted-foreground" />
                  </Button>
                )}
              </Each>
            </View>
          </If>
        </Panel>
      </View>
    </View>
  );
}

export function ProfilePage() {
  effect(() => {
    if (profileStage() === "ready" && !profile() && session() && binding()) {
      void loadProfile();
    }
  });
  return (
    <PageEnter>
      <If when={!session()}>
        <PageHeader title="登录" eyebrow="我的数据" />
        <View class="flex-1 items-center justify-center px-6 pb-6">
          <LoginCard />
        </View>
      </If>
      <If when={session() && profileStage() === "need-bind"}>
        <BindCard />
      </If>
      <If when={session() && profileStage() === "loading"}>
        <View class="flex-1 items-center justify-center gap-3" accessibilityLabel="个人数据加载中" accessibilityState={{ busy: true }}>
          <Spinner size="lg" />
          <Text class="text-sm text-muted-foreground">正在读取个人数据…</Text>
        </View>
      </If>
      <If when={session() && profileStage() === "error"}>
        <PageHeader title="我的数据" eyebrow="加载失败" />
        <View class="px-6 pb-6">
          <Alert variant="destructive" icon="octagon-x">
            <AlertTitle>个人数据加载失败</AlertTitle>
            <AlertDescription>{profileError()}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={loadProfile}>重试</Button>
            </AlertAction>
          </Alert>
          <View class="pt-3">
            <Button variant="ghost" size="sm" onPress={logout}>退出登录</Button>
          </View>
        </View>
      </If>
      <If when={session() && profileStage() === "ready" && !!profile()}>
        <ProfileDashboard
          data={profile()!}
          gameNickName={binding()?.gameNickName ?? ""}
          areaName={binding()?.areaName ?? ""}
        />
      </If>
    </PageEnter>
  );
}
