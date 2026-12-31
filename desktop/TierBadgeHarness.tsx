import { mount, View } from "nsh";
import { TierBadge } from "./src/components/TierBadge";
import { CompCard } from "./src/components/CompCard";
import { compA, compNull, compS } from "./test-fixtures";

mount(() => (
  <View class="flex-1 gap-6 bg-background p-6">
    <View class="flex-row items-center gap-5">
      <TierBadge tier="S" size={54} />
      <TierBadge tier="A" size={54} />
      <TierBadge tier="B" size={54} />
      <TierBadge tier="C" size={54} />
      <TierBadge tier="D" size={54} />
      <TierBadge tier={null} size={54} />
    </View>
    <View class="flex-row items-center gap-4">
      <TierBadge tier="S" />
      <TierBadge tier="a" />
      <TierBadge tier="B" size={30} />
      <TierBadge tier="C" size={30} />
      <TierBadge tier="D" size={30} />
      <TierBadge tier="" />
      <TierBadge tier="X" />
    </View>
    <View class="flex-row items-center gap-4">
      <CompCard comp={compS} season={null} onOpen={() => {}} />
      <CompCard comp={compA} season={null} onOpen={() => {}} />
      <CompCard comp={compNull} season={null} onOpen={() => {}} />
    </View>
  </View>
));
