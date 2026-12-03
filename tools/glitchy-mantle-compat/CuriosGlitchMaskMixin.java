package dev.astral.reliccompat;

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
    private static void astral$skipGlitchMask(CallbackInfo callback) {
        callback.cancel();
    }
}