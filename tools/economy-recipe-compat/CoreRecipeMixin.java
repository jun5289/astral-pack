package dev.astral.economycompat.mixin;

import dev.astral.economycompat.CoreResultBound;

import net.minecraft.class_1799;
import net.minecraft.class_7225;
import net.minecraft.class_9694;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

@Pseudo
@Mixin(targets = "com.finderfeed.fdbosses.content.recipes.CoreRecipe", remap = false)
abstract class CoreRecipeMixin implements CoreResultBound {
    @Inject(method = "assemble(Lnet/minecraft/class_9694;Lnet/minecraft/class_7225$class_7874;)Lnet/minecraft/class_1799;",
            at = @At("RETURN"), cancellable = true)
    private void astral$oneResult(
            class_9694 input, class_7225.class_7874 registries,
            CallbackInfoReturnable<class_1799> callback) {
        class_1799 result = callback.getReturnValue();
        if (result.method_7947() > 1) {
            result.method_7939(1);
            callback.setReturnValue(result);
        }
    }
}
