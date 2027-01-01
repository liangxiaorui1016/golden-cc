import { mount, View } from "nsh";
import { loadFavorites } from "./src/favorites";
import { OverlayPage } from "./src/pages/OverlayPage";

void loadFavorites();

mount(() => (
  <View class="h-full w-full flex-col bg-background">
    <View class="h-10 flex-none" />
    <View class="min-h-0 min-w-0 flex-1 flex-row">
      <View class="w-52 flex-none" />
      <View class="min-h-0 min-w-0 flex-1 flex-col">
        <OverlayPage />
      </View>
    </View>
  </View>
));
