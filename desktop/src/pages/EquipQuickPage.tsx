import { resource, View } from "nsh";
import { Alert, AlertAction, AlertDescription, AlertTitle, Button, Skeleton } from "nsh-ui";
import { loadOfficialSeason } from "../data/official";
import { EquipQuickView } from "../components/equipQuick/EquipQuickView";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { errorText } from "../ui/errorText";

export function EquipQuickPage() {
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));
  const loading = () => {
    const state = seasonRes.state();
    return state === "unresolved" || state === "pending";
  };
  return (
    <PageEnter>
      <PageHeader title="装备速查" eyebrow="工具" />
      <If when={loading()}>
        <View class="min-h-0 flex-1 items-center justify-center px-6 pb-6">
          <Skeleton class="rounded-2xl" style={{ width: 460, height: 460 }} />
        </View>
      </If>
      <If when={seasonRes.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4">
            <AlertTitle>装备数据加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => seasonRes.refetch()}>
                重试
              </Button>
            </AlertAction>
          </Alert>
        )}
      </If>
      <If when={!loading() ? seasonRes() : null}>
        {(season) => <EquipQuickView season={season()} />}
      </If>
    </PageEnter>
  );
}
