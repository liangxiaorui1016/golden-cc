import { mount, View } from "nsh";
import { loadFavorites } from "./src/favorites";
import { OverlayPage } from "./src/pages/OverlayPage";

void loadFavorites();

mount(() => (
  <View class="h-full w-full flex-col bg-background">
    <OverlayPage />
  </View>
));
