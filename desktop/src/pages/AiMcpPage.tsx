/** AI MCP：游戏美术分组 + 复制配置 / 查看配置弹窗。 */
import { Clipboard, Image, resource, Scroll, signal, Text, View } from "nsh";
import {
  Button,
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  toast,
} from "nsh-ui";
import {
  activePlatform,
  platformMcpConfig,
  platformMcpGroups,
  platformMcpName,
  platformMcpService,
  platformMcpSummary,
  platformMcpToolCount,
  platformSeasonData,
} from "../data/platform";
import { AiArtIcon } from "../components/AiArtIcon";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import logo from "../../assets/jcc-logo.png";
import { PageEnter } from "../ui/PageEnter";

export function AiMcpPage() {
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) => platformSeasonData(signal));
  const season = () => seasonRes() ?? null;
  const configOpen = signal(false);
  const groups = () => platformMcpGroups();
  const copy = async () => {
    try {
      const result = await Clipboard.writeText(platformMcpConfig());
      toast(result === "failed" ? "复制失败，请手动选择配置" : "已复制 MCP 配置");
    } catch {
      toast("复制失败，请手动选择配置");
    }
  };
  return (
    <PageEnter>
      <PageHeader
        title="MCP"
        eyebrow="AI · 工具"
        subtitle={`${platformMcpService()} 服务 · ${platformMcpToolCount()} 个工具`}
      />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <Panel class="flex-row flex-wrap items-center gap-4 p-5">
          <Image src={logo} accessible={false} class="h-16 w-16 flex-none object-contain" />
          <View class="min-w-[200px] flex-1 gap-1">
            <Text class="text-lg font-semibold text-foreground">{platformMcpName()}</Text>
            <Text class="text-sm text-muted-foreground">{platformMcpSummary()}</Text>
          </View>
          <View class="flex-row items-center gap-2">
            <Button
              variant="ghost"
              size="sm"
              icon="eye"
              accessibilityLabel="查看 MCP 配置"
              onPress={() => configOpen.set(true)}
            >
              查看配置
            </Button>
            <Button size="sm" icon="copy" accessibilityLabel="复制 MCP 配置" onPress={copy}>
              复制配置
            </Button>
          </View>
        </Panel>
        <View class="flex-row flex-wrap gap-4">
          <Each of={groups()} key={(group) => group.id}>
            {(group) => (
              <Panel class="min-w-[260px] flex-1 flex-row items-center gap-3 p-4">
                <AiArtIcon art={group().art} season={season()} size={52} />
                <View class="min-w-0 flex-1 gap-0.5">
                  <Text class="truncate text-sm font-semibold text-foreground">{group().name}</Text>
                  <Text class="truncate text-xs text-muted-foreground">{group().summary}</Text>
                </View>
                <View class="items-end gap-0.5">
                  <Text class="text-lg font-semibold tabular-nums text-foreground">{group().tools.length}</Text>
                  <Text class="text-xs text-muted-foreground">工具</Text>
                </View>
              </Panel>
            )}
          </Each>
        </View>
        <Panel class="gap-2 p-4">
          <Text class="text-sm font-semibold text-foreground">接入方式</Text>
          <Text class="max-w-2xl text-[15px] leading-6 text-muted-foreground">
            复制配置 → 粘贴到 AI 客户端的 MCP 设置 → 重启会话即可使用。
          </Text>
        </Panel>
      </Scroll>

      <Dialog open={configOpen()} onOpenChange={({ open }) => configOpen.set(open)}>
        <DialogContent class="max-w-xl">
          <DialogHeader>
            <DialogTitle>MCP 接入配置</DialogTitle>
            <DialogDescription>把这段配置粘贴到支持 MCP 的 AI 客户端。</DialogDescription>
          </DialogHeader>
          <View selectable class="rounded-lg border border-border bg-background px-3 py-2">
            <Text class="font-mono text-xs leading-relaxed text-card-foreground">{platformMcpConfig()}</Text>
          </View>
          <DialogFooter>
            <DialogClose>关闭</DialogClose>
            <Button icon="copy" onPress={copy}>
              复制配置
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </PageEnter>
  );
}
