package dev.astral.cinematicfix;

import net.fabricmc.api.ClientModInitializer;
import net.fabricmc.fabric.api.client.event.lifecycle.v1.ClientTickEvents;
import net.fabricmc.fabric.api.client.keybinding.v1.KeyBindingHelper;
import net.fabricmc.fabric.api.client.networking.v1.ClientPlayConnectionEvents;
import net.fabricmc.loader.api.FabricLoader;
import net.minecraft.block.entity.BlockEntity;
import net.minecraft.client.MinecraftClient;
import net.minecraft.client.option.KeyBinding;
import net.minecraft.client.util.InputUtil;
import net.minecraft.entity.Entity;
import net.minecraft.text.Text;
import org.lwjgl.glfw.GLFW;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.lang.reflect.Method;

/**
 * Bosses'Rise (block_factorys_bosses) starts a cutscene camera from a GeckoLib keyframe and only
 * stops it on a matching end keyframe. Its fallback resets listen to server-side events, so on a
 * dedicated-server client a boss that unloads or dies mid-cutscene leaves the camera locked and
 * options.hideGui forced on every frame until the game restarts. This mod releases that state.
 */
public final class CinematicFixClient implements ClientModInitializer {
    public static final Logger LOG = LoggerFactory.getLogger("astral-cinematic-fix");

    private static final String CAMERA_CLASS =
            "net.unusual.block_factorys_bosses.client.camera.BossesRiseClientCinematicCamera";
    /** Longest a cutscene may run before it is treated as stuck (Bosses'Rise intros are well under this). */
    private static final int MAX_ACTIVE_TICKS = 20 * 40;
    /** A tracked boss farther than this from the player cannot be the cutscene the player is watching. */
    private static final double MAX_DISTANCE_SQ = 96.0 * 96.0;

    private static boolean resolved;
    private static Method isCameraActive;
    private static Method getTrackedObject;
    private static Method stopCamera;

    private static int activeTicks;
    private static KeyBinding releaseKey;

    @Override
    public void onInitializeClient() {
        if (!FabricLoader.getInstance().isModLoaded("block_factorys_bosses")) {
            LOG.info("Bosses'Rise not loaded; cinematic fix idle");
        }
        releaseKey = KeyBindingHelper.registerKeyBinding(new KeyBinding(
                "key.astral_hud_rescue.release", InputUtil.Type.KEYSYM, GLFW.GLFW_KEY_END,
                "key.categories.astral_hud_rescue"));

        ClientTickEvents.END_CLIENT_TICK.register(CinematicFixClient::onTick);
        ClientPlayConnectionEvents.JOIN.register((handler, sender, client) -> release(client, "joined a world", false));
        ClientPlayConnectionEvents.DISCONNECT.register((handler, client) -> release(client, "disconnected", false));
    }

    private static void onTick(MinecraftClient client) {
        boolean manual = false;
        while (releaseKey.wasPressed()) manual = true;
        if (manual) {
            release(client, "release key pressed", true);
            DiegesisFocusRescue.forceReset(client, "release key pressed");
            if (client.player != null) {
                client.player.sendMessage(Text.translatable("message.astral_hud_rescue.released"), true);
            }
            return;
        }

        if (!resolve() || !invokeBool(isCameraActive)) {
            activeTicks = 0;
            return;
        }
        activeTicks++;

        String reason = stuckReason(client, invoke(getTrackedObject));
        if (reason == null && activeTicks > MAX_ACTIVE_TICKS) reason = "cutscene ran longer than " + (MAX_ACTIVE_TICKS / 20) + "s";
        if (reason != null) release(client, reason, false);
    }

    private static String stuckReason(MinecraftClient client, Object tracked) {
        if (client.world == null || client.player == null) return "no world";
        if (tracked == null) return "no tracked boss";
        if (tracked instanceof Entity entity) {
            if (entity.isRemoved()) return "tracked boss was removed";
            if (entity.getWorld() != client.world) return "tracked boss is in another world";
            if (entity.squaredDistanceTo(client.player) > MAX_DISTANCE_SQ) return "tracked boss is too far away";
        } else if (tracked instanceof BlockEntity blockEntity) {
            if (blockEntity.isRemoved()) return "tracked block was removed";
            if (blockEntity.getWorld() != client.world) return "tracked block is in another world";
        }
        return null;
    }

    private static void release(MinecraftClient client, String reason, boolean force) {
        activeTicks = 0;
        boolean wasActive = resolve() && invokeBool(isCameraActive);
        if (wasActive) {
            invoke(stopCamera);
            LOG.info("Released stuck Bosses'Rise cutscene camera: {}", reason);
        }
        if (force && client.options != null) client.options.hudHidden = false;
    }

    private static boolean resolve() {
        if (resolved) return stopCamera != null;
        resolved = true;
        try {
            Class<?> cls = Class.forName(CAMERA_CLASS, true, CinematicFixClient.class.getClassLoader());
            isCameraActive = cls.getMethod("isCameraActive");
            getTrackedObject = cls.getMethod("getTrackedObject");
            stopCamera = cls.getMethod("stopCinematicCamera");
            LOG.info("Hooked Bosses'Rise cutscene camera");
        } catch (ReflectiveOperationException | LinkageError e) {
            LOG.info("Bosses'Rise cutscene camera not found ({}); cinematic fix idle", e.toString());
            isCameraActive = getTrackedObject = stopCamera = null;
        }
        return stopCamera != null;
    }

    private static Object invoke(Method m) {
        try {
            return m == null ? null : m.invoke(null);
        } catch (ReflectiveOperationException | RuntimeException e) {
            LOG.warn("Bosses'Rise call {} failed", m.getName(), e);
            return null;
        }
    }

    private static boolean invokeBool(Method m) {
        return Boolean.TRUE.equals(invoke(m));
    }
}
