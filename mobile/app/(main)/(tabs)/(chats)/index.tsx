import { Stack } from "expo-router";
import { Platform, StyleSheet, Text, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { t, useLanguage } from "../../../../src/i18n";
import { ChatsScreen } from "../../../../src/ui/ChatsScreen";
import { toggleSidebar, useWide } from "../../../../src/ui/layout";
import { Pressable } from "../../../../src/ui/Pressable";
import { Symbol } from "../../../../src/ui/Symbol";
import { usePalette } from "../../../../src/ui/theme";

/// The chat list, or the empty pane beside the sidebar that holds the list in a wide window.
export default function IndexScreen() {
  useLanguage();
  const p = usePalette();
  const wide = useWide();
  const insets = useSafeAreaInsets();
  if (!wide) {
    return (
      <>
        <Stack.Screen options={{ headerShown: Platform.OS !== "ios" }} />
        <ChatsScreen bar={Platform.OS !== "ios"} />
      </>
    );
  }
  return (
    <View style={styles.empty}>
      <Stack.Screen options={{ headerShown: Platform.OS === "ios", headerTitle: "", headerTransparent: true, headerShadowVisible: false }} />
      {Platform.OS === "ios" ? (
        <Stack.Toolbar placement="left">
          <Stack.Toolbar.Button icon="sidebar.left" accessibilityLabel={t("Toggle Sidebar")} onPress={toggleSidebar} />
        </Stack.Toolbar>
      ) : (
        <View style={[styles.androidBar, { top: insets.top }]}>
          <Pressable onPress={toggleSidebar} style={styles.androidBarButton} ripple="borderless" accessibilityRole="button" accessibilityLabel={t("Toggle Sidebar")}>
            <Symbol name="sidebar.left" size={24} color={p.label} />
          </Pressable>
        </View>
      )}
      <Symbol name="bubble.left.and.bubble.right" size={40} color={p.tertiaryLabel} />
      <Text style={[styles.text, { color: p.secondaryLabel }]}>{t("Select a chat")}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  empty: { flex: 1, alignItems: "center", justifyContent: "center", gap: 12 },
  text: { fontSize: 17 },
  androidBar: { position: "absolute", left: 12, height: 56, justifyContent: "center" },
  androidBarButton: { width: 48, height: 56, alignItems: "center", justifyContent: "center" },
});
