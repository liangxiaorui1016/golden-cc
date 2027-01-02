import { resource, signal, View } from "nsh";
import { Alert, AlertAction, AlertDescription, AlertTitle, Button, Skeleton } from "nsh-ui";
import { activePlatform, platformSeasonData } from "../data/platform";
import { EquipQuickView } from "../components/equipQuick/EquipQuickView";
import { BLOCK_GAP, COLUMN_GAP, RESULT_HEIGHT, matrixCellSize, matrixWidth } from "../components/equipQuick/layout";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { errorText } from "../ui/errorText";

const SKELETON_SLOTS = 10;
const SKELETON_CARDS = Array.from({ length: 6 }, (_, index) => index);

function EquipQuickSkeleton() {
  const rowWidth = signal(0);
  const rowHeight = signal(0);
  const cell = () => matrixCellSize(rowWidth(), rowHeight(), SKELETON_SLOTS);
  return (
    <View
      testID="equip-skeleton"
      class="min-h-0 min-w-0 flex-1 flex-row px-6 pt-1 pb-6"
      style={{ gap: COLUMN_GAP }}
      onLayout={(event) => {
        rowWidth.set(event.bounds.size.width);
        rowHeight.set(event.bounds.size.height);
      }}
    >
      <View
        class="min-h-0 flex-none flex-col"
        style={{ width: matrixWidth(cell(), SKELETON_SLOTS), gap: BLOCK_GAP }}
      >
        <Skeleton class="min-h-0 flex-1 rounded-2xl" />
        <Skeleton class="flex-none rounded-2xl" style={{ height: RESULT_HEIGHT }} />
      </View>
      <View class="min-h-0 min-w-0 flex-1 flex-col gap-3">
        <Skeleton class="h-8 flex-none rounded-lg" />
        <Skeleton class="h-8 flex-none rounded-lg" />
        <View class="min-h-0 min-w-0 flex-1" style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 10 }}>
          <Each of={SKELETON_CARDS} key={(index) => `skeleton-card-${index}`}>
            {() => <Skeleton class="h-24 min-w-0 rounded-2xl" />}
          </Each>
        </View>
      </View>
    </View>
  );
}

export function EquipQuickPage() {
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) => platformSeasonData(signal));
  const loading = () => {
    const state = seasonRes.state();
    return state === "unresolved" || state === "pending";
  };
  return (
    <PageEnter>
      <PageHeader title="装备速查" eyebrow="工具" />
      <If when={loading()}>
        <EquipQuickSkeleton />
      </If>
      <If when={seasonRes.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4 w-auto">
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
