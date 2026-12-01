package dev.astral.choruslingcompat;

import net.minecraft.class_1293;
import net.minecraft.class_1309;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Redirect;

@Mixin(targets = "net.miauczel.legendary_monsters.entity.ai.ChoruslingAttackGoal", remap = false)
abstract class ChoruslingAttackMixin {
    @Redirect(method = "performAttack(Lnet/minecraft/class_1309;)V", at = @At(
            value = "INVOKE", target = "Lnet/minecraft/class_1309;method_6039()Z"))
    private boolean astral$skipInfectionForMissingTarget(class_1309 target) {
        return target == null || target.method_6039();
    }

    @Redirect(method = "performAttack(Lnet/minecraft/class_1309;)V", at = @At(
            value = "INVOKE", target = "Lnet/minecraft/class_1309;method_6092(Lnet/minecraft/class_1293;)Z"))
    private boolean astral$infectOnlyExistingTarget(class_1309 target, class_1293 effect) {
        return target != null && target.method_6092(effect);
    }
}
