/** 页面进入：轻微淡入（180ms ease-out），不改变布局；系统要求减少动态效果时直接到位。 */
import { createMotion, motions, View, type JSX } from "nsh";

export function PageEnter(props: { children?: JSX.Element; class?: string }) {
  const motion = createMotion({ enter: { ...motions.fadeIn, duration: 180 } });
  return (
    <View class={`min-h-0 min-w-0 flex-1 ${props.class ?? ""}`} style={motion.style}>
      {props.children}
    </View>
  );
}
