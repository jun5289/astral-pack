package dev.astral.reliccompat;

import net.minecraft.class_1309;
import net.minecraft.class_1799;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

@Pseudo
@Mixin(targets = "it.hurts.sskirillss.relics.items.relics.back.GlitchyMantleItem", remap = false)
abstract class GlitchyMantleMixin {
    @Inject(method = "canCollideWithAirLike(Lnet/minecraft/class_1309;Lnet/minecraft/class_1799;)Z",
            at = @At("HEAD"), cancellable = true)
    private void astral$disableAirWalking(class_1309 wearer, class_1799 mantle, CallbackInfoReturnable<Boolean> callback) {
        callback.setReturnValue(false);
    }
}
