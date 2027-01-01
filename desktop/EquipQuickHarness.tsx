import { mount, View } from "nsh";
import { EquipQuickPage } from "./src/pages/EquipQuickPage";

mount(() => (
  <View class="min-h-0 min-w-0 flex-1 flex-col bg-background">
    <View class="h-10 flex-none" />
    <View class="min-h-0 min-w-0 flex-1 flex-row">
      <View class="w-52 flex-none" />
      <View class="min-h-0 min-w-0 flex-1 flex-col">
        <EquipQuickPage />
      </View>
    </View>
  </View>
));
