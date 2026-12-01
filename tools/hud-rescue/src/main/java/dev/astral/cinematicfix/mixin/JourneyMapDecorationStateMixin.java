package dev.astral.cinematicfix.mixin;

import com.llamalad7.mixinextras.injector.wrapmethod.WrapMethod;
import com.llamalad7.mixinextras.injector.wrapoperation.Operation;
import com.mojang.blaze3d.systems.RenderSystem;
import net.minecraft.client.gui.DrawContext;
import com.mojang.blaze3d.systems.VertexSorter;
import org.joml.Matrix4f;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;

/**
 * JourneyMap draws in-world waypoint labels at the start of the HUD pass. Before and after, it calls
 * DrawUtil.sizeDisplay, which replaces the projection and model-view matrices with its own Fabric defaults
 * (far plane 21000) and never puts back what the game had. With Kilt/porting_lib, the HUD layers are stacked
 * far deeper than vanilla and need the game's own GUI projection, so after JourneyMap runs the hotbar, chat,
 * tab list and F3 fall outside the depth range and vanish (they show only behind the pause menu, where
 * JourneyMap skips this pass). Restore the matrices the game had.
 */
@Pseudo
@Mixin(targets = "journeymap.client.render.ingame.WaypointDecorationRenderer")
public class JourneyMapDecorationStateMixin {
    @WrapMethod(method = "render(Lnet/minecraft/client/gui/DrawContext;)V", require = 0)
    private void astral$keepGuiMatrices(DrawContext ctx, Operation<Void> original) {
        Matrix4f projection = new Matrix4f(RenderSystem.getProjectionMatrix());
        VertexSorter sorting = RenderSystem.getVertexSorting();
        Matrix4f modelView = new Matrix4f(RenderSystem.getModelViewStack());
        try {
            original.call(ctx);
        } finally {
            RenderSystem.setProjectionMatrix(projection, sorting);
            RenderSystem.getModelViewStack().set(modelView);
            RenderSystem.applyModelViewMatrix();
        }
    }
}
