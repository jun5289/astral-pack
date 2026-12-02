package dev.astral.reliccompat;

import net.minecraft.class_310;
import net.minecraft.class_437;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

@Pseudo
@Mixin(targets = "it.hurts.sskirillss.relics.client.post_effects.misc.EntityGlitchMask", remap = false)
abstract class CuriosGlitchMaskMixin {
    @Inject(
            method = "render(Lnet/minecraft/class_1309;Lnet/minecraft/class_583;Ljava/util/List;Lnet/minecraft/class_2960;Lnet/minecraft/class_4587;IFFFFFF)V",
            at = @At("HEAD"),
            cancellable = true
    )
    private static void astral$skipMaskInCuriosScreen(CallbackInfo callback) {
        class_437 screen = class_310.method_1551().field_1755;
        if (screen != null && screen.getClass().getName().equals("top.theillusivec4.curios.client.gui.CuriosScreen")) {
            callback.cancel();
        }
    }
}
