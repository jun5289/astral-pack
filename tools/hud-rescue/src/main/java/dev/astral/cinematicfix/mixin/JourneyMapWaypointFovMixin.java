package dev.astral.cinematicfix.mixin;

import com.llamalad7.mixinextras.injector.wrapoperation.Operation;
import com.llamalad7.mixinextras.injector.wrapoperation.WrapOperation;
import dev.astral.cinematicfix.CinematicFixClient;
import net.minecraft.client.MinecraftClient;
import net.minecraft.client.render.Camera;
import net.minecraft.client.render.GameRenderer;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.injection.At;

/**
 * JourneyMap draws in-world waypoint labels right before the HUD and asks GameRenderer.getFov for each one.
 * Sable swaps in a SubLevelCamera whose render camera is null outside its own pass, so that call throws for
 * every waypoint on every frame. JourneyMap catches it but skips its MatrixStack pop, which breaks the HUD
 * (HUD, chat, tab list and F3 vanish) and floods journeymap.log. Fall back to the player's FOV setting instead.
 */
@Pseudo
@Mixin(targets = "journeymap.client.render.ingame.WaypointDecorationRenderer")
public class JourneyMapWaypointFovMixin {
    private static long astral$lastWarn;

    @WrapOperation(
            method = "render(Lnet/minecraft/client/gui/DrawContext;Ljourneymap/client/render/draw/DrawStep$Pass;Lnet/minecraft/client/render/VertexConsumerProvider;Ljourneymap/client/waypoint/ClientWaypointImpl;FJ[FFDDDLnet/minecraft/util/math/Vec3d;Lnet/minecraft/util/math/Vec3d;DDD)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/render/GameRenderer;getFov(Lnet/minecraft/client/render/Camera;FZ)D"),
            require = 0)
    private double astral$safeFov(GameRenderer renderer, Camera camera, float tickDelta, boolean changingFov, Operation<Double> original) {
        try {
            return original.call(renderer, camera, tickDelta, changingFov);
        } catch (RuntimeException e) {
            long now = System.currentTimeMillis();
            if (now - astral$lastWarn > 60_000L) {
                astral$lastWarn = now;
                CinematicFixClient.LOG.warn("JourneyMap waypoint FOV failed ({}); using the FOV setting", e.toString());
            }
            return MinecraftClient.getInstance().options.getFov().getValue().doubleValue();
        }
    }
}
