package dev.astral.cinematicfix;

import net.fabricmc.api.ClientModInitializer;
import net.fabricmc.fabric.api.client.event.lifecycle.v1.ClientTickEvents;
import net.fabricmc.fabric.api.client.networking.v1.ClientPlayConnectionEvents;
import net.minecraft.client.MinecraftClient;

import java.lang.reflect.Field;
import java.lang.reflect.Method;

/**
 * Diegesis (used by Hands-On Delight stations) moves the camera to a station, opens its FocusScreen and,
 * every frame while focused, forces options.hideGui = true. The focus only ends when FocusScreen.onClose
 * runs (Esc). When another screen replaces FocusScreen (chat, a server menu, another mod's screen), the
 * focus is left active with no screen, so the HUD, chat and F3 stay hidden until the game restarts.
 * This watchdog ends such an orphaned focus.
 */
public final class DiegesisFocusRescue implements ClientModInitializer {
    private static final String CONTROLLER = "com.pockyl.diegesis.impl.client.focus.FocusController";
    /** Focus with no screen for this long is orphaned: ask Diegesis to exit normally. */
    private static final int EXIT_AFTER_TICKS = 10;
    /** Still active this long after that (exit animation is well under a second): hard reset. */
    private static final int RESET_AFTER_TICKS = 60;

    private static boolean resolved;
    private static Method get, isActive, isExiting, requestExit, reset;
    private static Field savedHideGui;

    private static int orphanTicks;
    private static boolean wasActive;
    private static boolean lastSavedHideGui;

    @Override
    public void onInitializeClient() {
        ClientTickEvents.END_CLIENT_TICK.register(DiegesisFocusRescue::onTick);
        ClientPlayConnectionEvents.JOIN.register((h, s, client) -> resetIfActive(client, "joined a world"));
        ClientPlayConnectionEvents.DISCONNECT.register((h, client) -> resetIfActive(client, "disconnected"));
    }

    private static void onTick(MinecraftClient client) {
        Object controller = controller();
        if (controller == null) return;

        boolean active = call(isActive, controller);
        if (active) {
            Boolean saved = readSavedHideGui(controller);
            if (saved != null) lastSavedHideGui = saved;
        } else if (wasActive) {
            // Diegesis restores hideGui only on its sliding path; put back what the player had.
            if (client.options != null && client.options.hudHidden && !lastSavedHideGui) {
                client.options.hudHidden = false;
                CinematicFixClient.LOG.info("Restored HUD after Diegesis focus ended");
            }
        }
        wasActive = active;

        if (!active || client.currentScreen != null) {
            orphanTicks = 0;
            return;
        }
        orphanTicks++;
        if (orphanTicks == EXIT_AFTER_TICKS && !call(isExiting, controller)) {
            CinematicFixClient.LOG.info("Diegesis station focus has no screen; requesting exit");
            call(requestExit, controller);
        } else if (orphanTicks >= EXIT_AFTER_TICKS + RESET_AFTER_TICKS) {
            forceReset(client, "station focus stayed active with no screen");
        }
    }

    private static void resetIfActive(MinecraftClient client, String reason) {
        Object controller = controller();
        if (controller != null && call(isActive, controller)) forceReset(client, reason);
    }

    static void forceReset(MinecraftClient client, String reason) {
        orphanTicks = 0;
        Object controller = controller();
        if (controller == null) return;
        boolean active = call(isActive, controller);
        Boolean saved = readSavedHideGui(controller);
        call(reset, controller);
        if (client.options != null && (saved == null || !saved)) client.options.hudHidden = false;
        wasActive = false;
        if (active) CinematicFixClient.LOG.info("Reset stuck Diegesis station focus: {}", reason);
    }

    private static Object controller() {
        if (!resolved) {
            resolved = true;
            try {
                Class<?> cls = Class.forName(CONTROLLER, true, DiegesisFocusRescue.class.getClassLoader());
                get = cls.getMethod("get");
                isActive = cls.getMethod("isActive");
                isExiting = cls.getMethod("isExiting");
                requestExit = cls.getMethod("requestExit");
                reset = cls.getMethod("reset");
                try {
                    savedHideGui = cls.getDeclaredField("savedHideGui");
                    savedHideGui.setAccessible(true);
                } catch (ReflectiveOperationException | RuntimeException e) {
                    savedHideGui = null;
                }
                CinematicFixClient.LOG.info("Hooked Diegesis station focus");
            } catch (ReflectiveOperationException | LinkageError e) {
                CinematicFixClient.LOG.info("Diegesis not found ({}); focus rescue idle", e.toString());
                get = null;
            }
        }
        if (get == null) return null;
        try {
            return get.invoke(null);
        } catch (ReflectiveOperationException | RuntimeException e) {
            return null;
        }
    }

    private static Boolean readSavedHideGui(Object controller) {
        if (savedHideGui == null) return null;
        try {
            return savedHideGui.getBoolean(controller);
        } catch (ReflectiveOperationException | RuntimeException e) {
            return null;
        }
    }

    private static boolean call(Method m, Object target) {
        try {
            Object r = m.invoke(target);
            return Boolean.TRUE.equals(r);
        } catch (ReflectiveOperationException | RuntimeException e) {
            CinematicFixClient.LOG.warn("Diegesis call {} failed", m.getName(), e);
            return false;
        }
    }
}
