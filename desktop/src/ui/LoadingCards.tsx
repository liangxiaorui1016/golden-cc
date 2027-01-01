/** 列表/表格首次加载的骨架：保持与真实卡片接近的轮廓。 */
import { View } from "nsh";
import { Skeleton } from "nsh-ui";

export function LoadingCards(props: { count?: number; class?: string }) {
  const items = [0, 1, 2, 3];
  return (
    <View class={`flex-row flex-wrap gap-4 px-6 pb-6 ${props.class ?? ""}`}>
      <Each of={items} key={(index) => index}>
        {() => (
          <View class="min-w-[420px] flex-1 gap-3 rounded-2xl border border-border bg-card p-4">
            <View class="flex-row items-center gap-3">
              <Skeleton class="size-9 rounded-lg" />
              <View class="flex-1 gap-2">
                <Skeleton class="h-4 w-36 rounded" />
                <Skeleton class="h-3 w-52 rounded" />
              </View>
              <Skeleton class="h-7 w-16 rounded-full" />
            </View>
            <View class="flex-row gap-2">
              <Skeleton class="size-11 rounded-xl" />
              <Skeleton class="size-11 rounded-xl" />
              <Skeleton class="size-11 rounded-xl" />
              <Skeleton class="size-11 rounded-xl" />
              <Skeleton class="size-11 rounded-xl" />
            </View>
            <Skeleton class="h-3 w-full rounded" />
          </View>
        )}
      </Each>
    </View>
  );
}

export function LoadingRows(props: { count?: number; class?: string }) {
  const items = [0, 1, 2, 3, 4];
  return (
    <View
      class={`mx-6 mb-6 overflow-hidden rounded-2xl border border-border bg-card px-4 ${props.class ?? ""}`}
    >
      <Each of={items} key={(index) => index}>
        {(index) => (
          <View
            class={
              index() < items.length - 1
                ? "flex-row items-center gap-3 border-b border-border py-3"
                : "flex-row items-center gap-3 py-3"
            }
          >
            <Skeleton class="size-8 rounded-full" />
            <Skeleton class="h-4 w-32 rounded" />
            <Skeleton class="h-4 flex-1 rounded" />
          </View>
        )}
      </Each>
    </View>
  );
}
